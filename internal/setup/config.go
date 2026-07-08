package setup

import (
	"sync"
	"time"

	"github.com/basalam/backbone-config-go"
)

// Settings is the single typed configuration of the service — the Go
// counterpart of setup/config.py's pydantic BaseSettings. Every field has a
// sane local default; production values come from real environment
// variables (or a .env file next to the binary during development).
type Settings struct {
	AppName string `env:"APP_NAME" envDefault:"go-service-template"`
	AppEnv  string `env:"APP_ENV" envDefault:"local"` // local | staging | production
	Debug   bool   `env:"DEBUG" envDefault:"true"`

	HTTPPort int `env:"HTTP_PORT" envDefault:"8080"`

	// Primary database ("default" connection), configured field-by-field.
	DBHost     string `env:"DB_HOST" envDefault:"localhost"`
	DBPort     int    `env:"DB_PORT" envDefault:"5432"`
	DBUser     string `env:"DB_USER" envDefault:"postgres"`
	DBPassword string `env:"DB_PASSWORD" envDefault:"postgres"`
	DBName     string `env:"DB_NAME" envDefault:"app"`
	DBSSLMode  string `env:"DB_SSLMODE" envDefault:"disable"` // disable | require | verify-ca | verify-full
	DBMaxConns int32  `env:"DB_MAX_CONNS" envDefault:"10"`
	DBDebug    bool   `env:"DB_DEBUG" envDefault:"false"`

	// Optional second database (analytics demo). Shown as the full-DSN
	// escape hatch — ConnConfig accepts either style; see database.go.
	AnalyticsDatabaseURL string `env:"ANALYTICS_DATABASE_URL"`

	RedisHost     string `env:"REDIS_HOST" envDefault:"localhost"`
	RedisPort     int    `env:"REDIS_PORT" envDefault:"6379"`
	RedisDB       int    `env:"REDIS_DB" envDefault:"0"`
	RedisPassword string `env:"REDIS_PASSWORD"`

	// Auth microservice. In TEST_MODE the Authorization header IS the user
	// id and the Permissions header is a CSV — no auth service needed.
	AuthBaseURL  string        `env:"AUTH_BASE_URL" envDefault:"https://auth.basalam.com"`
	AuthWhoAmI   string        `env:"AUTH_WHOAMI_PATH" envDefault:"/v1/whoami"`
	AuthCacheTTL time.Duration `env:"AUTH_CACHE_TTL" envDefault:"5m"`
	TestMode     bool          `env:"TEST_MODE" envDefault:"false"`

	// ClientSecrets authenticates service-to-service callers:
	// CLIENT_SECRETS=order_processing:secret1,wallet:secret2
	ClientSecrets map[string]string `env:"CLIENT_SECRETS"`

	KafkaBrokers      []string `env:"KAFKA_BROKERS" envDefault:"localhost:9092"`
	KafkaGroupID      string   `env:"KAFKA_GROUP_ID" envDefault:"go-service-template"`
	TopicOrderCreated string   `env:"TOPIC_ORDER_CREATED" envDefault:"order.created"`

	SentryDSN     string `env:"SENTRY_DSN"`
	MetricsSecret string `env:"METRICS_SECRET" envDefault:"local-metrics-secret"`
	LogLevel      string `env:"LOG_LEVEL" envDefault:"info"` // debug | info | warn | error

	TranslationPath string `env:"TRANSLATION_PATH" envDefault:"resources/translation/phrases.json"`
	Timezone        string `env:"TIMEZONE" envDefault:"Asia/Tehran"`

	// Example internal SDK target (see internal/sdks/internals/wallet).
	WalletBaseURL      string `env:"WALLET_BASE_URL" envDefault:"http://localhost:9091"`
	WalletClientSecret string `env:"WALLET_CLIENT_SECRET"`
}

// Config returns the process-wide settings singleton.
var Config = sync.OnceValue(func() *Settings {
	return config.MustLoad[Settings]()
})
