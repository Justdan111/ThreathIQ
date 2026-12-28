package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"log/slog"
	"net/http"
	netmail "net/mail"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/Justdan111/ThreathIQ/backend/internal/store"
)

const sessionCookie = "threatiq_session"

// bcryptCost is a variable only so that tests can lower it.
var bcryptCost = 12

type claims struct {
	Version int `json:"ver"`
	jwt.RegisteredClaims
}

type viewerKey struct{}

func viewer(r *http.Request) store.User {
	u, _ := r.Context().Value(viewerKey{}).(store.User)
	return u
}

// authenticate loads the user on every request, so role changes, password
// changes and account deletion take effect at once.
func (a *API) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !found {
			if c, err := r.Cookie(sessionCookie); err == nil {
				raw = c.Value
			}
		}
		var c claims
		_, err := jwt.ParseWithClaims(raw, &c, func(*jwt.Token) (any, error) { return a.cfg.JWTSecret, nil },
			jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
		if err != nil {
			fail(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sign in to continue.")
			return
		}
		u, err := a.store.UserByID(r.Context(), c.Subject)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			failErr(w, r, err)
			return
		}
		if err != nil || u.TokenVersion != c.Version {
			fail(w, http.StatusUnauthorized, "UNAUTHORIZED", "Your session has ended. Sign in again.")
			return
		}
		u.AdminPaused = a.cfg.Production && u.Role == "admin" && !u.TwoStep
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), viewerKey{}, u)))
	})
}

func requireVerifiedEmail(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !viewer(r).EmailVerified {
			fail(w, http.StatusForbidden, "EMAIL_UNVERIFIED", "Verify your email address first.")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !viewer(r).Admin() {
			fail(w, http.StatusForbidden, "FORBIDDEN", "Only admins can do this.")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *API) startSession(w http.ResponseWriter, u store.User, remember bool) (string, time.Time, error) {
	ttl := 24 * time.Hour
	if remember {
		ttl = 30 * 24 * time.Hour
	}
	now := time.Now()
	exp := now.Add(ttl)
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{u.TokenVersion, jwt.RegisteredClaims{
		Subject: u.ID, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(exp)}}).SignedString(a.cfg.JWTSecret)
	if err != nil {
		return "", exp, err
	}
	c := a.cookie(token)
	if remember {
		c.Expires = exp
	}
	http.SetCookie(w, c)
	return token, exp, nil
}

func (a *API) cookie(value string) *http.Cookie {
	return &http.Cookie{Name: sessionCookie, Value: value, Path: "/", HttpOnly: true,
		Secure: strings.HasPrefix(a.cfg.AppURL, "https://"), SameSite: http.SameSiteLaxMode}
}

// ---- validation ----

func checkPassword(p string) string {
	var upper, digit, special bool
	for _, c := range p {
		upper = upper || unicode.IsUpper(c)
		digit = digit || unicode.IsDigit(c)
		special = special || (!unicode.IsLetter(c) && !unicode.IsDigit(c) && !unicode.IsSpace(c))
	}
	switch {
	case utf8.RuneCountInString(p) < 12:
		return "Use at least 12 characters."
	case len(p) > 72: // bcrypt ignores anything past 72 bytes
		return "Use 72 characters or fewer."
	case !upper || !digit || !special:
		return "Include an uppercase letter, a number and a symbol."
	}
	return ""
}

func checkEmail(e string) bool {
	addr, err := netmail.ParseAddress(e)
	return err == nil && addr.Address == e && len(e) <= 254
}

// text trims a field and records a problem when its length is out of range.
func text(fields map[string]string, name, value string, minLen, maxLen int, problem string) string {
	value = strings.TrimSpace(value)
	if n := utf8.RuneCountInString(value); n < minLen || n > maxLen {
		fields[name] = problem
	}
	return value
}

// ---- handlers ----

func (a *API) register(w http.ResponseWriter, r *http.Request) {
	var in struct{ Name, Email, Password, ConfirmPassword, Organization string }
	if !readJSON(w, r, &in) {
		return
	}
	f := map[string]string{}
	in.Name = text(f, "name", in.Name, 2, 80, "Enter your name (2 to 80 characters).")
	in.Organization = text(f, "organization", in.Organization, 0, 120, "Use 120 characters or fewer.")
	in.Email = strings.TrimSpace(in.Email)
	if !checkEmail(in.Email) {
		f["email"] = "Enter a valid email address."
	}
	if p := checkPassword(in.Password); p != "" {
		f["password"] = p
	}
	if in.Password != in.ConfirmPassword {
		f["confirmPassword"] = "The passwords don't match."
	}
	// Everyone starts as a user; only the promote command makes admins.
	u := store.User{Name: in.Name, Email: in.Email, Organization: in.Organization}
	if len(f) > 0 {
		invalid(w, f)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcryptCost)
	if err != nil {
		failErr(w, r, err)
		return
	}
	u.PasswordHash = string(hash)
	if u, err = a.store.CreateUser(r.Context(), u); err != nil {
		failErr(w, r, err)
		return
	}
	if err := a.sendLink(r.Context(), u, "verify"); err != nil {
		slog.Error("verification email", "user", u.ID, "err", err)
	}
	if _, _, err := a.startSession(w, u, false); err != nil {
		failErr(w, r, err)
		return
	}
	ok(w, http.StatusCreated, u, "Account created. Please verify your email.")
}

// decoyHash keeps the response time alike whether or not the email exists.
var decoyHash = sync.OnceValue(func() []byte {
	h, _ := bcrypt.GenerateFromPassword([]byte("decoy"), bcryptCost)
	return h
})

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email, Password, Code string
		Remember              bool
	}
	if !readJSON(w, r, &in) {
		return
	}
	u, err := a.store.UserByEmail(r.Context(), strings.TrimSpace(in.Email))
	if errors.Is(err, store.ErrNotFound) {
		_ = bcrypt.CompareHashAndPassword(decoyHash(), []byte(in.Password))
		fail(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Wrong email or password.")
		return
	}
	if err != nil {
		failErr(w, r, err)
		return
	}
	if u.LockedUntil != nil && u.LockedUntil.After(time.Now()) {
		fail(w, http.StatusForbidden, "ACCOUNT_LOCKED", "Too many failed attempts. Try again in 15 minutes, or reset your password.")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)) != nil {
		if err := a.store.LoginFailed(r.Context(), u.ID); err != nil {
			failErr(w, r, err)
			return
		}
		fail(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Wrong email or password.")
		return
	}
	if u.TwoStep {
		if in.Code == "" {
			fail(w, http.StatusUnauthorized, "TWO_STEP_REQUIRED", "Enter the code from your authenticator app.")
			return
		}
		if codesLocked(w, u) {
			return
		}
		match, err := a.secondStep(r.Context(), u, in.Code)
		if err == nil && !match {
			if err = a.store.TwoStepFailed(r.Context(), u.ID); err == nil {
				invalid(w, map[string]string{"code": "That code isn't right, or was already used."})
				return
			}
		}
		if err != nil {
			failErr(w, r, err)
			return
		}
	}
	if err := a.store.LoginSucceeded(r.Context(), u.ID); err != nil {
		failErr(w, r, err)
		return
	}
	token, exp, err := a.startSession(w, u, in.Remember)
	if err != nil {
		failErr(w, r, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"token": token, "expiresAt": exp.UTC(), "user": u}, "")
}

func (a *API) logout(w http.ResponseWriter, r *http.Request) {
	c := a.cookie("")
	c.MaxAge = -1
	http.SetCookie(w, c)
	ok(w, http.StatusOK, nil, "Signed out.")
}

// sendLink stores a hashed single-use token and emails the link in the
// background, so timing doesn't show whether an account exists.
func (a *API) sendLink(ctx context.Context, u store.User, purpose string) error {
	token := rand.Text()
	hash := sha256.Sum256([]byte(token))
	ttl, path, subject, lead := 24*time.Hour, "/verify-email", "Verify your ThreatIQ email", "Confirm this address to start reporting. The link works for 24 hours."
	if purpose == "reset" {
		ttl, path, subject, lead = 30*time.Minute, "/reset-password", "Reset your ThreatIQ password", "Choose a new password. The link works for 30 minutes. If you didn't ask for this, ignore this email."
	}
	if err := a.store.SaveEmailToken(ctx, u.ID, purpose, hash[:], ttl); err != nil {
		return err
	}
	link := strings.TrimRight(a.cfg.AppURL, "/") + path + "?token=" + url.QueryEscape(token)
	go func() {
		if err := a.mail.Send(u.Email, subject, lead+"\n\n"+link+"\n"); err != nil {
			slog.Error("send email", "user", u.ID, "purpose", purpose, "err", err)
		}
	}()
	return nil
}

func (a *API) forgotPassword(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email string }
	if !readJSON(w, r, &in) {
		return
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if a.emailLimit.OnLimit(w, r, "reset:"+in.Email) {
		tooMany(w, r)
		return
	}
	u, err := a.store.UserByEmail(r.Context(), in.Email)
	if err == nil {
		err = a.sendLink(r.Context(), u, "reset")
	}
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		failErr(w, r, err)
		return
	}
	ok(w, http.StatusOK, nil, "If that email exists, a reset link has been sent.")
}

func (a *API) resetPassword(w http.ResponseWriter, r *http.Request) {
	var in struct{ Token, NewPassword string }
	if !readJSON(w, r, &in) {
		return
	}
	if p := checkPassword(in.NewPassword); p != "" {
		invalid(w, map[string]string{"newPassword": p})
		return
	}
	u, done := a.useLink(w, r, "reset", in.Token)
	if !done {
		return
	}
	if _, err := a.setPassword(r.Context(), u.ID, in.NewPassword); err != nil {
		failErr(w, r, err)
		return
	}
	ok(w, http.StatusOK, nil, "Password has been reset.")
}

func (a *API) verifyEmail(w http.ResponseWriter, r *http.Request) {
	var in struct{ Token string }
	if !readJSON(w, r, &in) {
		return
	}
	if _, done := a.useLink(w, r, "verify", in.Token); done {
		ok(w, http.StatusOK, nil, "Email verified.")
	}
}

func (a *API) useLink(w http.ResponseWriter, r *http.Request, purpose, token string) (store.User, bool) {
	hash := sha256.Sum256([]byte(token))
	u, err := a.store.UseEmailToken(r.Context(), purpose, hash[:])
	if errors.Is(err, store.ErrNotFound) {
		fail(w, http.StatusBadRequest, "INVALID_TOKEN", "This link has expired or was already used.")
		return u, false
	}
	if err != nil {
		failErr(w, r, err)
		return u, false
	}
	return u, true
}

func (a *API) setPassword(ctx context.Context, id, password string) (store.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return store.User{}, err
	}
	return a.store.SetPassword(ctx, id, string(hash))
}

func (a *API) me(w http.ResponseWriter, r *http.Request) { ok(w, http.StatusOK, viewer(r), "") }

func (a *API) updateMe(w http.ResponseWriter, r *http.Request) {
	var in struct{ Name, Organization, Phone string }
	if !readJSON(w, r, &in) {
		return
	}
	f := map[string]string{}
	in.Name = text(f, "name", in.Name, 2, 80, "Enter your name (2 to 80 characters).")
	in.Organization = text(f, "organization", in.Organization, 0, 120, "Use 120 characters or fewer.")
	in.Phone = text(f, "phone", in.Phone, 0, 30, "Use 30 characters or fewer.")
	if len(f) > 0 {
		invalid(w, f)
		return
	}
	u, err := a.store.UpdateProfile(r.Context(), viewer(r).ID, in.Name, in.Organization, in.Phone)
	if err != nil {
		failErr(w, r, err)
		return
	}
	ok(w, http.StatusOK, u, "Profile saved.")
}

// confirmPassword checks the current password before a sensitive change. Failures
// count towards the lockout, so a stolen session can't be used to guess it.
func (a *API) confirmPassword(w http.ResponseWriter, r *http.Request, field, password string) bool {
	u := viewer(r)
	if u.LockedUntil != nil && u.LockedUntil.After(time.Now()) {
		fail(w, http.StatusForbidden, "ACCOUNT_LOCKED", "Too many failed attempts. Try again in 15 minutes.")
		return false
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		if err := a.store.LoginFailed(r.Context(), u.ID); err != nil {
			failErr(w, r, err)
			return false
		}
		invalid(w, map[string]string{field: "That isn't your current password."})
		return false
	}
	return true
}

func (a *API) changePassword(w http.ResponseWriter, r *http.Request) {
	var in struct{ CurrentPassword, NewPassword string }
	if !readJSON(w, r, &in) {
		return
	}
	if p := checkPassword(in.NewPassword); p != "" {
		invalid(w, map[string]string{"newPassword": p})
		return
	}
	if !a.confirmPassword(w, r, "currentPassword", in.CurrentPassword) {
		return
	}
	u, err := a.setPassword(r.Context(), viewer(r).ID, in.NewPassword)
	if err == nil {
		_, _, err = a.startSession(w, u, false) // every other session is now signed out
	}
	if err != nil {
		failErr(w, r, err)
		return
	}
	ok(w, http.StatusOK, nil, "Password changed. Other devices have been signed out.")
}

func (a *API) deleteMe(w http.ResponseWriter, r *http.Request) {
	var in struct{ Password string }
	if !readJSON(w, r, &in) || !a.confirmPassword(w, r, "password", in.Password) {
		return
	}
	if err := a.store.DeleteUser(r.Context(), viewer(r).ID); err != nil {
		failErr(w, r, err)
		return
	}
	a.logout(w, r)
}

func (a *API) resendVerification(w http.ResponseWriter, r *http.Request) {
	u := viewer(r)
	if u.EmailVerified {
		ok(w, http.StatusOK, nil, "Your email is already verified.")
		return
	}
	if a.emailLimit.OnLimit(w, r, "verify:"+u.ID) {
		tooMany(w, r)
		return
	}
	if err := a.sendLink(r.Context(), u, "verify"); err != nil {
		failErr(w, r, err)
		return
	}
	ok(w, http.StatusOK, nil, "Verification email sent.")
}
