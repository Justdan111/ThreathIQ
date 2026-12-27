package api

import (
	"encoding/base32"
	"testing"
	"time"

	"github.com/Justdan111/ThreathIQ/backend/internal/store"
)

// The published RFC 6238 examples, cut to six digits.
func TestTOTPVectors(t *testing.T) {
	for at, want := range map[int64]string{59: "287082", 1111111109: "081804", 20000000000: "353130"} {
		if got := totp([]byte("12345678901234567890"), at/totpPeriod); got != want {
			t.Errorf("at %d: got %s, want %s", at, got, want)
		}
	}
}

func TestTwoStepSignIn(t *testing.T) {
	e := setup(t)
	old := e.user("root", "admin")
	login := func(code string) reply {
		return e.call("POST", "/auth/login", "", map[string]string{"email": "root@example.com", "password": pw, "code": code})
	}
	e.want(e.call("POST", "/me/two-step", old, map[string]string{"password": "wrong"}), 422, "VALIDATION_ERROR")
	var start struct{ Key, Link string }
	e.want(e.call("POST", "/me/two-step", old, map[string]string{"password": pw}), 200, "").into(t, &start)
	secret, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(start.Key)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Unix() / totpPeriod
	e.want(login(""), 200, "") // not on until a code has been confirmed
	e.want(e.call("POST", "/me/two-step/enable", old, map[string]string{"code": "abc"}), 422, "VALIDATION_ERROR")
	var on struct{ RecoveryCodes []string }
	e.want(e.call("POST", "/me/two-step/enable", old, map[string]string{"code": totp(secret, now)}), 200, "").into(t, &on)
	e.want(e.call("GET", "/me", old, nil), 401, "UNAUTHORIZED")

	e.want(login(""), 401, "TWO_STEP_REQUIRED")
	e.want(login(totp(secret, now)), 422, "VALIDATION_ERROR") // already used to turn it on
	e.want(login(totp(secret, now+1)), 200, "")
	var d struct{ Token string }
	e.want(login(on.RecoveryCodes[0]), 200, "").into(t, &d)
	e.want(login(on.RecoveryCodes[0]), 422, "VALIDATION_ERROR")

	e.want(e.call("POST", "/me/two-step", d.Token, map[string]string{"password": pw}), 409, "INVALID_STATE")
	e.want(e.call("POST", "/me/two-step/disable", d.Token, map[string]string{"password": pw, "code": "000"}), 422, "VALIDATION_ERROR")
	e.want(e.call("POST", "/me/two-step/disable", d.Token, map[string]string{"password": pw, "code": on.RecoveryCodes[1]}), 200, "")
	e.want(login(""), 200, "")
}

func TestProductionAdminsNeedTwoStep(t *testing.T) {
	e := setupWith(t, true)
	root := e.user("root", "admin")
	e.want(e.call("GET", "/admin/audit", root, nil), 403, "FORBIDDEN")
	var u store.User
	e.want(e.call("GET", "/me", root, nil), 200, "").into(t, &u)
	if !u.AdminPaused {
		t.Error("the app needs to know why admin tools are missing")
	}
}

func TestCodeGuessesLockTheAccount(t *testing.T) {
	e := setup(t)
	tok := e.user("ada", "user")
	guess := func(n int) {
		for range n {
			e.want(e.call("POST", "/auth/login", "", map[string]string{"email": "ada@example.com", "password": pw, "code": "nope"}), 422, "VALIDATION_ERROR")
		}
	}
	var start struct{ Key string }
	e.want(e.call("POST", "/me/two-step", tok, map[string]string{"password": pw}), 200, "").into(t, &start)
	secret, _ := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(start.Key)
	e.want(e.call("POST", "/me/two-step/enable", tok, map[string]string{"code": totp(secret, time.Now().Unix()/totpPeriod)}), 200, "")
	guess(9)
	e.want(e.call("POST", "/auth/forgot-password", "", map[string]string{"email": "ada@example.com"}), 200, "")
	e.want(e.call("POST", "/auth/reset-password", "", map[string]string{"token": e.mail.token(t, "ada@example.com"), "newPassword": pw}), 200, "")
	guess(1) // the tenth: a password reset must not start the count again
	e.want(e.call("POST", "/auth/login", "", map[string]string{"email": "ada@example.com", "password": pw, "code": "nope"}), 403, "ACCOUNT_LOCKED")

	// Guessing passwords must not lock codes, and a reset must lift that lock.
	cat := e.user("cat", "user")
	for range 10 {
		e.want(e.call("POST", "/auth/login", "", map[string]string{"email": "cat@example.com", "password": "nope"}), 401, "INVALID_CREDENTIALS")
	}
	e.want(e.call("POST", "/auth/forgot-password", "", map[string]string{"email": "cat@example.com"}), 200, "")
	e.want(e.call("POST", "/auth/reset-password", "", map[string]string{"token": e.mail.token(t, "cat@example.com"), "newPassword": pw}), 200, "")
	e.want(e.call("GET", "/me", cat, nil), 401, "UNAUTHORIZED")
	cat = e.login("cat@example.com", pw)
	e.want(e.call("POST", "/me/two-step", cat, map[string]string{"password": pw}), 200, "")

	ben := e.user("ben", "user")
	e.want(e.call("POST", "/me/two-step", ben, map[string]string{"password": pw}), 200, "")
	for range 10 {
		e.want(e.call("POST", "/me/two-step/enable", ben, map[string]string{"code": "nope"}), 422, "VALIDATION_ERROR")
	}
	e.want(e.call("POST", "/me/two-step/enable", ben, map[string]string{"code": "nope"}), 403, "ACCOUNT_LOCKED")
}
