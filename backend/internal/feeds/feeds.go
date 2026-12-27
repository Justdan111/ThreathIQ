// Package feeds reads warnings and news from official bodies.
//
// Only structured warning data is published straight away. Agency news waits for
// an admin, because those are ordinary websites: when this was written, one
// Nigerian agency's feed had been hacked and was full of casino adverts.
package feeds

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/Justdan111/ThreathIQ/backend/internal/live"
	"github.com/Justdan111/ThreathIQ/backend/internal/store"
)

type Source struct {
	Key, Name, URL string
	read           func(ctx context.Context, s Source, body []byte, known map[string]bool) ([]item, error)
}

var Sources = []Source{
	{"nimet", "Nigerian Meteorological Agency (NiMet)", "https://cap-sources.s3.amazonaws.com/ng-nimet-en/rss.xml", readCAP},
	{"gdacs", "Global Disaster Alert and Coordination System (UN and EU)", "https://www.gdacs.org/xml/rss.xml", readGDACS},
	{"nema", "National Emergency Management Agency (NEMA)", "https://nema.gov.ng/feed/", readNews},
	{"nscdc", "Nigeria Security and Civil Defence Corps (NSCDC)", "https://nscdc.gov.ng/feed/", readNews},
	{"naptip", "National Agency for the Prohibition of Trafficking in Persons (NAPTIP)", "https://naptip.gov.ng/feed/", readNews},
}

const (
	every    = 10 * time.Minute
	maxAge   = 60 * 24 * time.Hour
	maxBytes = 4 << 20
)

type item struct {
	store.Update
	polygons [][]point
	replaces []string // earlier warnings this one cancels or updates
}

// Run checks every source now and then every ten minutes until ctx ends.
func Run(ctx context.Context, st *store.Store, hub *live.Hub) {
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		for _, s := range Sources {
			err := check(ctx, s, st, hub)
			if ctx.Err() != nil {
				return
			}
			if err != nil {
				slog.Warn("official feed", "source", s.Key, "err", err)
			}
			if err := st.RecordFeedCheck(ctx, s.Key, err == nil); err != nil {
				slog.Error("record feed check", "source", s.Key, "err", err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func check(ctx context.Context, s Source, st *store.Store, hub *live.Hub) error {
	body, err := get(ctx, s.URL)
	if err != nil {
		return err
	}
	known, err := st.KnownUpdates(ctx, s.Key)
	if err != nil {
		return err
	}
	// One unreadable notice must not hide the others, so keep going.
	items, readErr := s.read(ctx, s, body, known)
	for _, it := range items {
		if time.Since(it.PublishedAt) > maxAge {
			continue
		}
		it.Source = s.Key
		if err := save(ctx, it, st, hub); err != nil {
			return errors.Join(readErr, err)
		}
	}
	return readErr
}

func save(ctx context.Context, it item, st *store.Store, hub *live.Hub) error {
	id, err := st.SaveFeedUpdate(ctx, it.Update)
	if err != nil || id == "" {
		return err
	}
	if len(it.replaces) > 0 {
		if err := st.EndUpdates(ctx, it.Source, it.replaces); err != nil {
			return err
		}
	}
	it.ID = id
	hub.Broadcast(live.Event{Kind: "official"})
	if it.Status != "published" || it.ExpiresAt == nil || it.ExpiresAt.Before(time.Now()) || len(it.polygons) == 0 {
		return nil
	}
	told, err := st.NotifyFollowers(ctx, it.Update, func(lat, lng float64) bool {
		for _, p := range it.polygons {
			if inside(p, point{lat, lng}) {
				return true
			}
		}
		return false
	})
	hub.SendTo(told, live.Event{Kind: "notification"})
	return err
}

var client = &http.Client{
	Timeout: 20 * time.Second,
	CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 3 || r.URL.Scheme != "https" || r.URL.Host != via[0].URL.Host {
			return errors.New("redirected away from the official address")
		}
		return nil
	},
}

func get(ctx context.Context, address string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; feed-reader/1.0)")
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s answered %s", req.URL.Host, res.Status)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBytes+1))
	if err == nil && len(body) > maxBytes {
		err = errors.New("feed is too large")
	}
	return body, err
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
	GUID        string `xml:"guid"`
	AlertLevel  string `xml:"http://www.gdacs.org alertlevel"`
	Country     string `xml:"http://www.gdacs.org country"`
	Current     string `xml:"http://www.gdacs.org iscurrent"`
	ToDate      string `xml:"http://www.gdacs.org todate"`
}

func parseRSS(body []byte) ([]rssItem, error) {
	var doc struct {
		XMLName xml.Name  `xml:"rss"`
		Items   []rssItem `xml:"channel>item"`
	}
	err := xml.Unmarshal(body, &doc)
	return doc.Items, err
}

func parseDate(s string) (time.Time, error) {
	for _, layout := range []string{time.RFC1123Z, time.RFC1123, time.RFC3339} {
		if t, err := time.Parse(layout, strings.TrimSpace(s)); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unreadable date %q", s)
}

// sameSite returns the link over https, or "" if it leaves the source's site.
func sameSite(link string, s Source) string {
	u, err := url.Parse(strings.TrimSpace(link))
	home, homeErr := url.Parse(s.URL)
	if err != nil || homeErr != nil || (u.Scheme != "http" && u.Scheme != "https") ||
		strings.TrimPrefix(u.Hostname(), "www.") != strings.TrimPrefix(home.Hostname(), "www.") {
		return ""
	}
	u.Scheme = "https"
	return u.String()
}

var tagRE = regexp.MustCompile(`<[^>]*>`)

// plain turns a snippet of HTML into short text.
func plain(s string, limit int) string {
	s = strings.Join(strings.Fields(html.UnescapeString(tagRE.ReplaceAllString(s, " "))), " ")
	if r := []rune(s); len(r) > limit {
		return strings.TrimSpace(string(r[:limit])) + "…"
	}
	return s
}

func readNews(_ context.Context, s Source, body []byte, _ map[string]bool) ([]item, error) {
	posts, err := parseRSS(body)
	var out []item
	for _, p := range posts {
		at, dateErr := parseDate(p.PubDate)
		link := sameSite(p.Link, s)
		if dateErr != nil || link == "" {
			continue
		}
		out = append(out, item{Update: store.Update{ExternalID: link, Title: plain(p.Title, 200), Summary: plain(p.Description, 600),
			Severity: "low", URL: link, Status: "review", PublishedAt: at}})
	}
	return out, err
}

// readGDACS keeps serious events (orange or red) that affect Nigeria.
func readGDACS(_ context.Context, s Source, body []byte, _ map[string]bool) ([]item, error) {
	events, err := parseRSS(body)
	var out []item
	for _, e := range events {
		severity := map[string]string{"Orange": "high", "Red": "critical"}[e.AlertLevel]
		at, dateErr := parseDate(e.PubDate)
		link := sameSite(e.Link, s)
		if severity == "" || e.Current != "true" || !strings.Contains(e.Country, "Nigeria") || dateErr != nil || link == "" {
			continue
		}
		up := store.Update{ExternalID: e.GUID, Title: plain(e.Title, 200), Summary: plain(e.Description, 600), Area: plain(e.Country, 300),
			Severity: severity, URL: link, Status: "published", PublishedAt: at}
		if to, err := parseDate(e.ToDate); err == nil {
			to = to.Add(48 * time.Hour) // the end date moves on while an event lasts
			up.ExpiresAt = &to
		}
		out = append(out, item{Update: up})
	}
	return out, err
}
