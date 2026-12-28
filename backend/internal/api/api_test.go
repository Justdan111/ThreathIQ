package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"mime/multipart"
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
	"github.com/Justdan111/ThreathIQ/backend/internal/live"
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
func setup(t *testing.T) *env { return setupWith(t, false) }

func setupWith(t *testing.T, production bool) *env {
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
	if _, err := pool.Exec(ctx, `TRUNCATE users, incidents, audit_log, official_updates, feed_checks CASCADE`); err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, pool: pool, mail: &outbox{last: map[string]string{}}, cfg: config.Config{
		Production: production, AppURL: "http://localhost:3000", JWTSecret: []byte(strings.Repeat("k", 32)), UploadDir: t.TempDir()}}
	h, err := New(e.cfg, store.New(pool), e.mail, live.NewHub()).Handler()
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

	for _, path := range []string{"/incidents/" + hidden.ID, "/incidents?category=theft", "/incidents/map", "/incidents/nearby?category=theft&lat=9.0667&lng=7.4667", "/analytics"} {
		r := e.want(e.call("GET", path, other, nil), 200, "")
		if strings.Contains(r.raw, `"ada"`) || strings.Contains(r.raw, `"mine":true`) {
			t.Errorf("another user can identify the reporter at %s: %s", path, r.raw)
		}
	}
	if i := e.incident(other, open.ID); i.ReportedBy == nil || i.ReportedBy.Name != "ada" {
		t.Error("an open report should name the reporter")
	}
	if i := e.incident(admin, hidden.ID); i.ReportedBy != nil {
		t.Error("an admin must ask before seeing the reporter")
	}
	e.want(e.call("POST", "/incidents/"+hidden.ID+"/reporter", other, nil), 403, "FORBIDDEN")
	e.want(e.call("GET", "/admin/audit", other, nil), 403, "FORBIDDEN")
	var who store.Person
	e.want(e.call("POST", "/incidents/"+hidden.ID+"/reporter", admin, nil), 200, "").into(t, &who)
	var entries []store.AuditEntry
	r := e.want(e.call("GET", "/admin/audit", admin, nil), 200, "")
	r.into(t, &entries)
	if who.Name != "ada" || entries[0].Action != "reporter.view" || entries[0].Actor != "lee" || strings.Contains(r.raw, `"ada"`) {
		t.Errorf("looking must be logged without naming the reporter: %+v %s", who, r.raw)
	}
	if i := e.incident(reporter, hidden.ID); !i.Mine {
		t.Error("reporters should recognise their own report")
	}
	// The leaderboard must not count anonymous reports.
	e.want(e.call("POST", "/incidents/"+hidden.ID+"/review", admin, map[string]string{"status": "verified"}), 200, "")
	if r := e.call("GET", "/community/contributors", other, nil); strings.Contains(r.raw, "ada") {
		t.Errorf("leaderboard reveals an anonymous reporter: %s", r.raw)
	}
}

func TestVotesAndConfidence(t *testing.T) {
	e := setup(t)
	ada, ben, lee := e.user("ada", "user"), e.user("ben", "user"), e.user("lee", "admin")
	i := e.report(ada, nil)
	path := "/incidents/" + i.ID + "/vote"
	e.want(e.call("PUT", path, ada, map[string]string{"vote": "confirm"}), 403, "OWN_REPORT")
	vote := func(tok, v string) store.Incident {
		var out store.Incident
		e.want(e.call("PUT", path, tok, map[string]string{"vote": v}), 200, "").into(t, &out)
		return out
	}
	vote(ben, "confirm")
	if got := vote(ben, "confirm"); got.Confirmations != 1 || got.Confidence != i.Confidence+6 {
		t.Errorf("repeat votes must count once: %+v", got)
	}
	if got := vote(lee, "confirm"); got.Confidence != i.Confidence+12 {
		t.Errorf("two people should count twice: %d", got.Confidence)
	}
	if got := vote(ben, "flag"); got.Confirmations != 1 || got.Flags != 1 {
		t.Errorf("changing a vote: %+v", got)
	}
	vote(lee, "")
	if got := vote(ben, ""); got.Confidence != i.Confidence || got.MyVote != nil {
		t.Errorf("withdrawing should restore the score: %+v", got)
	}
}

func TestReviewAndAlerts(t *testing.T) {
	e := setup(t)
	ada, near, far, lee := e.user("ada", "user"), e.user("near", "user"), e.user("far", "user"), e.user("lee", "admin")
	area := map[string]any{"label": "Home", "lat": 9.07, "lng": 7.47, "radiusKm": 5, "minSeverity": "high"}
	e.want(e.call("POST", "/alert-areas", near, area), 201, "")
	area["lat"], area["lng"] = 6.45, 3.47
	e.want(e.call("POST", "/alert-areas", far, area), 201, "")
	unread := func(tok string) int {
		var d struct{ Unread int }
		e.want(e.call("GET", "/notifications", tok, nil), 200, "").into(t, &d)
		return d.Unread
	}

	i := e.report(ada, map[string]any{"severity": "critical"})
	if unread(lee) != 1 {
		t.Error("admins should hear about critical reports")
	}
	path := "/incidents/" + i.ID + "/review"
	for _, tok := range []string{ada, near} {
		e.want(e.call("POST", path, tok, map[string]string{"status": "verified"}), 403, "FORBIDDEN")
	}
	e.want(e.call("POST", path, lee, map[string]string{"status": "rejected"}), 422, "VALIDATION_ERROR")
	e.want(e.call("POST", path, lee, map[string]string{"status": "resolved"}), 409, "INVALID_STATE")
	if unread(near) != 0 {
		t.Error("nobody should be alerted before a review")
	}
	if r := e.want(e.call("POST", path, lee, map[string]string{"status": "verified", "note": "PRIVATE"}), 200, ""); strings.Contains(r.raw, "PRIVATE") {
		t.Error("only a rejection may carry a note")
	}
	if n, f, a := unread(near), unread(far), unread(ada); n != 1 || f != 0 || a != 1 {
		t.Errorf("near=%d far=%d reporter=%d, want 1 0 1", n, f, a)
	}
	e.want(e.call("POST", "/notifications/read", near, map[string]string{}), 200, "")
	if unread(near) != 0 {
		t.Error("mark all as read")
	}

	own := e.report(lee, map[string]any{"title": "Admin's own report"})
	e.want(e.call("POST", "/incidents/"+own.ID+"/review", lee, map[string]string{"status": "verified"}), 403, "OWN_REPORT")

	e.want(e.call("POST", path, lee, map[string]string{"status": "rejected", "note": "Duplicate"}), 200, "")
	for q, want := range map[string]bool{"": false, "?status=rejected": true} {
		if r := e.want(e.call("GET", "/incidents"+q, lee, nil), 200, ""); strings.Contains(r.raw, i.ID) != want {
			t.Errorf("rejected report listed to an admin with %q: want %v", q, want)
		}
	}
	e.want(e.call("GET", "/incidents/"+i.ID, near, nil), 404, "NOT_FOUND")
	e.want(e.call("POST", "/incidents/"+i.ID+"/comments", near, map[string]string{"body": "hello"}), 404, "NOT_FOUND")
	e.want(e.call("GET", "/incidents/"+i.ID, ada, nil), 200, "")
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
	var an store.Analytics
	e.want(e.call("GET", "/analytics?days=7", tok, nil), 200, "").into(t, &an)
	if len(an.Daily) != 7 || an.Daily[6].Critical != 1 {
		t.Errorf("analytics should end today: %+v", an.Daily)
	}
}

func TestEvidence(t *testing.T) {
	e := setup(t)
	ada, ben, lee := e.user("ada", "user"), e.user("ben", "user"), e.user("lee", "admin")
	var pic bytes.Buffer
	if err := png.Encode(&pic, image.NewRGBA(image.Rect(0, 0, 40, 30))); err != nil {
		t.Fatal(err)
	}
	pic.WriteString("SECRET-GPS-9.0667") // stands in for embedded metadata
	upload := func(file []byte) reply {
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		b, _ := json.Marshal(report(nil))
		_ = mw.WriteField("report", string(b))
		fw, _ := mw.CreateFormFile("evidence", "../../x.png")
		_, _ = fw.Write(file)
		mw.Close()
		req, _ := http.NewRequest("POST", e.url+"/api/v1/incidents", &body)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		return e.send(req, ada)
	}
	e.want(upload([]byte("<script>alert(1)</script>")), 422, "VALIDATION_ERROR")
	var i store.Incident
	e.want(upload(pic.Bytes()), 201, "").into(t, &i)
	if len(i.Evidence) != 1 || i.Evidence[0].Width != 40 {
		t.Fatalf("evidence: %+v", i.Evidence)
	}
	path := "/evidence/" + i.Evidence[0].ID
	r := e.want(e.call("GET", path, ben, nil), 200, "")
	if !strings.HasPrefix(r.raw, "\xff\xd8") || strings.Contains(r.raw, "SECRET-GPS") {
		t.Error("photos must be re-encoded without metadata")
	}
	e.want(e.call("GET", path, "", nil), 401, "UNAUTHORIZED")
	e.want(e.call("POST", "/incidents/"+i.ID+"/review", lee, map[string]string{"status": "rejected", "note": "No"}), 200, "")
	e.want(e.call("GET", path, ben, nil), 404, "NOT_FOUND")
	files, _ := os.ReadDir(e.cfg.UploadDir)
	if len(files) != 1 {
		t.Errorf("a refused upload left files behind: %d", len(files))
	}
}

func TestLiveEvents(t *testing.T) {
	e := setup(t)
	ada, ben := e.user("ada", "user"), e.user("ben", "user")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", e.url+"/api/v1/events", nil)
	req.Header.Set("Authorization", "Bearer "+ben)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	i := e.report(ada, nil)
	var got string
	buf := make([]byte, 512)
	for !strings.Contains(got, i.ID) {
		n, err := res.Body.Read(buf)
		if err != nil {
			t.Fatalf("stream ended: %v after %q", err, got)
		}
		got += string(buf[:n])
	}
	if strings.Contains(got, "Phone") {
		t.Error("events must not carry report content")
	}
}

func TestClientIP(t *testing.T) {
	a := &API{cfg: config.Config{ProxyHops: 1}}
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("X-Forwarded-For", "1.1.1.1, 203.0.113.9")
	if ip, _ := a.byIP(r); ip != "203.0.113.9" {
		t.Errorf("a caller-supplied address was trusted: %s", ip)
	}
}
