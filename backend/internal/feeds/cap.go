package feeds

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/Justdan111/ThreathIQ/backend/internal/store"
)

// capAlert is the part of the Common Alerting Protocol 1.2 the app uses.
type capAlert struct {
	XMLName    xml.Name  `xml:"urn:oasis:names:tc:emergency:cap:1.2 alert"`
	Identifier string    `xml:"identifier"`
	Sent       string    `xml:"sent"`
	Status     string    `xml:"status"`
	MsgType    string    `xml:"msgType"`
	Scope      string    `xml:"scope"`
	References string    `xml:"references"`
	Info       []capInfo `xml:"info"`
}

type capInfo struct {
	Language    string `xml:"language"`
	Event       string `xml:"event"`
	Severity    string `xml:"severity"`
	Expires     string `xml:"expires"`
	Headline    string `xml:"headline"`
	Description string `xml:"description"`
	Instruction string `xml:"instruction"`
	Area        []struct {
		Desc    string   `xml:"areaDesc"`
		Polygon []string `xml:"polygon"`
	} `xml:"area"`
}

// readCAP follows each new entry to the full warning.
func readCAP(ctx context.Context, s Source, body []byte, known map[string]bool) ([]item, error) {
	entries, err := parseRSS(body)
	errs := []error{err}
	var out []item
	for _, e := range entries {
		link := sameSite(e.Link, s)
		if known[e.GUID] || link == "" {
			continue
		}
		raw, err := get(ctx, link)
		if err == nil {
			var it item
			if it, err = parseCAP(raw, link); err == nil {
				it.ExternalID = e.GUID // what known is checked against
				out = append(out, it)
			}
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", link, err))
		}
	}
	return out, errors.Join(errs...)
}

func parseCAP(raw []byte, link string) (item, error) {
	var a capAlert
	if err := xml.Unmarshal(raw, &a); err != nil {
		return item{}, err
	}
	if len(a.Info) == 0 {
		return item{}, errors.New("warning has no details")
	}
	info := a.Info[0]
	for _, i := range a.Info {
		if strings.HasPrefix(strings.ToLower(i.Language), "en") {
			info = i
			break
		}
	}
	sent, err := parseDate(a.Sent)
	if err != nil {
		return item{}, err
	}
	severity := map[string]string{"Extreme": "critical", "Severe": "high", "Moderate": "medium"}[info.Severity]
	if severity == "" {
		severity = "low"
	}
	title := info.Headline
	if strings.TrimSpace(title) == "" {
		title = info.Event
	}
	it := item{Update: store.Update{ExternalID: a.Identifier, Title: plain(title, 200), Summary: plain(info.Description, 1000),
		Instruction: plain(info.Instruction, 1000), Severity: severity, URL: link, Status: "published", PublishedAt: sent}}
	// Tests, exercises and cancellations are remembered but never shown.
	if a.Status != "Actual" || a.Scope != "Public" || a.MsgType == "Cancel" {
		it.Status = "dismissed"
	}
	if a.Status == "Actual" && (a.MsgType == "Cancel" || a.MsgType == "Update") {
		for _, ref := range strings.Fields(a.References) { // sender,identifier,sent
			if parts := strings.Split(ref, ","); len(parts) == 3 {
				it.replaces = append(it.replaces, parts[1])
			}
		}
	}
	expires := sent.AddDate(0, 0, 1) // the standard leaves this to the reader when missing
	if t, err := parseDate(info.Expires); err == nil {
		expires = t
	}
	it.ExpiresAt = &expires
	var names []string
	for _, ar := range info.Area {
		names = append(names, plain(ar.Desc, 300))
		for _, p := range ar.Polygon {
			if poly := parsePolygon(p); len(poly) >= 3 {
				it.polygons = append(it.polygons, poly)
			}
		}
	}
	it.Area = strings.Join(names, "; ")
	return it, nil
}

type point struct{ lat, lng float64 }

func parsePolygon(s string) []point {
	var out []point
	for _, pair := range strings.Fields(s) {
		lat, lng, _ := strings.Cut(pair, ",")
		y, e1 := strconv.ParseFloat(lat, 64)
		x, e2 := strconv.ParseFloat(lng, 64)
		if e1 != nil || e2 != nil {
			return nil
		}
		out = append(out, point{y, x})
	}
	return out
}

// inside counts how many edges a line running east from p crosses.
func inside(poly []point, p point) bool {
	in := false
	for i, j := 0, len(poly)-1; i < len(poly); j, i = i, i+1 {
		a, b := poly[i], poly[j]
		if (a.lat > p.lat) != (b.lat > p.lat) && p.lng < (b.lng-a.lng)*(p.lat-a.lat)/(b.lat-a.lat)+a.lng {
			in = !in
		}
	}
	return in
}
