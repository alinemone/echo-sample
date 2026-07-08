package setup

import (
	"context"

	"github.com/basalam/backbone-orm-go"
)

// Databases registers every named connection of the service. The primary
// database is always "default"; add more connections by registering more
// names — repositories pick theirs with reg.MustDB(name).
func Databases(ctx context.Context, cfg *Settings) (*orm.Registry, error) {
	reg := orm.NewRegistry()
	if _, err := reg.Register(ctx, orm.DefaultConn, orm.ConnConfig{
		Host:     cfg.DBHost,
		Port:     cfg.DBPort,
		User:     cfg.DBUser,
		Password: cfg.DBPassword,
		Database: cfg.DBName,
		SSLMode:  cfg.DBSSLMode,
		MaxConns: cfg.DBMaxConns,
		Debug:    cfg.DBDebug,
	}); err != nil {
		return nil, err
	}
	if cfg.AnalyticsDatabaseURL != "" {
		if _, err := reg.Register(ctx, "analytics", orm.ConnConfig{
			DSN:      cfg.AnalyticsDatabaseURL,
			MaxConns: cfg.DBMaxConns,
		}); err != nil {
			_ = reg.CloseAll()
			return nil, err
		}
	}
	return reg, nil
}
