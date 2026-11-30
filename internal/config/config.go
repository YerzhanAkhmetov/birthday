package config

import (
	"github.com/caarlos0/env/v9"
	_ "github.com/joho/godotenv/autoload"
)

var Conf = struct {
	Debug    bool   `env:"DEBUG" envDefault:"false"`
	LogLevel string `env:"LOG_LEVEL" envDefault:"info"`

	WithTracing   bool   `env:"WITH_TRACING" envDefault:"false"`
	JaegerAddress string `env:"JAEGER_ADDRESS"`

	// порты 284xx — не стандартные, чтобы не пересекаться с другими проектами на этом компьютере
	GrpcPort       string `env:"GRPC_PORT" envDefault:"28490"`        // только 127.0.0.1, наружу не нужен
	HttpPort       string `env:"HTTP_PORT" envDefault:"28480"`        // API (позже и сайт)
	SystemHttpPort string `env:"SYSTEM_HTTP_PORT" envDefault:"28403"` // /healthcheck, /docs, /metrics

	PgDsn string `env:"PG_DSN"`

	// вход (решение 26)
	JwtSecret     string `env:"JWT_SECRET"`     // ≥ 32 символов, иначе не стартуем
	AdminLogin    string `env:"ADMIN_LOGIN"`    // первый админ — если в БД нет ни одного активного админа
	AdminPassword string `env:"ADMIN_PASSWORD"` // после входа попросит сменить
	// cookie только по HTTPS + HSTS. Локально по http://localhost браузеры тоже принимают Secure.
	CookieSecure bool `env:"COOKIE_SECURE" envDefault:"true"`
	// за nginx: IP клиента брать из X-Real-IP. Без прокси — false, иначе IP можно подделать заголовком.
	TrustProxy bool `env:"TRUST_PROXY" envDefault:"false"`
	// 2FA админов через Telegram (решение 26). false — аварийный выключатель (WARN при старте).
	Admin2FA bool `env:"ADMIN_2FA" envDefault:"true"`

	// «сегодня» и время рассылки считаем в этой таймзоне (база таймзон встроена в бинарник — cmd/main.go)
	TzName string `env:"TZ_NAME" envDefault:"Asia/Almaty"`

	// Telegram (шаг 5). Пустой токен → приложение работает, рассылки нет (WARN в лог).
	TelegramBotToken string `env:"TELEGRAM_BOT_TOKEN"`
	// адрес Bot API; меняют только тесты (мок на стенде)
	TelegramApiUrl string `env:"TELEGRAM_API_URL" envDefault:"https://api.telegram.org"`
}{}

func init() {
	if err := env.Parse(&Conf); err != nil {
		panic(err)
	}
}
