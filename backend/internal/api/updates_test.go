package api

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Justdan111/ThreathIQ/backend/internal/store"
)

func TestOfficialUpdates(t *testing.T) {
	e := setup(t)
	ada, lee := e.user("ada", "user"), e.user("lee", "admin")
	post := func(over map[string]any) reply {
		m := map[string]any{"source": "police", "title": "Road closed for operation", "summary": "Police ask people to avoid the area until evening.",
			"severity": "high", "url": "https://www.npf.gov.ng/news/1", "hours": 24, "everyone": true}
		for k, v := range over {
			m[k] = v
		}
		return e.call("POST", "/admin/updates", lee, m)
	}
	e.want(e.call("POST", "/admin/updates", ada, map[string]any{}), 403, "FORBIDDEN")
	for _, bad := range []string{"http://npf.gov.ng/x", "https://npf.gov.ng.evil.com/x", "https://fakegov.ng/x", "https://npf.gov.ng@evil.com/", "javascript:alert(1)//.gov.ng"} {
		if r := e.want(post(map[string]any{"url": bad}), 422, "VALIDATION_ERROR"); r.Fields["url"] == "" {
			t.Errorf("%s was accepted as a government page", bad)
		}
	}
	e.want(post(map[string]any{"severity": "low"}), 422, "VALIDATION_ERROR")
	e.want(post(nil), 201, "")
	e.want(post(nil), 409, "DUPLICATE")
	if r := e.want(e.call("GET", "/notifications", ada, nil), 200, ""); !strings.Contains(r.raw, "Road closed for operation") {
		t.Errorf("everyone should hear: %s", r.raw)
	}

	// Agency news stays hidden until an admin publishes it.
	st, ctx := store.New(e.pool), context.Background()
	news := store.Update{Source: "nema", ExternalID: "n1", Title: "Flood advice", Summary: "Move to higher ground.", Severity: "low",
		URL: "https://nema.gov.ng/n1", Status: "review", PublishedAt: time.Now()}
	id, err := st.SaveFeedUpdate(ctx, news)
	if err != nil || id == "" {
		t.Fatal(id, err)
	}
	seen := func() bool {
		return strings.Contains(e.want(e.call("GET", "/updates", ada, nil), 200, "").raw, "Flood advice")
	}
	if seen() {
		t.Error("unreviewed news was shown")
	}
	e.want(e.call("GET", "/admin/updates", ada, nil), 403, "FORBIDDEN")
	e.want(e.call("POST", "/admin/updates/"+id, lee, map[string]string{"status": "published"}), 200, "")
	if !seen() {
		t.Error("published news is missing")
	}
	e.want(e.call("POST", "/admin/updates/"+id, lee, map[string]string{"status": "dismissed"}), 200, "")
	if again, err := st.SaveFeedUpdate(ctx, news); err != nil || again != "" || seen() {
		t.Errorf("reading the feed again must not bring back a dismissed item: %q %v", again, err)
	}
}

func TestWeatherWarningsReachFollowers(t *testing.T) {
	e := setup(t)
	in, out := e.user("in", "user"), e.user("out", "user")
	area := map[string]any{"label": "Home", "lat": 9.07, "lng": 7.47, "radiusKm": 5, "minSeverity": "medium"}
	e.want(e.call("POST", "/alert-areas", in, area), 201, "")
	area["lat"] = 12.0
	e.want(e.call("POST", "/alert-areas", out, area), 201, "")
	st, ctx := store.New(e.pool), context.Background()
	u := store.Update{Source: "nimet", ExternalID: "w1", Title: "Heat stress", Summary: "Drink water.", Severity: "medium", URL: "https://x",
		Status: "published", PublishedAt: time.Now()}
	var err error
	if u.ID, err = st.SaveFeedUpdate(ctx, u); err != nil {
		t.Fatal(err)
	}
	told, err := st.NotifyFollowers(ctx, u, func(lat, _ float64) bool { return lat < 10 })
	if err != nil || len(told) != 1 {
		t.Fatalf("told %v %v", told, err)
	}
	for tok, want := range map[string]bool{in: true, out: false} {
		if r := e.call("GET", "/notifications", tok, nil); strings.Contains(r.raw, "Heat stress") != want {
			t.Errorf("want %v: %s", want, r.raw)
		}
	}
	if err := st.EndUpdates(ctx, "nimet", []string{"w1"}); err != nil {
		t.Fatal(err)
	}
	if list, _ := st.Updates(ctx, "published"); len(list) != 1 || list[0].ExpiresAt == nil {
		t.Errorf("a cancelled warning should be marked as ended: %+v", list)
	}
}
