package api

import (
	"net/http"
	"slices"
	"strconv"
)

func (a *API) nearby(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	lat, e1 := strconv.ParseFloat(q.Get("lat"), 64)
	lng, e2 := strconv.ParseFloat(q.Get("lng"), 64)
	if e1 != nil || e2 != nil || !validPoint(lat, lng) || !slices.Contains(categories, q.Get("category")) {
		invalid(w, map[string]string{"location": "A category and a valid lat and lng are required."})
		return
	}
	list, err := a.store.Nearby(r.Context(), viewer(r), q.Get("category"), lat, lng)
	respond(w, r, list, err)
}

func (a *API) mapPoints(w http.ResponseWriter, r *http.Request) {
	p, err := a.store.MapPoints(r.Context(), intParam(r, "days", 30, 1, 365))
	respond(w, r, p, err)
}
