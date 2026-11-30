package app

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"runtime/debug"

	"github.com/goccy/go-json"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	protoV2 "google.golang.org/protobuf/proto"

	"github.com/YerzhanAkhmetov/birthday/internal/config"
	"github.com/YerzhanAkhmetov/birthday/internal/constant"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
	"github.com/YerzhanAkhmetov/birthday/pkg/proto/common"
)

func GrpcGatewayCreateHandler(muxHook func(*runtime.ServeMux) error) (http.Handler, error) {
	mux := runtime.NewServeMux(
		// HTTPBodyMarshaler: ответ google.api.HttpBody (фото пользователя) уходит как есть, со своим Content-Type;
		// всё остальное — JSON, как раньше
		runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.HTTPBodyMarshaler{
			Marshaler: &runtime.JSONPb{
				MarshalOptions: protojson.MarshalOptions{
					UseProtoNames:   true,
					EmitUnpopulated: true,
				},
				UnmarshalOptions: protojson.UnmarshalOptions{
					DiscardUnknown: true,
				},
			},
		}),
		// Заголовки клиента в gRPC не пропускаем (иначе через Grpc-Metadata-Bd-Client-Ip можно подделать IP).
		// Нужное кладём сами в WithMetadata.
		runtime.WithIncomingHeaderMatcher(func(string) (string, bool) { return "", false }),
		runtime.WithMetadata(gatewayMetadata),
		// metadata ответа (там токен) клиенту заголовками не отдаём — токен уходит только в HttpOnly-cookie
		runtime.WithOutgoingHeaderMatcher(func(string) (string, bool) { return "", false }),
		runtime.WithOutgoingTrailerMatcher(func(string) (string, bool) { return "", false }),
		runtime.WithForwardResponseOption(sessionCookieFromMetadata),
		runtime.WithErrorHandler(gatewayErrorHandler),
	)

	if muxHook != nil {
		if err := muxHook(mux); err != nil {
			return nil, fmt.Errorf("grpc-gateway: muxHook: %w", err)
		}
	}

	// снаружи внутрь: recover → заголовки защиты → проверка Origin → лимит тела → /api/* шлюз, остальное — фронт (шаг 7).
	// CORS не включаем: фронт и API на одном домене (решение 26), чужим сайтам доступ не нужен.
	handler := newRootHandler(mux, NewSPAHandler())
	handler = bodyLimit(handler, constant.MaxBodyBytes, map[string]int64{constant.AvatarPath: constant.MaxAvatarBodyBytes})
	handler = originCheck(handler)
	handler = securityHeaders(handler)
	handler = recoverMiddleware(handler)

	return handler, nil
}

// gatewayMetadata — токен из cookie и IP клиента → metadata gRPC.
func gatewayMetadata(_ context.Context, r *http.Request) metadata.MD {
	md := metadata.Pairs(constant.MdClientIP, clientIP(r))
	if c, err := r.Cookie(constant.SessionCookie); err == nil && c.Value != "" {
		md.Append(constant.MdSession, c.Value)
	}
	if c, err := r.Cookie(constant.DeviceCookie); err == nil && c.Value != "" {
		md.Append(constant.MdDevice, c.Value)
	}
	return md
}

// clientIP — за nginx (TRUST_PROXY=true) — из X-Real-IP, иначе адрес соединения.
func clientIP(r *http.Request) string {
	if config.Conf.TrustProxy {
		if ip, err := netip.ParseAddr(r.Header.Get("X-Real-IP")); err == nil {
			return ip.Unmap().String()
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		return ip.Unmap().String()
	}
	return "0.0.0.0"
}

// sessionCookieFromMetadata — handler положил токен в metadata → ставим HttpOnly-cookie.
func sessionCookieFromMetadata(ctx context.Context, w http.ResponseWriter, _ protoV2.Message) error {
	w.Header().Set("Cache-Control", "no-store")
	md, ok := runtime.ServerMetadataFromContext(ctx)
	if !ok {
		return nil
	}
	if v := md.HeaderMD.Get(constant.MdSetSession); len(v) > 0 && v[0] != "" {
		http.SetCookie(w, sessionCookie(v[0], int(constant.SessionTTL.Seconds())))
	}
	if len(md.HeaderMD.Get(constant.MdClearSession)) > 0 {
		http.SetCookie(w, sessionCookie("", -1))
	}
	if v := md.HeaderMD.Get(constant.MdSetDevice); len(v) > 0 && v[0] != "" {
		c := sessionCookie(v[0], int(constant.DeviceTTL.Seconds()))
		c.Name = constant.DeviceCookie
		http.SetCookie(w, c)
	}
	return nil
}

// sessionCookie — HttpOnly (JS не видит → XSS не украдёт), SameSite=Strict (с чужого сайта не уйдёт).
func sessionCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     constant.SessionCookie,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   config.Conf.CookieSecure,
		SameSite: http.SameSiteStrictMode,
	}
}

// gatewayErrorHandler — ответ ошибки: {code, message, fields} + HTTP-статус по коду (401/403/404/409/429).
func gatewayErrorHandler(ctx context.Context, _ *runtime.ServeMux, marshaler runtime.Marshaler, w http.ResponseWriter, r *http.Request, err error) {
	st, _ := status.FromError(err)

	var rep *common.ErrorRep
	for _, d := range st.Details() {
		if e, ok := d.(*common.ErrorRep); ok {
			rep = e
			break
		}
	}

	if rep == nil {
		// Ошибка самого шлюза (нет такой ручки, кривой параметр в URL, gRPC недоступен):
		// текст — только в лог, клиенту — общий код без внутренностей (strconv, rpc error …).
		rep = &common.ErrorRep{Code: errs.ServiceNA.Error(), Message: "internal error"}
		switch st.Code() {
		case codes.InvalidArgument:
			rep = &common.ErrorRep{Code: errs.InvalidRequest.Error(), Message: "invalid request"}
		case codes.NotFound, codes.Unimplemented:
			rep = &common.ErrorRep{Code: errs.PathNotFound.Error(), Message: "path not found"}
		}
		slog.Info("GRPC_GW: request error", "error", err.Error(), "path", r.URL.Path)
	}

	body, mErr := marshaler.Marshal(rep)
	if mErr != nil {
		slog.Error("GRPC_GW: ErrorHandler: Failed to marshal", "error", mErr)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(errs.HTTPStatus(rep.Code))
	if _, err = w.Write(body); err != nil {
		slog.Error("GRPC_GW: ErrorHandler: Failed to write response", "error", err)
	}
}

// securityHeaders — заголовки защиты (решение 26). CSP рассчитан и на SPA (шаг 7):
// скрипты только свои, встраивать в чужие сайты нельзя, кроме веб-версии Telegram (Mini App).
func securityHeaders(next http.Handler) http.Handler {
	const csp = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; " +
		"font-src 'self' https://fonts.gstatic.com; img-src 'self' data: blob:; connect-src 'self'; " +
		"object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'self' https://web.telegram.org"
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if config.Conf.CookieSecure {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		next.ServeHTTP(w, r)
	})
}

// originCheck — защита от CSRF: запрос, меняющий данные, с чужого сайта отклоняем.
// Браузер всегда шлёт Origin на POST/PUT/DELETE; без Origin (curl, сервер) — пропускаем:
// cookie SameSite=Strict с чужого сайта всё равно не уйдёт.
func originCheck(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			u, err := url.Parse(origin)
			if err != nil || u.Host == "" || u.Host != r.Host {
				slog.Warn("blocked cross-origin request", "path", r.URL.Path, "ip", clientIP(r))
				writeJSONError(w, http.StatusForbidden, errs.NoPermission.Error(), "cross-origin request")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// bodyLimit — тело запроса не больше limit байт; для путей из byPath — свой лимит (фото — 1 МБ).
func bodyLimit(next http.Handler, def int64, byPath map[string]int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		limit := def
		if l, ok := byPath[r.URL.Path]; ok {
			limit = l
		}
		if r.ContentLength > limit {
			writeJSONError(w, http.StatusRequestEntityTooLarge, errs.InvalidRequest.Error(), "request too large")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		next.ServeHTTP(w, r)
	})
}

func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				slog.Error(
					"Recovered from panic",
					slog.Any("error", err),
					slog.Any("recovery_stacktrace", string(debug.Stack())),
				)
				w.WriteHeader(http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func writeJSONError(w http.ResponseWriter, httpStatus int, code, msg string) {
	body, _ := json.Marshal(map[string]string{"code": code, "message": msg})
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(httpStatus)
	_, _ = w.Write(body)
}
