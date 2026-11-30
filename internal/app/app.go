package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/YerzhanAkhmetov/birthday/internal/config"
	"github.com/YerzhanAkhmetov/birthday/internal/constant"
	auditDb "github.com/YerzhanAkhmetov/birthday/internal/domain/audit/repo/db"
	auditService "github.com/YerzhanAkhmetov/birthday/internal/domain/audit/service"
	avatarDb "github.com/YerzhanAkhmetov/birthday/internal/domain/avatar/repo/db"
	avatarService "github.com/YerzhanAkhmetov/birthday/internal/domain/avatar/service"
	chatDb "github.com/YerzhanAkhmetov/birthday/internal/domain/chat/repo/db"
	chatService "github.com/YerzhanAkhmetov/birthday/internal/domain/chat/service"
	commonRepo "github.com/YerzhanAkhmetov/birthday/internal/domain/common/repo/pg"
	contactDb "github.com/YerzhanAkhmetov/birthday/internal/domain/contact/repo/db"
	contactService "github.com/YerzhanAkhmetov/birthday/internal/domain/contact/service"
	dmlogDb "github.com/YerzhanAkhmetov/birthday/internal/domain/dmlog/repo/db"
	dmlogService "github.com/YerzhanAkhmetov/birthday/internal/domain/dmlog/service"
	familyDb "github.com/YerzhanAkhmetov/birthday/internal/domain/family/repo/db"
	familyService "github.com/YerzhanAkhmetov/birthday/internal/domain/family/service"
	login2faDb "github.com/YerzhanAkhmetov/birthday/internal/domain/login2fa/repo/db"
	login2faService "github.com/YerzhanAkhmetov/birthday/internal/domain/login2fa/service"
	loginlockDb "github.com/YerzhanAkhmetov/birthday/internal/domain/loginlock/repo/db"
	loginlockService "github.com/YerzhanAkhmetov/birthday/internal/domain/loginlock/service"
	notificationDb "github.com/YerzhanAkhmetov/birthday/internal/domain/notification/repo/db"
	notificationService "github.com/YerzhanAkhmetov/birthday/internal/domain/notification/service"
	personDb "github.com/YerzhanAkhmetov/birthday/internal/domain/person/repo/db"
	personService "github.com/YerzhanAkhmetov/birthday/internal/domain/person/service"
	templateDb "github.com/YerzhanAkhmetov/birthday/internal/domain/template/repo/db"
	templateService "github.com/YerzhanAkhmetov/birthday/internal/domain/template/service"
	userDb "github.com/YerzhanAkhmetov/birthday/internal/domain/user/repo/db"
	userService "github.com/YerzhanAkhmetov/birthday/internal/domain/user/service"
	grpcHandler "github.com/YerzhanAkhmetov/birthday/internal/handler/grpc"
	"github.com/YerzhanAkhmetov/birthday/internal/service/ratelimit"
	schedulerP "github.com/YerzhanAkhmetov/birthday/internal/service/scheduler/service"
	telegramP "github.com/YerzhanAkhmetov/birthday/internal/service/telegram/service"
	tgbotP "github.com/YerzhanAkhmetov/birthday/internal/service/tgbot/service"
	"github.com/YerzhanAkhmetov/birthday/internal/service/token"
	auditUsc "github.com/YerzhanAkhmetov/birthday/internal/usecase/audit"
	authUsc "github.com/YerzhanAkhmetov/birthday/internal/usecase/auth"
	avatarUsc "github.com/YerzhanAkhmetov/birthday/internal/usecase/avatar"
	chatUsc "github.com/YerzhanAkhmetov/birthday/internal/usecase/chat"
	contactUsc "github.com/YerzhanAkhmetov/birthday/internal/usecase/contact"
	familyUsc "github.com/YerzhanAkhmetov/birthday/internal/usecase/family"
	personUsc "github.com/YerzhanAkhmetov/birthday/internal/usecase/person"
	profileUsc "github.com/YerzhanAkhmetov/birthday/internal/usecase/profile"
	templateUsc "github.com/YerzhanAkhmetov/birthday/internal/usecase/template"
	userUsc "github.com/YerzhanAkhmetov/birthday/internal/usecase/user"
	proto "github.com/YerzhanAkhmetov/birthday/pkg/proto/birthday_v1"
)

type App struct {
	globalTracerCloser io.Closer

	pgpool *pgxpool.Pool

	grpcServer       *GrpcServer
	httpServer       *http.Server
	systemHttpServer *http.Server

	ctx       context.Context
	ctxCancel context.CancelFunc

	scheduler     *schedulerP.Service
	schedulerDone chan struct{}
	tgbot         *tgbotP.Service
	tgbotDone     chan struct{}

	exitCode int
}

func (a *App) Init() {
	var err error

	a.ctx, a.ctxCancel = context.WithCancel(context.Background())

	// logger
	initLogger(config.Conf.Debug, config.Conf.LogLevel)

	// globalTracer
	{
		if config.Conf.WithTracing && config.Conf.JaegerAddress != "" {
			slog.Info("tracing enabled")
			_, a.globalTracerCloser, err = tracerInitGlobal(config.Conf.JaegerAddress, constant.ServiceName)
			errCheck(err, "tracerInitGlobal")
		}
	}

	// pgpool
	a.pgpool, err = initPgPool(config.Conf.PgDsn)
	errCheck(err, "pgpool init")

	// migrations
	{
		runMigrations()
		slog.Info("PG-migrations have been successfully applied")
	}

	// таймзона «сегодня» (рассылка, тест чата)
	loc, err := time.LoadLocation(config.Conf.TzName)
	errCheck(err, "TZ_NAME")

	// Telegram: пустой токен → бот выключен (WARN), приложение работает
	bot := telegramP.New(config.Conf.TelegramBotToken, config.Conf.TelegramApiUrl)
	bot.Init(a.ctx)

	// domain → usecase → handler
	txManager := commonRepo.NewTxManager(a.pgpool)

	familySvc := familyService.New(familyDb.New(a.pgpool))
	templateSvc := templateService.New(templateDb.New(a.pgpool), txManager)
	personSvc := personService.New(personDb.New(a.pgpool), txManager)
	chatSvc := chatService.New(chatDb.New(a.pgpool), txManager)
	userSvc := userService.New(userDb.New(a.pgpool))
	lockSvc := loginlockService.New(loginlockDb.New(a.pgpool))
	auditSvc := auditService.New(auditDb.New(a.pgpool))
	contactSvc := contactService.New(contactDb.New(a.pgpool))
	avatarUc := avatarUsc.New(avatarService.New(avatarDb.New(a.pgpool)))

	tokens, err := token.New(config.Conf.JwtSecret, constant.SessionTTL)
	errCheck(err, "token.New")
	// 2FA админов (решение 29): ожидания «Это я / Это не я»
	twofaSvc := login2faService.New(login2faDb.New(a.pgpool))
	if !config.Conf.Admin2FA {
		slog.Warn("ADMIN_2FA=false: вход админов без подтверждения в Telegram")
	}
	authUc := authUsc.New(authUsc.Deps{
		Users:   userSvc,
		Locks:   lockSvc,
		Tokens:  tokens,
		Limiter: ratelimit.New(10, time.Minute), // попыток входа с IP
		Poll:    ratelimit.New(60, time.Minute), // опрос 2FA раз в 2 с = 30 в минуту, с запасом
		Alerts:  ratelimit.New(10, time.Hour),   // сообщений админам о блокировках
		Bot:     bot,
		Twofa:   twofaSvc,
		Audit:   auditSvc,
		// «Забыли пароль?» (шаг 12а-1): с IP 10/мин; на логин 1/мин и 5/час
		Reset: authUsc.ResetLimits{
			Ip:        ratelimit.New(10, time.Minute),
			LoginMin:  ratelimit.New(1, time.Minute),
			LoginHour: ratelimit.New(5, time.Hour),
		},
		Admin2FA: config.Conf.Admin2FA,
	})

	// первый админ из env (раунд 5, п.6): нет ни одного активного админа и env пуст → не стартуем
	errCheck(authUc.EnsureFirstAdmin(a.ctx, config.Conf.AdminLogin, config.Conf.AdminPassword), "first admin")

	authHandler := grpcHandler.NewAuth(authUc)
	userHandler := grpcHandler.NewUser(userUsc.New(userSvc, lockSvc, auditSvc), avatarUc)
	auditHandler := grpcHandler.NewAudit(auditUsc.New(auditSvc))
	contactHandler := grpcHandler.NewContact(contactUsc.New(contactSvc))
	profileHandler := grpcHandler.NewProfile(profileUsc.New(userSvc, personSvc, txManager, bot), avatarUc, authUc)
	familyHandler := grpcHandler.NewFamily(familyUsc.New(familySvc, auditSvc))
	templateHandler := grpcHandler.NewTemplate(templateUsc.New(templateSvc, auditSvc))
	personHandler := grpcHandler.NewPerson(personUsc.New(personSvc, auditSvc))
	chatHandler := grpcHandler.NewChat(chatUsc.New(chatSvc, templateSvc, auditSvc, personSvc, bot,
		ratelimit.New(1, chatUsc.TestEvery), loc))

	// рассылка в группы и в личку (шаги 5а, 5б): горутина в том же процессе, тик раз в минуту
	notificationSvc := notificationService.New(notificationDb.New(a.pgpool))
	dmlogSvc := dmlogService.New(dmlogDb.New(a.pgpool))
	a.scheduler = schedulerP.New(chatSvc, personSvc, contactSvc, templateSvc, notificationSvc, dmlogSvc, userSvc, bot, loc)
	// бот читает сообщения (/start <код>, /id) и кнопки 2FA: ответов в один чат — не больше 5 в минуту
	a.tgbot = tgbotP.New(bot, userSvc, twofaSvc, lockSvc, auditSvc, ratelimit.New(5, time.Minute))

	// grpc server
	{
		a.grpcServer = NewGrpcServer("main", authUc.Authenticate, func(server *grpc.Server) {
			proto.RegisterAuthServer(server, authHandler)
			proto.RegisterUserServer(server, userHandler)
			proto.RegisterAuditServer(server, auditHandler)
			proto.RegisterContactServer(server, contactHandler)
			proto.RegisterProfileServer(server, profileHandler)
			proto.RegisterFamilyServer(server, familyHandler)
			proto.RegisterTemplateServer(server, templateHandler)
			proto.RegisterPersonServer(server, personHandler)
			proto.RegisterChatServer(server, chatHandler)
		})
	}

	// http-gw server
	{
		var handler http.Handler

		handler, err = GrpcGatewayCreateHandler(func(mux *runtime.ServeMux) error {
			opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

			var conn *grpc.ClientConn
			conn, err = grpc.NewClient("127.0.0.1:"+config.Conf.GrpcPort, opts...)
			errCheck(err, "grpc.Dial")

			// register grpc handlers
			handlers := []func(context.Context, *runtime.ServeMux, *grpc.ClientConn) error{
				proto.RegisterAuthHandler,
				proto.RegisterUserHandler,
				proto.RegisterAuditHandler,
				proto.RegisterContactHandler,
				proto.RegisterProfileHandler,
				proto.RegisterFamilyHandler,
				proto.RegisterTemplateHandler,
				proto.RegisterPersonHandler,
				proto.RegisterChatHandler,
			}
			for _, h := range handlers {
				err = h(context.Background(), mux, conn)
				if err != nil {
					return fmt.Errorf("grpc-gateway: register grpc-handler: %w", err)
				}
			}

			return nil
		})
		errCheck(err, "grpcGatewayCreateHandler")

		// server
		a.httpServer = &http.Server{
			Addr:              ":" + config.Conf.HttpPort,
			Handler:           handler,
			ReadHeaderTimeout: 2 * time.Second,
			ReadTimeout:       30 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       2 * time.Minute,
			MaxHeaderBytes:    64 * 1024,
		}
	}

	// system http server (healthcheck, docs, metrics)
	{
		a.systemHttpServer = SystemHttpServerCreate()
	}
}

func (a *App) PreStartHook() {
	slog.Info("PreStartHook")
}

// startJobs — фоновые задачи; останавливаются отменой a.ctx (Stop), WaitJobs ждёт их завершения.
func (a *App) startJobs() {
	a.schedulerDone = make(chan struct{})
	go func() {
		defer close(a.schedulerDone)
		a.scheduler.Run(a.ctx)
	}()
	a.tgbotDone = make(chan struct{})
	go func() {
		defer close(a.tgbotDone)
		a.tgbot.Run(a.ctx)
	}()
}

func (a *App) Start() {
	slog.Info("Starting")

	// grpc server
	{
		err := a.grpcServer.Start()
		errCheck(err, "grpcServer.Start")
	}

	// http-gw server
	{
		go func() {
			err := a.httpServer.ListenAndServe()
			if err != nil && !errors.Is(err, http.ErrServerClosed) {
				// errCheck(err, "http-server stopped")
			}
		}()
		slog.Info("http-server started " + a.httpServer.Addr)
	}

	// system http server
	{
		go func() {
			err := a.systemHttpServer.ListenAndServe()
			if err != nil && !errors.Is(err, http.ErrServerClosed) {
				// errCheck(err, "system-http-server stopped")
			}
		}()
		slog.Info("system-http-server started " + a.systemHttpServer.Addr)
	}

	a.startJobs()
}

func (a *App) Listen() {
	signalCtx, signalCtxCancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer signalCtxCancel()

	// wait signal
	<-signalCtx.Done()
}

func (a *App) Stop() {
	slog.Info("Shutting down...")

	// stop context
	a.ctxCancel()

	// http-gw server
	{
		ctx, ctxCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer ctxCancel()

		if err := a.httpServer.Shutdown(ctx); err != nil {
			slog.Error("http-server shutdown error", "error", err)
			a.exitCode = 1
		}
	}

	// system http server
	{
		ctx, ctxCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer ctxCancel()

		if err := a.systemHttpServer.Shutdown(ctx); err != nil {
			slog.Error("system-http-server shutdown error", "error", err)
			a.exitCode = 1
		}
	}

	// grpc server
	a.grpcServer.Stop()
}

func (a *App) WaitJobs() {
	slog.Info("waiting jobs")

	// планировщик дописывает текущее сообщение (запрос в Telegram ≤ 10 с) и выходит;
	// бот обрывает long polling по отмене ctx сразу
	// общий срок на всех: Done() у контекста закрыт навсегда (time.After сработал бы только один раз)
	deadline, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	for name, done := range map[string]chan struct{}{"scheduler": a.schedulerDone, "tgbot": a.tgbotDone} {
		if done == nil {
			continue
		}
		select {
		case <-done:
		case <-deadline.Done():
			slog.Error(name + " did not stop in 20s")
			a.exitCode = 1
		}
	}
}

func (a *App) Exit() {
	slog.Info("Exit")

	if a.globalTracerCloser != nil {
		_ = a.globalTracerCloser.Close()
	}

	a.pgpool.Close()

	// flush stdout

	os.Exit(a.exitCode)
}

func errCheck(err error, msg string) {
	if err != nil {
		if msg != "" {
			err = fmt.Errorf("%s: %w", msg, err)
		}
		slog.Error(err.Error())
		os.Exit(1)
	}
}
