package feeds

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

func TestParseCAP(t *testing.T) {
	raw, err := os.ReadFile("testdata/nimet.xml") // a real NiMet warning
	if err != nil {
		t.Fatal(err)
	}
	it, err := parseCAP(raw, "https://example.com/a.xml")
	if err != nil {
		t.Fatal(err)
	}
	if it.Severity != "medium" || it.Status != "published" || it.Instruction == "" || !it.ExpiresAt.Equal(time.Date(2026, 12, 27, 8, 0, 0, 0, time.UTC)) {
		t.Errorf("%+v", it.Update)
	}
	if len(it.polygons) != 1 || !inside(it.polygons[0], point{6.6, 3.35}) || inside(it.polygons[0], point{13, 5.2}) {
		t.Error("Lagos is in this warning's area and Sokoto is not")
	}
	exercise, err := parseCAP([]byte(strings.Replace(string(raw), ">Actual<", ">Exercise<", 1)), "")
	if err != nil || exercise.Status != "dismissed" {
		t.Errorf("an exercise must not be shown: %v %v", exercise.Status, err)
	}
	cancel, err := parseCAP([]byte(strings.Replace(string(raw), "<cap:msgType>Alert</cap:msgType>",
		"<cap:msgType>Cancel</cap:msgType><cap:references>a@b,old-id,2026-12-25T00:00:00+01:00</cap:references>", 1)), "")
	if err != nil || cancel.Status != "dismissed" || len(cancel.replaces) != 1 || cancel.replaces[0] != "old-id" {
		t.Errorf("a cancellation should end the earlier warning: %+v %v", cancel, err)
	}
}

const sample = `<rss version="2.0" xmlns:gdacs="http://www.gdacs.org"><channel>
<item><title>Green flood in Nigeria</title><link>http://www.gdacs.org/a</link><guid>1</guid><pubDate>Sun, 27 Dec 2026 21:48:05 GMT</pubDate><gdacs:alertlevel>Green</gdacs:alertlevel><gdacs:country>Nigeria</gdacs:country><gdacs:iscurrent>true</gdacs:iscurrent></item>
<item><title>Red flood &lt;b&gt;now&lt;/b&gt;</title><link>http://www.gdacs.org/b</link><guid>2</guid><pubDate>Sun, 27 Dec 2026 21:48:05 GMT</pubDate><gdacs:alertlevel>Red</gdacs:alertlevel><gdacs:country>Chad, Nigeria</gdacs:country><gdacs:iscurrent>true</gdacs:iscurrent></item>
<item><title>Red quake</title><link>http://www.gdacs.org/c</link><guid>3</guid><pubDate>Sun, 27 Dec 2026 21:48:05 GMT</pubDate><gdacs:alertlevel>Red</gdacs:alertlevel><gdacs:country>Japan</gdacs:country><gdacs:iscurrent>true</gdacs:iscurrent></item>
<item><title>Elsewhere</title><link>https://casino.example/x</link><guid>4</guid><pubDate>Sun, 27 Dec 2026 21:48:05 GMT</pubDate></item>
</channel></rss>`

func TestOnlySeriousEventsInNigeria(t *testing.T) {
	got, err := readGDACS(context.Background(), Sources[1], []byte(sample), nil)
	if err != nil || len(got) != 1 || got[0].Title != "Red flood now" || got[0].Severity != "critical" || got[0].URL != "https://www.gdacs.org/b" {
		t.Errorf("%+v %v", got, err)
	}
}

func TestNewsWaitsForReviewAndStaysOnItsSite(t *testing.T) {
	got, err := readNews(context.Background(), Sources[1], []byte(sample), nil)
	if err != nil || len(got) != 3 {
		t.Fatalf("a link to another site should be dropped: %d %v", len(got), err)
	}
	for _, i := range got {
		if i.Status != "review" {
			t.Error("news must wait for an admin")
		}
	}
	if _, err := readNews(context.Background(), Sources[1], []byte("<html>blocked</html>"), nil); err == nil {
		t.Error("a page that isn't a feed should count as a failure")
	}
}
