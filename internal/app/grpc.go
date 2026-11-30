package app

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"net"
	"os"
	"runtime/debug"
	"time"

	otgrpc "github.com/opentracing-contrib/go-grpc"
	"github.com/opentracing/opentracing-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"

	"github.com/YerzhanAkhmetov/birthday/internal/config"
	"github.com/YerzhanAkhmetov/birthday/internal/constant"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/common/session"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
	"github.com/YerzhanAkhmetov/birthday/internal/infra/metrics"
	proto "github.com/YerzhanAkhmetov/birthday/pkg/proto/birthday_v1"
	"github.com/YerzhanAkhmetov/birthday/pkg/proto/common"
)

type GrpcServer struct {
	name   string
	server *grpc.Server
}

// Authenticator — токен из cookie → вошедший пользователь (usecase auth).
type Authenticator func(ctx context.Context, token string) (*session.User, error)

func NewGrpcServer(name string, auth Authenticator, register func(*grpc.Server)) *GrpcServer {
	interceptors := make([]grpc.UnaryServerInterceptor, 0, 5)

	// ctx without cancel
	interceptors = append(interceptors, GrpcInterceptorCtxWithoutCancel())

	// recovery
	interceptors = append(interceptors, GrpcInterceptorRecovery())

	// error
	interceptors = append(interceptors, GrpcInterceptorError())

	// auth: кто вошёл (после error — его ошибки тоже превращаются в коды)
	interceptors = append(interceptors, GrpcInterceptorAuth(auth))

	// tracing
	if config.Conf.WithTracing {
		interceptors = append(interceptors, GrpcInterceptorTracing())
	}

	// metrics
	if metrics.Enabled {
		interceptors = append(interceptors, GrpcInterceptorMetrics())
	}

	// server
	server := grpc.NewServer(
		grpc.MaxSendMsgSize(math.MaxUint32),
		grpc.MaxRecvMsgSize(math.MaxUint32),
		grpc.ChainUnaryInterceptor(interceptors...),
	)

	// register handlers
	if register != nil {
		register(server)
	}

	// register grpc reflection
	reflection.Register(server)

	return &GrpcServer{
		name:   name,
		server: server,
	}
}

func (s *GrpcServer) Start() error {
	// только localhost: снаружи gRPC не нужен (ходит шлюз), иначе можно было бы подделать metadata с IP
	lis, err := net.Listen("tcp", "127.0.0.1:"+config.Conf.GrpcPort)
	if err != nil {
		return fmt.Errorf("failed to listen grpc: %w", err)
	}
	go func() {
		err = s.server.Serve(lis)
		if err != nil {
			slog.Error(s.name+"-grpc-server stopped", "error", err)
			os.Exit(1)
		}
	}()
	slog.Info(s.name + "-grpc-server started " + lis.Addr().String())
	return nil
}

func (s *GrpcServer) Stop() {
	s.server.GracefulStop()
}

func GrpcInterceptorCtxWithoutCancel() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		return handler(context.WithoutCancel(ctx), req)
	}
}

func GrpcInterceptorTracing() grpc.UnaryServerInterceptor {
	tracer := opentracing.GlobalTracer()

	return otgrpc.OpenTracingServerInterceptor(
		tracer,
		otgrpc.SpanDecorator(func(_ context.Context, span opentracing.Span, method string, req, resp any, err error) {
			if err != nil {
				span.SetTag("error", true)
			}
		}),
	)
}

func GrpcInterceptorRecovery() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.Error(
					"Recovered from grpc panic",
					slog.Any("error", recovered),
					slog.String("fullMethod", info.FullMethod),
					slog.Any("recovery_stacktrace", string(debug.Stack())),
				)
				err = status.Error(codes.Internal, "internal server error")
			}
		}()

		return handler(ctx, req)
	}
}

func GrpcInterceptorMetrics() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		start := time.Now()

		h, err := handler(ctx, req)

		responseStatus := "ok"
		if err != nil {
			responseStatus = "error"
		}

		metricRequestCounter.WithLabelValues("grpc", info.FullMethod, responseStatus).Inc()
		metricResponseDuration.WithLabelValues("grpc", info.FullMethod).Observe(time.Since(start).Seconds())

		return h, err
	}
}

func GrpcInterceptorError() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		h, err := handler(ctx, req)
		if err == nil {
			return h, nil
		}

		var ei *common.ErrorRep
		errStr := err.Error()

		if fullErr, ok := errs.AsErrFull(err); ok { // errs.ErrFull (value or pointer)
			errCode := errs.ServiceNA.Error()
			if fullErr.Err != nil {
				errCode = fullErr.Err.Error()
			}
			// наружу — только код и описание, без цепочки обёрток (имён внутренних функций)
			errStr = errCode
			ei = &common.ErrorRep{
				Code:    errCode,
				Message: fullErr.Desc,
				Fields:  fullErr.Fields,
			}
		} else if baseErr, ok := errs.AsErr(err); ok { // errs.Err (value or pointer)
			errStr = baseErr.Error()
			ei = &common.ErrorRep{
				Code:    baseErr.Error(),
				Message: errStr,
			}
		} else {
			// Неизвестная ошибка (БД, сеть, баг): текст только в лог, клиенту — без внутренностей.
			slog.Error(
				"GRPC handler internal error",
				slog.String("error", errStr),
				slog.String("method", info.FullMethod),
			)
			errStr = "internal error"
			ei = &common.ErrorRep{
				Code:    errs.ServiceNA.Error(),
				Message: errStr,
			}
		}

		slog.Info(
			"GRPC handler error",
			slog.String("code", ei.Code),
			slog.String("method", info.FullMethod),
		)

		st := status.New(grpcCode(ei.Code), errStr)
		st, err = st.WithDetails(ei)
		if err != nil {
			slog.Error(
				"error while creating status with details",
				slog.String("error", errStr),
				slog.String("method", info.FullMethod),
			)
			st = status.New(grpcCode(ei.Code), errStr)
		}

		return h, st.Err()
	}
}

// grpcCode — gRPC-код по коду ошибки (тот же смысл, что HTTP-статус в шлюзе).
func grpcCode(code string) codes.Code {
	switch errs.HTTPStatus(code) {
	case 401:
		return codes.Unauthenticated
	case 403:
		return codes.PermissionDenied
	case 404:
		return codes.NotFound
	case 409:
		return codes.FailedPrecondition
	case 429:
		return codes.ResourceExhausted
	case 500:
		return codes.Internal
	}
	return codes.InvalidArgument
}

// Без входа — только вход, выход, 2FA и сброс пароля.
var publicMethods = map[string]bool{
	proto.Auth_Login_FullMethodName:  true,
	proto.Auth_Logout_FullMethodName: true,
	// 2FA: ждём подтверждения админа — он ещё не вошёл
	proto.Auth_TwoFactor_FullMethodName: true,
	// «Забыли пароль?» (шаг 12а-1): пароля нет — значит, и входа нет
	proto.Auth_PasswordReset_FullMethodName:        true,
	proto.Auth_PasswordResetConfirm_FullMethodName: true,
}

// Пока не сменил пароль, заданный админом, — только это (решение 26).
var mustChangeAllowed = map[string]bool{
	proto.Auth_Me_FullMethodName:             true,
	proto.Auth_ChangePassword_FullMethodName: true,
	proto.Auth_LogoutAll_FullMethodName:      true,
}

// GrpcInterceptorAuth — IP и пользователь из metadata шлюза в context. Роль проверяет usecase (session.Require).
func GrpcInterceptorAuth(auth Authenticator) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		md, _ := metadata.FromIncomingContext(ctx)
		ctx = session.WithIP(ctx, firstMd(md, constant.MdClientIP))
		ctx = session.WithDevice(ctx, firstMd(md, constant.MdDevice))

		if publicMethods[info.FullMethod] {
			return handler(ctx, req)
		}

		user, err := auth(ctx, firstMd(md, constant.MdSession))
		if err != nil {
			return nil, err
		}
		if user.MustChangePassword && !mustChangeAllowed[info.FullMethod] {
			return nil, errs.ErrFull{Err: errs.MustChangePassword, Desc: "Сначала придумайте свой пароль"}
		}
		return handler(session.WithUser(ctx, user), req)
	}
}

func firstMd(md metadata.MD, key string) string {
	if v := md.Get(key); len(v) > 0 {
		return v[0]
	}
	return ""
}
