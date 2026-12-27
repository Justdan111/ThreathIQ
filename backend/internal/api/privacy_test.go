package api

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Justdan111/ThreathIQ/backend/internal/retention"
	"github.com/Justdan111/ThreathIQ/backend/internal/store"
)

const exactLat, exactLng = 9.066712, 7.466734

func TestExactPositionIsHidden(t *testing.T) {
	e := setup(t)
	ada, ben, lee := e.user("ada", "user"), e.user("ben", "user"), e.user("lee", "admin")
	at := map[string]any{"lat": exactLat, "lng": exactLng}
	i := e.report(ada, at)
	for who, tok := range map[string]string{"reporter": ada, "admin": lee} {
		if got := e.incident(tok, i.ID); *got.Lat != exactLat || got.Approximate {
			t.Errorf("the %s should see the exact spot: %v", who, *got.Lat)
		}
	}
	seen := e.incident(ben, i.ID)
	if !seen.Approximate || *seen.Lat == exactLat || math.Abs(*seen.Lat-exactLat) > 0.01 || math.Abs(*seen.Lng-exactLng) > 0.01 {
		t.Errorf("others should see a nearby spot: %v %v", *seen.Lat, *seen.Lng)
	}
	for _, path := range []string{"/incidents", "/incidents/map", "/incidents/nearby?category=theft&lat=9.0667&lng=7.4667", "/dashboard/stats"} {
		r := e.want(e.call("GET", path, ben, nil), 200, "")
		if !strings.Contains(r.raw, i.ID) || strings.Contains(r.raw, "9.066712") || strings.Contains(r.raw, "7.466734") {
			t.Errorf("%s: %s", path, r.raw)
		}
	}

	// Answers must depend on the blurred spot alone: move the real one within its
	// square and nothing anyone else can ask should change.
	near := "/incidents/nearby?category=theft&lat=9.09&lng=7.4667"
	before := e.call("GET", near, ben, nil).raw
	if _, err := e.pool.Exec(context.Background(), `UPDATE incidents SET lat=9.0601, lng=7.4699 WHERE id=$1`, i.ID); err != nil {
		t.Fatal(err)
	}
	if after := e.call("GET", near, ben, nil).raw; after != before {
		t.Errorf("a search gave away the real position:\n%s\n%s", before, after)
	}
	if got := e.incident(ben, i.ID); *got.Lat != *seen.Lat || *got.Lng != *seen.Lng {
		t.Error("the blurred spot gave away movement within the square")
	}
}

func TestOldReportsLoseSensitiveDetails(t *testing.T) {
	e := setup(t)
	ctx, st := context.Background(), store.New(e.pool)
	ada, lee := e.user("ada", "user"), e.user("lee", "admin")
	at := map[string]any{"lat": exactLat, "lng": exactLng}
	old, recent := e.report(ada, at), e.report(ada, at)
	named := e.report(ada, map[string]any{"anonymous": false})
	photo := func(id, incident string) string {
		if _, err := e.pool.Exec(ctx, `INSERT INTO evidence (id, incident_id, width, height) VALUES ($1,$2,1,1)`, id, incident); err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(e.cfg.UploadDir, id+".jpg")
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	oldPhoto, recentPhoto := photo("evd_old", old.ID), photo("evd_recent", recent.ID)
	e.want(e.call("POST", "/incidents/"+old.ID+"/review", lee, map[string]string{"status": "verified"}), 200, "")
	if _, err := e.pool.Exec(ctx, `UPDATE incidents SET created_at=now()-interval '91 days' WHERE id=ANY($1)`, []string{old.ID, named.ID}); err != nil {
		t.Fatal(err)
	}
	blurred := e.incident(e.user("ben", "user"), old.ID)

	if n, err := retention.Clean(ctx, st, e.cfg.UploadDir); n != 2 || err != nil {
		t.Fatalf("cleaned %d, %v", n, err)
	}
	if n, err := retention.Clean(ctx, st, e.cfg.UploadDir); n != 0 || err != nil {
		t.Errorf("a second run should find nothing: %d, %v", n, err)
	}
	if _, err := os.Stat(oldPhoto); !os.IsNotExist(err) {
		t.Error("the old photo is still on disk")
	}
	if _, err := os.Stat(recentPhoto); err != nil {
		t.Error("a recent photo was deleted")
	}
	got := e.incident(lee, old.ID)
	if !got.DetailsRemoved || !got.Approximate || len(got.Evidence) != 0 || *got.Lat != *blurred.Lat || *got.Lng != *blurred.Lng {
		t.Errorf("old report: %+v", got)
	}
	e.want(e.call("POST", "/incidents/"+old.ID+"/reporter", lee, nil), 404, "NOT_FOUND")
	if e.incident(ada, old.ID).Mine {
		t.Error("an old anonymous report is still linked to its reporter")
	}
	if r := e.call("GET", "/notifications", ada, nil); strings.Contains(r.raw, old.ID) {
		t.Error("a notification still links the reporter to the old report")
	}
	if i := e.incident(lee, named.ID); i.ReportedBy == nil {
		t.Error("a report sent under a name keeps it")
	}
	if i := e.incident(lee, recent.ID); i.DetailsRemoved || *i.Lat != exactLat || len(i.Evidence) != 1 {
		t.Errorf("a recent report was changed: %+v", i)
	}
	e.want(e.call("PUT", "/incidents/"+old.ID+"/vote", lee, map[string]string{"vote": "confirm"}), 409, "TOO_OLD")
}

func TestOwnOldReportCannotBeVerified(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	lee := e.user("lee", "admin")
	// The corners of the map once broke clean-up for every report.
	own := e.report(lee, map[string]any{"lat": 90, "lng": 180})
	other := e.report(lee, map[string]any{"lat": -90, "lng": -180})
	if _, err := e.pool.Exec(ctx, `UPDATE incidents SET created_at=now()-interval '91 days'`); err != nil {
		t.Fatal(err)
	}
	if n, err := retention.Clean(ctx, store.New(e.pool), e.cfg.UploadDir); n != 2 || err != nil {
		t.Fatalf("cleaned %d, %v", n, err)
	}
	for _, id := range []string{own.ID, other.ID} {
		if i := e.incident(lee, id); i.Mine || !validPoint(*i.Lat, *i.Lng) {
			t.Errorf("%+v", i)
		}
	}
	e.want(e.call("POST", "/incidents/"+own.ID+"/review", lee, map[string]string{"status": "verified"}), 409, "TOO_OLD")
	e.want(e.call("PUT", "/incidents/"+own.ID+"/vote", lee, map[string]string{"vote": "confirm"}), 409, "TOO_OLD")
	e.want(e.call("POST", "/incidents/"+own.ID+"/review", lee, map[string]string{"status": "rejected", "note": "Too old to check."}), 200, "")
}
