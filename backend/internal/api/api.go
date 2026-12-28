// Package api is the HTTP layer: routing, input checks and the JSON envelope.
package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"

	"github.com/Justdan111/ThreathIQ/backend/internal/config"
	"github.com/Justdan111/ThreathIQ/backend/internal/live"
	"github.com/Justdan111/ThreathIQ/backend/internal/mail"
	"github.com/Justdan111/ThreathIQ/backend/internal/store"
)

type API struct {
	cfg    config.Config
	store  *store.Store
	mail   mail.Sender
	hub    *live.Hub
	decode chan struct{} // limits how many images are held in memory at once

	emailLimit, reportLimit *httprate.RateLimiter
}

func New(cfg config.Config, st *store.Store, m mail.Sender, hub *live.Hub) *API {
	return &API{cfg: cfg, store: st, mail: m, hub: hub, decode: make(chan struct{}, 2),
		emailLimit:  httprate.NewRateLimiter(5, time.Hour),
		reportLimit: httprate.NewRateLimiter(20, time.Hour)}
}

func (a *API) Handler() (http.Handler, error) {
	// Blocks other sites from making changes with a signed-in person's cookie.
	csrf := http.NewCrossOriginProtection()
	if err := csrf.AddTrustedOrigin(a.cfg.AppURL); err != nil {
		return nil, err
	}
	csrf.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fail(w, http.StatusForbidden, "CROSS_ORIGIN", "This request came from another site.")
	}))

	r := chi.NewRouter()
	r.Use(middleware.RequestID, logRequests, middleware.Recoverer, securityHeaders, csrf.Handler)
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		fail(w, http.StatusNotFound, "NOT_FOUND", "No such endpoint.")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		fail(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed.")
	})
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := a.store.Ping(r.Context()); err != nil {
			fail(w, http.StatusServiceUnavailable, "UNAVAILABLE", "Database unreachable.")
			return
		}
		ok(w, http.StatusOK, map[string]string{"status": "ok"}, "")
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Use(limit(60, a.byIP))
			r.Post("/register", a.register)
			r.Post("/login", a.login)
			r.Post("/logout", a.logout)
			r.Post("/forgot-password", a.forgotPassword)
			r.Post("/reset-password", a.resetPassword)
			r.Post("/verify-email", a.verifyEmail)
		})

		r.Group(func(r chi.Router) {
			r.Use(limit(600, a.byIP), a.authenticate, limit(300, byUser))
			r.Get("/me", a.me)
			r.Patch("/me", a.updateMe)
			r.Delete("/me", a.deleteMe)
			r.Post("/me/password", a.changePassword)
			r.Post("/me/verification", a.resendVerification)
			r.Post("/me/two-step", a.startTwoStep)
			r.Post("/me/two-step/enable", a.enableTwoStep)
			r.Post("/me/two-step/disable", a.disableTwoStep)
			r.Get("/events", a.events)

			r.Get("/incidents", a.listIncidents)
			r.Get("/incidents/map", a.mapPoints)
			r.Get("/incidents/nearby", a.nearby)
			r.Get("/incidents/{id}", a.getIncident)
			r.Get("/incidents/{id}/comments", a.listComments)
			r.Get("/evidence/{id}", a.getEvidence)

			r.Get("/dashboard/stats", a.stats)
			r.Get("/analytics", a.analytics)
			r.Get("/community/contributors", a.contributors)

			r.Get("/updates", a.updates)
			r.Get("/notifications", a.notifications)
			r.Post("/notifications/read", a.markRead)
			r.Get("/alert-areas", a.listAreas)
			r.Post("/alert-areas", a.addArea)
			r.Delete("/alert-areas/{id}", a.deleteArea)

			r.Group(func(r chi.Router) {
				r.Use(requireVerifiedEmail)
				r.Post("/incidents", a.createIncident)
				r.Put("/incidents/{id}/vote", a.vote)
				r.Post("/incidents/{id}/comments", a.addComment)
				r.Delete("/comments/{id}", a.deleteComment)
			})
			r.Group(func(r chi.Router) {
				r.Use(requireAdmin)
				r.Post("/incidents/{id}/review", a.review)
				r.Post("/incidents/{id}/reporter", a.reporter)
				r.Get("/admin/audit", a.auditLog)
				r.Get("/admin/updates", a.updatesToReview)
				r.Post("/admin/updates", a.postUpdate)
				r.Post("/admin/updates/{id}", a.decideUpdate)
			})
		})
	})
	return r, nil
}

// ---- responses ----

type envelope struct {
	Success bool              `json:"success"`
	Data    any               `json:"data,omitempty"`
	Message string            `json:"message,omitempty"`
	Error   string            `json:"error,omitempty"`
	Code    string            `json:"code,omitempty"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func write(w http.ResponseWriter, status int, e envelope) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(e)
}

func ok(w http.ResponseWriter, status int, data any, message string) {
	write(w, status, envelope{Success: true, Data: data, Message: message})
}

func fail(w http.ResponseWriter, status int, code, message string) {
	write(w, status, envelope{Error: message, Code: code})
}

func invalid(w http.ResponseWriter, fields map[string]string) {
	write(w, http.StatusUnprocessableEntity, envelope{Error: "Check the highlighted fields.", Code: "VALIDATION_ERROR", Fields: fields})
}

// failErr turns a store error into a response. Unknown errors are logged, and
// the caller sees only a generic message.
func failErr(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		fail(w, http.StatusNotFound, "NOT_FOUND", "Not found.")
	case errors.Is(err, store.ErrEmailExists):
		fail(w, http.StatusConflict, "EMAIL_EXISTS", "That email is already registered.")
	case errors.Is(err, store.ErrOwnReport):
		fail(w, http.StatusForbidden, "OWN_REPORT", "You can't do this on your own report.")
	case errors.Is(err, store.ErrTooOld):
		fail(w, http.StatusConflict, "TOO_OLD", "This report is too old for that. Its sensitive details have been deleted.")
	case errors.Is(err, store.ErrState):
		fail(w, http.StatusConflict, "INVALID_STATE", "The report's status has changed, so this no longer applies.")
	case errors.Is(err, store.ErrTwoStepOn):
		fail(w, http.StatusConflict, "INVALID_STATE", "Two-step sign-in is already on.")
	case errors.Is(err, store.ErrDuplicate):
		fail(w, http.StatusConflict, "DUPLICATE", "That page has already been posted.")
	case errors.Is(err, store.ErrLastAdmin):
		fail(w, http.StatusConflict, "LAST_ADMIN", "Make someone else an admin first.")
	case errors.Is(err, store.ErrLimit):
		fail(w, http.StatusConflict, "LIMIT_REACHED", "You can follow up to 10 areas.")
	default:
		if r.Context().Err() == nil {
			slog.Error("request failed", "path", r.URL.Path, "err", err, "request", middleware.GetReqID(r.Context()))
		}
		fail(w, http.StatusInternalServerError, "INTERNAL", "Something went wrong on our side. Try again.")
	}
}

func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		fail(w, http.StatusBadRequest, "BAD_REQUEST", "The request body isn't valid JSON.")
		return false
	}
	return true
}

// ---- middleware ----

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		start := time.Now()
		next.ServeHTTP(ww, r)
		slog.Info("request", "method", r.Method, "path", r.URL.Path, "status", ww.Status(),
			"ms", time.Since(start).Milliseconds(), "request", middleware.GetReqID(r.Context()))
	})
}

func limit(perMinute int, key httprate.KeyFunc) func(http.Handler) http.Handler {
	return httprate.LimitBy(perMinute, time.Minute, key, httprate.WithLimitHandler(tooMany))
}

func tooMany(w http.ResponseWriter, _ *http.Request) {
	fail(w, http.StatusTooManyRequests, "RATE_LIMITED", "Too many requests. Wait a little and try again.")
}

// byIP reads the address our own proxy recorded. Entries further left in
// X-Forwarded-For are supplied by the caller and can't be trusted.
func (a *API) byIP(r *http.Request) (string, error) {
	if n := a.cfg.ProxyHops; n > 0 {
		hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
		if len(hops) >= n {
			if ip := net.ParseIP(strings.TrimSpace(hops[len(hops)-n])); ip != nil {
				return httprate.CanonicalizeIP(ip.String()), nil
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	return httprate.CanonicalizeIP(host), err
}

func byUser(r *http.Request) (string, error) { return viewer(r).ID, nil }
