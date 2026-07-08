package setup

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	auth "github.com/basalam/backbone-auth-go"
	errs "github.com/basalam/backbone-errors-go"
	kafka "github.com/basalam/backbone-kafka-go"
	orm "github.com/basalam/backbone-orm-go"
	rediscache "github.com/basalam/backbone-redis-cache-go"
	"github.com/basalam/go-service-template/internal/database/repositories"
	"github.com/basalam/go-service-template/internal/sdks/internals/wallet"
	"github.com/basalam/go-service-template/internal/services"
)

// Repositories groups the service's data access — one field per repository.
type Repositories struct {
	Orders     repositories.OrderRepository
	OrderItems repositories.OrderItemRepository
}

// SDKs groups clients of other internal services.
type SDKs struct {
	Wallet *wallet.SDK
}

// Services groups the business services — one field per domain interface.
type Services struct {
	Orders services.OrderService
}

// App is the composition root shared by all four binaries (api, worker,
// scheduler, console): configuration, infrastructure connections, and the
// wired repositories/services. Build it once in main, Close it on shutdown.
type App struct {
	Cfg        *Settings
	Log        *slog.Logger
	DBs        *orm.Registry
	Cache      *rediscache.Cache
	Producer   *kafka.Producer
	Auth       auth.Authenticator
	Translator *errs.Translator

	Repos    Repositories
	SDKs     SDKs
	Services Services

	flushSentry func()
}

// Build assembles the whole application. Order matters: config → logger →
// sentry → infrastructure → repositories → SDKs → services.
func Build(ctx context.Context) (*App, error) {
	cfg := Config()
	app := &App{Cfg: cfg, Log: NewLogger(cfg)}

	flush, err := InitSentry(cfg)
	if err != nil {
		return nil, err
	}
	app.flushSentry = flush

	if app.DBs, err = Databases(ctx, cfg); err != nil {
		return nil, fmt.Errorf("setup: databases: %w", err)
	}
	if app.Cache, err = Redis(ctx, cfg); err != nil {
		app.Close()
		return nil, err
	}
	if app.Producer, err = KafkaProducer(cfg); err != nil {
		app.Close()
		return nil, err
	}
	if app.Translator, err = Translator(cfg); err != nil {
		app.Close()
		return nil, err
	}
	app.Auth = Authenticator(cfg, app.Cache)

	db := app.DBs.MustDB(orm.DefaultConn)
	app.Repos = Repositories{
		Orders:     repositories.NewOrderRepository(db),
		OrderItems: repositories.NewOrderItemRepository(db),
	}

	app.SDKs = SDKs{
		Wallet: wallet.New(wallet.Config{
			BaseURL:      cfg.WalletBaseURL,
			ClientSecret: cfg.WalletClientSecret,
			ServiceName:  cfg.AppName,
			Debug:        cfg.Debug,
		}),
	}

	app.Services = Services{
		Orders: services.NewOrderService(
			app.Repos.Orders,
			app.Repos.OrderItems,
			app.Producer,
			cfg.TopicOrderCreated,
			app.Log,
		),
	}

	return app, nil
}

// Close releases every connection; safe to call on a partially-built App.
func (a *App) Close() error {
	var errsAll []error
	if a.Producer != nil {
		a.Producer.Close()
	}
	if a.Cache != nil {
		if err := a.Cache.Client().Close(); err != nil {
			errsAll = append(errsAll, err)
		}
	}
	if a.DBs != nil {
		if err := a.DBs.CloseAll(); err != nil {
			errsAll = append(errsAll, err)
		}
	}
	if a.flushSentry != nil {
		a.flushSentry()
	}
	return errors.Join(errsAll...)
}
