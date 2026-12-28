package api

import (
	"encoding/json"
	"errors"
	"fmt"
	_ "image/png" // PNG uploads are decoded, then stored as JPEG
	"math"
	"mime/multipart"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/Justdan111/ThreathIQ/backend/internal/live"
	"github.com/Justdan111/ThreathIQ/backend/internal/store"
)

var (
	categories = []string{"accident", "suspicious", "assault", "theft", "hazard", "closure", "natural", "other"}
	severities = []string{"low", "medium", "high", "critical"}
	statuses   = []string{"pending", "verified", "rejected", "resolved"}
)

const (
	maxUpload = 50 << 20
	maxPhotos = 6
	maxPixels = 40_000_000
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

// readIncident accepts JSON, or multipart form data when there are photos.
func readIncident(w http.ResponseWriter, r *http.Request) (in incidentInput, files []*multipart.FileHeader, done bool) {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		return in, nil, readJSON(w, r, &in)
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		if tooBig := (*http.MaxBytesError)(nil); errors.As(err, &tooBig) {
			fail(w, http.StatusRequestEntityTooLarge, "TOO_LARGE", "Photos can total 50 MB at most.")
		} else {
			fail(w, http.StatusBadRequest, "BAD_REQUEST", "The form data couldn't be read.")
		}
		return in, nil, false
	}
	// The non-file fields travel as one JSON part, so both forms share a decoder.
	if err := json.Unmarshal([]byte(r.FormValue("report")), &in); err != nil {
		fail(w, http.StatusBadRequest, "BAD_REQUEST", `The "report" field must be JSON.`)
		return in, nil, false
	}
	return in, r.MultipartForm.File["evidence"], true
}

func (a *API) createIncident(w http.ResponseWriter, r *http.Request) {
	in, files, done := readIncident(w, r)
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if !done {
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
	if len(files) > maxPhotos {
		f["evidence"] = fmt.Sprintf("Add up to %d photos.", maxPhotos)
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

	var photos []store.Photo
	saved := false
	defer func() {
		if !saved {
			for _, p := range photos {
				os.Remove(a.photoPath(p.ID))
			}
		}
	}()
	for _, fh := range files {
		p, err := a.savePhoto(fh)
		if errors.Is(err, errPhoto) {
			invalid(w, map[string]string{"evidence": fh.Filename + " isn't a JPEG or PNG we can read, or is too large."})
			return
		}
		if err != nil {
			failErr(w, r, err)
			return
		}
		photos = append(photos, p)
	}
	id, told, err := a.store.CreateIncident(r.Context(), u, store.NewIncident{Category: in.Category, Title: in.Title,
		Description: in.Description, Location: in.Location, Severity: in.Severity, Lat: in.Lat, Lng: in.Lng,
		Anonymous: in.Anonymous, Photos: photos})
	if err != nil {
		failErr(w, r, err)
		return
	}
	saved = true
	a.hub.Broadcast(live.Event{Kind: "incident", ID: id})
	a.hub.SendTo(told, live.Event{Kind: "notification"})
	i, err := a.store.Incident(r.Context(), u, id)
	if err != nil {
		failErr(w, r, err)
		return
	}
	ok(w, http.StatusCreated, i, "Incident reported.")
}
