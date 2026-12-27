package api

import (
	_ "image/png" // PNG uploads are decoded, then stored as JPEG
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/Justdan111/ThreathIQ/backend/internal/store"
)

var (
	categories = []string{"accident", "suspicious", "assault", "theft", "hazard", "closure", "natural", "other"}
	severities = []string{"low", "medium", "high", "critical"}
	statuses   = []string{"pending", "verified", "rejected", "resolved"}
)

func intParam(r *http.Request, name string, fallback, lo, hi int) int {
	n, err := strconv.Atoi(r.URL.Query().Get(name))
	if err != nil {
		return fallback
	}
	return max(lo, min(hi, n))
}

func (a *API) listIncidents(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.Filter{Page: intParam(r, "page", 1, 1, 100_000), Limit: intParam(r, "limit", 20, 1, 100),
		Search: strings.TrimSpace(q.Get("search")), Sort: q.Get("sort"), Mine: q.Get("mine") == "true"}
	bad := map[string]string{}
	pick := func(name string, allowed []string) string {
		v := q.Get(name)
		if v == "" || v == "all" {
			return ""
		}
		if !slices.Contains(allowed, v) {
			bad[name] = "Must be one of: " + strings.Join(allowed, ", ") + "."
		}
		return v
	}
	f.Severity, f.Category, f.Status = pick("severity", severities), pick("category", categories), pick("status", statuses)
	if len(bad) > 0 {
		invalid(w, bad)
		return
	}
	list, total, err := a.store.ListIncidents(r.Context(), viewer(r), f)
	if err != nil {
		failErr(w, r, err)
		return
	}
	ok(w, http.StatusOK, map[string]any{"incidents": list, "pagination": map[string]int{
		"page": f.Page, "limit": f.Limit, "total": total, "totalPages": (total + f.Limit - 1) / f.Limit}}, "")
}

func (a *API) getIncident(w http.ResponseWriter, r *http.Request) {
	i, err := a.store.Incident(r.Context(), viewer(r), chi.URLParam(r, "id"))
	respond(w, r, i, err)
}

// respond writes data, or the error when there is one.
func respond(w http.ResponseWriter, r *http.Request, data any, err error) {
	if err != nil {
		failErr(w, r, err)
		return
	}
	ok(w, http.StatusOK, data, "")
}

func validPoint(lat, lng float64) bool {
	return math.Abs(lat) <= 90 && math.Abs(lng) <= 180 // false for NaN
}

type incidentInput struct {
	Category, Title, Description, Location, Severity string
	Lat, Lng                                         *float64
	Anonymous                                        bool
}

func (a *API) createIncident(w http.ResponseWriter, r *http.Request) {
	var in incidentInput
	if !readJSON(w, r, &in) {
		return
	}
	f := map[string]string{}
	in.Title = text(f, "title", in.Title, 5, 120, "Write a short title (5 to 120 characters).")
	in.Description = text(f, "description", in.Description, 20, 5000, "Describe what happened in at least 20 characters.")
	in.Location = text(f, "location", in.Location, 3, 200, "Say where it happened.")
	if !slices.Contains(categories, in.Category) {
		f["category"] = "Choose what kind of incident this is."
	}
	if !slices.Contains(severities, in.Severity) {
		f["severity"] = "Choose how serious it is."
	}
	if (in.Lat == nil) != (in.Lng == nil) || (in.Lat != nil && !validPoint(*in.Lat, *in.Lng)) {
		f["location"] = "The map position isn't valid."
	}
	if len(f) > 0 {
		invalid(w, f)
		return
	}
	u := viewer(r)
	if a.reportLimit.OnLimit(w, r, u.ID) {
		tooMany(w, r)
		return
	}
	id, err := a.store.CreateIncident(r.Context(), u, store.NewIncident{Category: in.Category, Title: in.Title,
		Description: in.Description, Location: in.Location, Severity: in.Severity, Lat: in.Lat, Lng: in.Lng,
		Anonymous: in.Anonymous})
	if err != nil {
		failErr(w, r, err)
		return
	}
	i, err := a.store.Incident(r.Context(), u, id)
	if err != nil {
		failErr(w, r, err)
		return
	}
	ok(w, http.StatusCreated, i, "Incident reported.")
}
