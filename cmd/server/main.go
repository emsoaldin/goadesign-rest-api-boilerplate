package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	usersvr "github.com/emsoaldin/goadesign-rest-api-boilerplate/gen/http/user/server"
	genuser "github.com/emsoaldin/goadesign-rest-api-boilerplate/gen/user"
	"github.com/emsoaldin/goadesign-rest-api-boilerplate/internal/adapter"
	"github.com/emsoaldin/goadesign-rest-api-boilerplate/internal/auth"
	"github.com/emsoaldin/goadesign-rest-api-boilerplate/internal/config"
	"github.com/emsoaldin/goadesign-rest-api-boilerplate/internal/logging"
	"github.com/emsoaldin/goadesign-rest-api-boilerplate/internal/service"
	"github.com/emsoaldin/goadesign-rest-api-boilerplate/internal/transport"
	"github.com/joho/godotenv"
	goahttp "goa.design/goa/v3/http"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}

	log := logging.New(logging.Options{
		Level:  cfg.Log.Level,
		Format: cfg.Log.Format,
	})

	store, err := adapter.NewStore(cfg.DB)
	if err != nil {
		log.Error("connect_database", "error", err, "driver", cfg.DB.Driver)
		os.Exit(1)
	}
	defer store.Close()

	ctx := context.Background()
	if err := store.Migrate(ctx); err != nil {
		log.Error("migrate_database", "error", err)
		os.Exit(1)
	}

	hasher := auth.NewPasswordHasher()
	tokens := auth.NewTokenManager(cfg.JWT)
	userSvc := service.NewUserService(store, hasher, tokens)
	goaUser := transport.NewUserService(userSvc, tokens, log)

	endpoints := genuser.NewEndpoints(goaUser)

	mux := goahttp.NewMuxer()
	dec := goahttp.RequestDecoder
	enc := goahttp.ResponseEncoder
	eh := func(ctx context.Context, w http.ResponseWriter, err error) {
		log.Error("encode_response", "error", err)
	}

	userServer := usersvr.New(endpoints, mux, dec, enc, eh, nil)
	usersvr.Mount(mux, userServer)

	for _, m := range userServer.Mounts {
		log.Info("route_mounted",
			"method", m.Method,
			"verb", m.Verb,
			"pattern", m.Pattern,
		)
	}

	addr := fmt.Sprintf(":%s", cfg.HTTPPort)
	server := &http.Server{
		Addr:              addr,
		Handler:           logging.RequestMiddleware(log)(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Info("server_listening", "addr", addr, "db_driver", cfg.DB.Driver)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server_error", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	log.Info("server_shutting_down")
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown_error", "error", err)
	}
}
