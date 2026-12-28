package api

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Justdan111/ThreathIQ/backend/internal/store"
)

// Two-step sign-in follows RFC 6238 with the settings every authenticator app
// supports: SHA-1, six digits, 30 seconds.
const (
	totpPeriod    = 30
	recoveryCodes = 8
)

func totp(secret []byte, step int64) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(step))
	mac := hmac.New(sha1.New, secret)
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	at := sum[len(sum)-1] & 0x0f
	return fmt.Sprintf("%06d", (binary.BigEndian.Uint32(sum[at:at+4])&0x7fffffff)%1_000_000)
}

// matchTOTP accepts the codes either side of now, since phone clocks drift.
func matchTOTP(secret []byte, code string, now time.Time) (int64, bool) {
	current := now.Unix() / totpPeriod
	for _, step := range []int64{current, current - 1, current + 1} {
		if subtle.ConstantTimeCompare([]byte(totp(secret, step)), []byte(code)) == 1 {
			return step, true
		}
	}
	return 0, false
}

func (a *API) sealer() (cipher.AEAD, error) {
	key, err := hkdf.Key(sha256.New, a.cfg.JWTSecret, nil, "threatiq two-step secrets", 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

// openSecret decrypts a stored secret. Binding it to the user id means a secret
// copied onto another account is useless.
func (a *API) openSecret(userID string, sealed []byte) ([]byte, error) {
	g, err := a.sealer()
	if err != nil {
		return nil, err
	}
	return g.Open(nil, nil, sealed, []byte(userID))
}

// codesLocked answers the request when too many wrong codes have been tried.
func codesLocked(w http.ResponseWriter, u store.User) bool {
	if u.TOTPLockedUntil == nil || u.TOTPLockedUntil.Before(time.Now()) {
		return false
	}
	fail(w, http.StatusForbidden, "ACCOUNT_LOCKED", "Too many wrong codes. Try again in 15 minutes.")
	return true
}

func tidyCode(c string) string {
	return strings.ToUpper(strings.NewReplacer(" ", "", "-", "").Replace(c))
}

// secondStep checks an app code or a recovery code. Each works once.
func (a *API) secondStep(ctx context.Context, u store.User, code string) (bool, error) {
	code = tidyCode(code)
	if len(code) != 6 {
		hash := sha256.Sum256([]byte(code))
		return a.store.UseRecoveryCode(ctx, u.ID, hash[:])
	}
	secret, err := a.openSecret(u.ID, u.TOTPSecret)
	if err != nil {
		return false, fmt.Errorf("two-step secret unreadable, was JWT_SECRET changed? %w", err)
	}
	step, match := matchTOTP(secret, code, time.Now())
	if !match {
		return false, nil
	}
	return a.store.UseTwoStepCode(ctx, u.ID, step)
}

func (a *API) startTwoStep(w http.ResponseWriter, r *http.Request) {
	var in struct{ Password string }
	if !readJSON(w, r, &in) || !a.confirmPassword(w, r, "password", in.Password) {
		return
	}
	u := viewer(r)
	secret := make([]byte, 20)
	_, _ = rand.Read(secret) // never fails
	g, err := a.sealer()
	if err != nil {
		failErr(w, r, err)
		return
	}
	if err := a.store.StartTwoStep(r.Context(), u.ID, g.Seal(nil, nil, secret, []byte(u.ID))); err != nil {
		failErr(w, r, err)
		return
	}
	key := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(secret)
	link := "otpauth://totp/" + url.PathEscape("ThreatIQ:"+u.Email) + "?" + url.Values{"secret": {key}, "issuer": {"ThreatIQ"}}.Encode()
	ok(w, http.StatusOK, map[string]string{"key": key, "link": link}, "")
}

func (a *API) enableTwoStep(w http.ResponseWriter, r *http.Request) {
	var in struct{ Code string }
	if !readJSON(w, r, &in) {
		return
	}
	u := viewer(r)
	if u.TwoStep || len(u.TOTPPending) == 0 {
		fail(w, http.StatusConflict, "INVALID_STATE", "Start two-step sign-in again.")
		return
	}
	secret, err := a.openSecret(u.ID, u.TOTPPending)
	if err != nil {
		failErr(w, r, err)
		return
	}
	if codesLocked(w, u) {
		return
	}
	step, match := matchTOTP(secret, tidyCode(in.Code), time.Now())
	if !match {
		if err := a.store.TwoStepFailed(r.Context(), u.ID); err != nil {
			failErr(w, r, err)
			return
		}
		invalid(w, map[string]string{"code": "That code isn't right. Check your phone's clock and use the newest code."})
		return
	}
	codes, hashes := make([]string, recoveryCodes), make([][]byte, recoveryCodes)
	for i := range codes {
		c := rand.Text()[:16]
		h := sha256.Sum256([]byte(c))
		codes[i], hashes[i] = c[:4]+"-"+c[4:8]+"-"+c[8:12]+"-"+c[12:], h[:]
	}
	u, err = a.store.EnableTwoStep(r.Context(), u.ID, u.TOTPPending, step, hashes)
	if err == nil {
		_, _, err = a.startSession(w, u, false) // every other session is now signed out
	}
	if err != nil {
		failErr(w, r, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"recoveryCodes": codes}, "Two-step sign-in is on.")
}

func (a *API) disableTwoStep(w http.ResponseWriter, r *http.Request) {
	var in struct{ Password, Code string }
	if !readJSON(w, r, &in) || !a.confirmPassword(w, r, "password", in.Password) {
		return
	}
	u := viewer(r)
	if !u.TwoStep {
		ok(w, http.StatusOK, nil, "Two-step sign-in is off.")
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
	if err == nil {
		err = a.store.DisableTwoStep(r.Context(), u.ID, u.ID)
	}
	respond(w, r, nil, err)
}
