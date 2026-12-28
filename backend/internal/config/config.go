// Package config reads settings from the environment.
package config

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Production  bool
	Addr        string
	DatabaseURL string
	JWTSecret   []byte
	// AppURL is the public address of the web app: used in emailed links and as
	// the only cross-origin caller allowed to make changes with a cookie.
	AppURL    string
	UploadDir string
	Feeds     bool // read official alerts from the internet
	// ProxyHops is how many trusted proxies sit in front of the API. With 0 the
	// socket address is the client; with n, the nth X-Forwarded-For from the right.
	ProxyHops int

	SMTPAddr, SMTPUser, SMTPPass, MailFrom string
}

func Load() (Config, error) {
	mode := env("APP_ENV", "development")
	if mode != "development" && mode != "production" {
		return Config{}, fmt.Errorf("APP_ENV must be development or production, not %q", mode)
	}
	c := Config{
		Production:  mode == "production",
		Addr:        env("ADDR", "127.0.0.1:8081"),
		DatabaseURL: env("DATABASE_URL", "postgres://threatiq:threatiq@127.0.0.1:5433/threatiq?sslmode=disable"),
		JWTSecret:   []byte(os.Getenv("JWT_SECRET")),
		AppURL:      env("APP_URL", "http://localhost:3000"),
		UploadDir:   env("UPLOAD_DIR", "./data/uploads"),
		Feeds:       env("FEEDS", "on") != "off",
		SMTPAddr:    os.Getenv("SMTP_ADDR"),
		SMTPUser:    os.Getenv("SMTP_USER"),
		SMTPPass:    os.Getenv("SMTP_PASS"),
		MailFrom:    env("MAIL_FROM", "ThreatIQ <no-reply@localhost>"),
	}
	hops, err := strconv.Atoi(env("PROXY_HOPS", "0"))
	if err != nil || hops < 0 {
		return c, errors.New("PROXY_HOPS must be a whole number, 0 or more")
	}
	c.ProxyHops = hops
	if len(c.JWTSecret) == 0 && !c.Production {
		// Random, so a server started without settings can't be signed in to with
		// a secret published in this repository. Restarting ends every session.
		c.JWTSecret = make([]byte, 32)
		_, _ = rand.Read(c.JWTSecret) // never fails
	}
	if len(c.JWTSecret) < 32 {
		return c, errors.New("JWT_SECRET must be at least 32 characters")
	}
	if c.Production {
		for _, k := range []string{"JWT_SECRET", "DATABASE_URL", "APP_URL", "SMTP_ADDR", "MAIL_FROM", "PROXY_HOPS"} {
			if os.Getenv(k) == "" {
				return c, fmt.Errorf("%s is required when APP_ENV=production", k)
			}
		}
	}
	return c, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
