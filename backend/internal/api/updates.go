package api

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/Justdan111/ThreathIQ/backend/internal/feeds"
	"github.com/Justdan111/ThreathIQ/backend/internal/live"
	"github.com/Justdan111/ThreathIQ/backend/internal/store"
)

type agency struct {
	Key       string     `json:"key"`
	Name      string     `json:"name"`
	Automatic bool       `json:"automatic"`
	CheckedAt *time.Time `json:"checkedAt"` // last successful read; null for others
}

// These bodies have no feed the app can read, so admins post for them.
var manual = []agency{
	{Key: "police", Name: "Nigeria Police Force"},
	{Key: "frsc", Name: "Federal Road Safety Corps (FRSC)"},
	{Key: "ncdc", Name: "Nigeria Centre for Disease Control (NCDC)"},
	{Key: "ndlea", Name: "National Drug Law Enforcement Agency (NDLEA)"},
	{Key: "defence", Name: "Defence Headquarters"},
	{Key: "dss", Name: "Department of State Services (DSS)"},
	{Key: "state", Name: "State government"},
}

func (a *API) updates(w http.ResponseWriter, r *http.Request) { a.listUpdates(w, r, "published") }

func (a *API) updatesToReview(w http.ResponseWriter, r *http.Request) { a.listUpdates(w, r, "review") }

func (a *API) listUpdates(w http.ResponseWriter, r *http.Request, status string) {
	list, err := a.store.Updates(r.Context(), status)
	if err != nil {
		failErr(w, r, err)
		return
	}
	checks, err := a.store.FeedChecks(r.Context())
	sources := slices.Clone(manual)
	for _, s := range feeds.Sources {
		g := agency{Key: s.Key, Name: s.Name, Automatic: true}
		if at, found := checks[s.Key]; found {
			g.CheckedAt = &at
		}
		sources = append(sources, g)
	}
	respond(w, r, map[string]any{"updates": list, "sources": sources}, err)
}

// governmentPage accepts only https pages on Nigerian government domains, so
// nobody can present a blog post as an official alert.
func governmentPage(link string) bool {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return strings.HasSuffix(host, ".gov.ng") || strings.HasSuffix(host, ".mil.ng")
}

func (a *API) postUpdate(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Source, Title, Summary, Instruction, Area, Severity, URL string
		Hours                                                    int
		Everyone                                                 bool
	}
	if !readJSON(w, r, &in) {
		return
	}
	f := map[string]string{}
	in.Title = text(f, "title", in.Title, 5, 200, "Write a title (5 to 200 characters).")
	in.Summary = text(f, "summary", in.Summary, 20, 1000, "Summarise what they said (20 to 1,000 characters).")
	in.Instruction = text(f, "instruction", in.Instruction, 0, 1000, "Use 1,000 characters or fewer.")
	in.Area = text(f, "area", in.Area, 0, 300, "Use 300 characters or fewer.")
	in.URL = text(f, "url", in.URL, 1, 500, "Add the link to the official page.")
	known := slices.ContainsFunc(manual, func(g agency) bool { return g.Key == in.Source }) ||
		slices.ContainsFunc(feeds.Sources, func(s feeds.Source) bool { return s.Key == in.Source })
	if !known {
		f["source"] = "Choose who issued it."
	}
	if !slices.Contains(severities, in.Severity) {
		f["severity"] = "Choose how serious it is."
	}
	if f["url"] == "" && !governmentPage(in.URL) {
		f["url"] = "Use an https page ending in .gov.ng or .mil.ng."
	}
	if in.Hours < 1 || in.Hours > 24*30 {
		f["hours"] = "Choose how long it applies, up to 30 days."
	}
	if in.Everyone && in.Severity != "high" && in.Severity != "critical" {
		f["everyone"] = "Only high or critical alerts can go to everyone."
	}
	if len(f) > 0 {
		invalid(w, f)
		return
	}
	ends := time.Now().Add(time.Duration(in.Hours) * time.Hour)
	told, err := a.store.PostUpdate(r.Context(), viewer(r), store.Update{Source: in.Source, ExternalID: in.URL, Title: in.Title, Summary: in.Summary,
		Instruction: in.Instruction, Area: in.Area, Severity: in.Severity, URL: in.URL, ExpiresAt: &ends}, in.Everyone)
	if err != nil {
		failErr(w, r, err)
		return
	}
	a.hub.Broadcast(live.Event{Kind: "official"})
	a.hub.SendTo(told, live.Event{Kind: "notification"})
	ok(w, http.StatusCreated, nil, "Alert published.")
}

func (a *API) decideUpdate(w http.ResponseWriter, r *http.Request) {
	var in struct{ Status string }
	if !readJSON(w, r, &in) {
		return
	}
	if in.Status != "published" && in.Status != "dismissed" {
		invalid(w, map[string]string{"status": "Must be published or dismissed."})
		return
	}
	err := a.store.SetUpdateStatus(r.Context(), viewer(r), chi.URLParam(r, "id"), in.Status)
	if err == nil {
		a.hub.Broadcast(live.Event{Kind: "official"})
	}
	respond(w, r, nil, err)
}
