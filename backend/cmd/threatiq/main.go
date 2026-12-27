// Command threatiq runs the ThreatIQ API and its maintenance tasks.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Justdan111/ThreathIQ/backend/internal/api"
	"github.com/Justdan111/ThreathIQ/backend/internal/config"
	"github.com/Justdan111/ThreathIQ/backend/internal/db"
	"github.com/Justdan111/ThreathIQ/backend/internal/feeds"
	"github.com/Justdan111/ThreathIQ/backend/internal/live"
	"github.com/Justdan111/ThreathIQ/backend/internal/mail"
	"github.com/Justdan111/ThreathIQ/backend/internal/retention"
	"github.com/Justdan111/ThreathIQ/backend/internal/store"
)

const usage = `Usage: threatiq [command]

  serve            apply migrations and run the API (default)
  migrate          apply migrations and exit
  seed             add demo accounts and incidents (development only)
  promote <email>  make an existing user an admin
  reset-2fa <email>  turn off two-step sign-in for someone who lost their phone`

func main() {
	if err := run(); err != nil {
		slog.Error("stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cmd := "serve"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	switch cmd {
	case "serve", "migrate", "seed", "promote", "reset-2fa":
	default:
		fmt.Println(usage)
		return nil
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	st := store.New(pool)

	switch cmd {
	case "migrate":
		return nil
	case "seed":
		if cfg.Production {
			return errors.New("seed is for development only")
		}
		return seed(ctx, pool)
	case "promote":
		if len(os.Args) != 3 {
			return errors.New("usage: threatiq promote <email>")
		}
		if err := st.Promote(ctx, os.Args[2]); err != nil {
			return fmt.Errorf("promote %s (needs an account with a verified email): %w", os.Args[2], err)
		}
		fmt.Println(os.Args[2], "is now an admin")
		return nil
	case "reset-2fa":
		if len(os.Args) != 3 {
			return errors.New("usage: threatiq reset-2fa <email>")
		}
		u, err := st.UserByEmail(ctx, os.Args[2])
		if err == nil {
			err = st.DisableTwoStep(ctx, "", u.ID)
		}
		if err != nil {
			return fmt.Errorf("reset-2fa %s: %w", os.Args[2], err)
		}
		fmt.Println("Two-step sign-in is off for", os.Args[2])
		return nil
	}

	var sender mail.Sender = mail.Log{}
	if cfg.SMTPAddr != "" {
		sender = mail.SMTP{Addr: cfg.SMTPAddr, User: cfg.SMTPUser, Pass: cfg.SMTPPass, From: cfg.MailFrom}
	}
	hub := live.NewHub()
	handler, err := api.New(cfg, st, sender, hub).Handler()
	if err != nil {
		return err
	}
	go retention.Run(ctx, st, cfg.UploadDir)
	if cfg.Feeds {
		go feeds.Run(ctx, st, hub)
	}
	srv := &http.Server{
		Addr: cfg.Addr, Handler: handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute, // photos over a slow mobile connection
		WriteTimeout:      3 * time.Minute,
		IdleTimeout:       2 * time.Minute,
	}
	// Live streams never go idle, so cancel them for a shutdown to finish.
	base, cancel := context.WithCancel(context.Background())
	defer cancel()
	srv.BaseContext = func(net.Listener) context.Context { return base }
	srv.RegisterOnShutdown(cancel)

	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	slog.Info("listening", "addr", cfg.Addr)
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	grace, done := context.WithTimeout(context.Background(), 10*time.Second)
	defer done()
	return srv.Shutdown(grace)
}
