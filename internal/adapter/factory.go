package adapter

import (
	"fmt"

	"github.com/emsoaldin/goadesign-rest-api-boilerplate/internal/adapter/postgres"
	"github.com/emsoaldin/goadesign-rest-api-boilerplate/internal/config"
	"github.com/emsoaldin/goadesign-rest-api-boilerplate/internal/port"
)

// NewStore constructs a port.Store for the configured database driver.
// Add new drivers here (mysql, supabase, ...) without changing callers.
func NewStore(cfg config.DBConfig) (port.Store, error) {
	switch cfg.Driver {
	case "postgres", "postgresql", "pgsql":
		return postgres.NewStore(cfg)
	default:
		return nil, fmt.Errorf("unsupported DB_DRIVER %q (supported: postgres)", cfg.Driver)
	}
}
