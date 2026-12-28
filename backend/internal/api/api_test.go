package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/Justdan111/ThreathIQ/backend/internal/config"
	"github.com/Justdan111/ThreathIQ/backend/internal/db"
	"github.com/Justdan111/ThreathIQ/backend/internal/store"
)

const pw = "Correct-Horse-1"

func TestMain(m *testing.M) {
	bcryptCost = bcrypt.MinCost // the real cost takes minutes under the race detector
	os.Exit(m.Run())
}

type outbox struct {
	mu   sync.Mutex
	last map[string]string
}

func (o *outbox) Send(to, _, body string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.last[to] = body
	return nil
}

var tokenRE = regexp.MustCompile(`token=(\w+)`)

// token waits for the link emailed to an address and removes it.
func (o *outbox) token(t *testing.T, to string) string {
	t.Helper()
	for range 200 {
		o.mu.Lock()
		m := tokenRE.FindStringSubmatch(o.last[to])
		delete(o.last, to)
		o.mu.Unlock()
		if m != nil {
			return m[1]
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("no email to %s", to)
	return ""
}

type env struct {
	t    *testing.T
	url  string
	pool *pgxpool.Pool
	mail *outbox
	cfg  config.Config
}

// setup needs TEST_DATABASE_URL to name a disposable database: it is emptied.
func setup(t *testing.T) *env {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	var name string
	if err := pool.QueryRow(ctx, `SELECT current_database()`).Scan(&name); err != nil || !strings.HasSuffix(name, "_test") {
		t.Fatalf("refusing to empty database %q: its name must end in _test (%v)", name, err)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE users, incidents, audit_log CASCADE`); err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, pool: pool, mail: &outbox{last: map[string]string{}}, cfg: config.Config{
		AppURL: "http://localhost:3000", JWTSecret: []byte(strings.Repeat("k", 32)), UploadDir: t.TempDir()}}
	h, err := New(e.cfg, store.New(pool), e.mail).Handler()
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	e.url = srv.URL
	return e
}

type reply struct {
	status int
	Data   json.RawMessage
	Code   string
	Fields map[string]string
	raw    string
}

func (r reply) into(t *testing.T, v any) {
	t.Helper()
	if err := json.Unmarshal(r.Data, v); err != nil {
		t.Fatalf("%v in %s", err, r.raw)
	}
}

func (e *env) send(req *http.Request, token string) reply {
	e.t.Helper()
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	out := reply{status: res.StatusCode, raw: string(b)}
	_ = json.Unmarshal(b, &out)
	return out
}

func (e *env) call(method, path, token string, body any) reply {
	e.t.Helper()
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest(method, e.url+"/api/v1"+path, bytes.NewReader(b))
	return e.send(req, token)
}

func (e *env) want(r reply, status int, code string) reply {
	e.t.Helper()
	if r.status != status || r.Code != code {
		e.t.Fatalf("got %d %q, want %d %q: %s", r.status, r.Code, status, code, r.raw)
	}
	return r
}

func (e *env) login(email, password string) string {
	e.t.Helper()
	var d struct{ Token string }
	e.want(e.call("POST", "/auth/login", "", map[string]any{"email": email, "password": password}), 200, "").into(e.t, &d)
	return d.Token
}

// user makes a verified account with the given role and signs it in.
func (e *env) user(name, role string) string {
	e.t.Helper()
	email := name + "@example.com"
	e.want(e.call("POST", "/auth/register", "", reg(email)), 201, "")
	e.want(e.call("POST", "/auth/verify-email", "", map[string]string{"token": e.mail.token(e.t, email)}), 200, "")
	if _, err := e.pool.Exec(context.Background(), `UPDATE users SET role=$2, name=$3 WHERE email=$1`, email, role, name); err != nil {
		e.t.Fatal(err)
	}
	return e.login(email, pw)
}

func reg(email string) map[string]any {
	return map[string]any{"name": "Test Person", "email": email, "password": pw, "confirmPassword": pw}
}

func report(over map[string]any) map[string]any {
	m := map[string]any{"category": "theft", "title": "Phone snatched", "description": "A phone was taken near the bus stop.",
		"location": "Wuse Market, Abuja", "severity": "high", "lat": 9.0667, "lng": 7.4667, "anonymous": true}
	for k, v := range over {
		m[k] = v
	}
	return m
}

func (e *env) report(token string, over map[string]any) store.Incident {
	e.t.Helper()
	var i store.Incident
	e.want(e.call("POST", "/incidents", token, report(over)), 201, "").into(e.t, &i)
	return i
}

func (e *env) incident(token, id string) store.Incident {
	e.t.Helper()
	var i store.Incident
	e.want(e.call("GET", "/incidents/"+id, token, nil), 200, "").into(e.t, &i)
	return i
}

func TestRegistration(t *testing.T) {
	e := setup(t)
	bad := reg("not-an-email")
	bad["password"], bad["confirmPassword"] = "short", "other"
	if r := e.want(e.call("POST", "/auth/register", "", bad), 422, "VALIDATION_ERROR"); len(r.Fields) != 3 {
		t.Errorf("fields: %v", r.Fields)
	}

	sly := reg("Lead@example.com")
	sly["role"] = "admin"
	r := e.want(e.call("POST", "/auth/register", "", sly), 201, "")
	var u store.User
	r.into(t, &u)
	if u.Role != "user" {
		t.Errorf("nobody may register as an admin: %s", r.raw)
	}
	if strings.Contains(r.raw, "$2a$") {
		t.Error("password hash leaked")
	}
	e.want(e.call("POST", "/auth/register", "", reg("lead@EXAMPLE.com")), 409, "EMAIL_EXISTS")

	tok := e.login("lead@example.com", pw)
	e.want(e.call("POST", "/incidents", tok, report(nil)), 403, "EMAIL_UNVERIFIED")
	link := e.mail.token(t, "Lead@example.com")
	e.want(e.call("POST", "/auth/verify-email", "", map[string]string{"token": link}), 200, "")
	e.want(e.call("POST", "/auth/verify-email", "", map[string]string{"token": link}), 400, "INVALID_TOKEN")
	e.want(e.call("POST", "/incidents", tok, report(nil)), 201, "")
}

func TestLockout(t *testing.T) {
	e := setup(t)
	e.user("ada", "user")
	for range 10 {
		e.want(e.call("POST", "/auth/login", "", map[string]string{"email": "ada@example.com", "password": "nope"}), 401, "INVALID_CREDENTIALS")
	}
	e.want(e.call("POST", "/auth/login", "", map[string]string{"email": "ada@example.com", "password": pw}), 403, "ACCOUNT_LOCKED")
	e.want(e.call("POST", "/auth/login", "", map[string]string{"email": "nobody@example.com", "password": pw}), 401, "INVALID_CREDENTIALS")
}

func TestPasswordChangesEndSessions(t *testing.T) {
	e := setup(t)
	old := e.user("ada", "user")
	e.want(e.call("POST", "/auth/forgot-password", "", map[string]string{"email": "ada@example.com"}), 200, "")
	e.want(e.call("POST", "/auth/forgot-password", "", map[string]string{"email": "nobody@example.com"}), 200, "")
	link := e.mail.token(t, "ada@example.com")
	e.want(e.call("POST", "/auth/reset-password", "", map[string]string{"token": link, "newPassword": "weak"}), 422, "VALIDATION_ERROR")
	e.want(e.call("POST", "/auth/reset-password", "", map[string]string{"token": link, "newPassword": pw + "x"}), 200, "")
	e.want(e.call("GET", "/me", old, nil), 401, "UNAUTHORIZED")

	tok := e.login("ada@example.com", pw+"x")
	e.want(e.call("POST", "/me/password", tok, map[string]string{"currentPassword": "wrong", "newPassword": pw}), 422, "VALIDATION_ERROR")
	e.want(e.call("POST", "/me/password", tok, map[string]string{"currentPassword": pw + "x", "newPassword": pw}), 200, "")
	e.want(e.call("GET", "/me", tok, nil), 401, "UNAUTHORIZED")
}

func TestCookieSessionRefusesOtherSites(t *testing.T) {
	e := setup(t)
	e.user("ada", "user")
	b, _ := json.Marshal(map[string]string{"email": "ada@example.com", "password": pw})
	res, err := http.Post(e.url+"/api/v1/auth/login", "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	c := res.Cookies()[0]
	if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode {
		t.Errorf("weak cookie: %v", c)
	}
	for origin, want := range map[string]int{"https://evil.example": 403, "http://localhost:3000": 200} {
		req, _ := http.NewRequest("PATCH", e.url+"/api/v1/me", strings.NewReader(`{"name":"Ada"}`))
		req.AddCookie(c)
		req.Header.Set("Origin", origin)
		if r := e.send(req, ""); r.status != want {
			t.Errorf("%s: got %d, want %d", origin, r.status, want)
		}
	}
	e.want(e.call("GET", "/me", "forged.token.value", nil), 401, "UNAUTHORIZED")
}

func TestAnonymousReporterIsHidden(t *testing.T) {
	e := setup(t)
	reporter, other, admin := e.user("ada", "user"), e.user("ben", "user"), e.user("lee", "admin")
	hidden, open := e.report(reporter, nil), e.report(reporter, map[string]any{"anonymous": false, "category": "hazard"})

	for _, path := range []string{"/incidents/" + hidden.ID, "/incidents?category=theft"} {
		r := e.want(e.call("GET", path, other, nil), 200, "")
		if strings.Contains(r.raw, `"ada"`) || strings.Contains(r.raw, `"mine":true`) {
			t.Errorf("another user can identify the reporter at %s: %s", path, r.raw)
		}
	}
	if i := e.incident(other, open.ID); i.ReportedBy == nil || i.ReportedBy.Name != "ada" {
		t.Error("an open report should name the reporter")
	}
	if i := e.incident(admin, hidden.ID); i.ReportedBy == nil {
		t.Error("admins should see the reporter")
	}
	if i := e.incident(reporter, hidden.ID); !i.Mine {
		t.Error("reporters should recognise their own report")
	}
}

func TestPromoteAndDelete(t *testing.T) {
	e := setup(t)
	root, ada := e.user("root", "admin"), e.user("ada", "user")
	e.want(e.call("DELETE", "/me", root, map[string]string{"password": pw}), 409, "LAST_ADMIN")
	e.want(e.call("POST", "/auth/register", "", reg("squatter@example.com")), 201, "")
	if err := store.New(e.pool).Promote(context.Background(), "squatter@example.com"); err == nil {
		t.Error("an unverified address must not become an admin")
	}
	if err := store.New(e.pool).Promote(context.Background(), "ADA@example.com"); err != nil {
		t.Fatal(err)
	}
	var u store.User
	e.want(e.call("GET", "/me", ada, nil), 200, "").into(t, &u)
	if u.Role != "admin" {
		t.Errorf("promotion should apply to the current session: %s", u.Role)
	}
	e.want(e.call("DELETE", "/me", root, map[string]string{"password": "wrong"}), 422, "VALIDATION_ERROR")
	e.want(e.call("DELETE", "/me", root, map[string]string{"password": pw}), 200, "")
	e.want(e.call("GET", "/me", root, nil), 401, "UNAUTHORIZED")
}

func TestListing(t *testing.T) {
	e := setup(t)
	tok := e.user("ada", "user")
	for n, sev := range []string{"low", "critical", "medium"} {
		e.report(tok, map[string]any{"severity": sev, "title": fmt.Sprintf("Report 100%% number %d", n)})
	}
	type page struct {
		Incidents  []store.Incident
		Pagination struct{ Total, TotalPages int }
	}
	list := func(q string) (p page) {
		e.want(e.call("GET", "/incidents?"+q, tok, nil), 200, "").into(t, &p)
		return p
	}
	if p := list("limit=2&sort=severity"); len(p.Incidents) != 2 || p.Incidents[0].Severity != "critical" || p.Pagination.Total != 3 || p.Pagination.TotalPages != 2 {
		t.Errorf("paging: %+v", p)
	}
	if p := list("search=100%25"); p.Pagination.Total != 3 {
		t.Errorf("a percent sign should match literally: %d", p.Pagination.Total)
	}
	if p := list("search=_"); p.Pagination.Total != 0 {
		t.Errorf("an underscore is not a wildcard: %d", p.Pagination.Total)
	}
	e.want(e.call("GET", "/incidents?severity=bogus", tok, nil), 422, "VALIDATION_ERROR")
	e.want(e.call("GET", "/dashboard/stats", tok, nil), 200, "")
}

func TestClientIP(t *testing.T) {
	a := &API{cfg: config.Config{ProxyHops: 1}}
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("X-Forwarded-For", "1.1.1.1, 203.0.113.9")
	if ip, _ := a.byIP(r); ip != "203.0.113.9" {
		t.Errorf("a caller-supplied address was trusted: %s", ip)
	}
}
