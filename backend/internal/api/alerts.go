package api

import (
	"net/http"
	"slices"

	"github.com/go-chi/chi/v5"

	"github.com/Justdan111/ThreathIQ/backend/internal/store"
)

func (a *API) notifications(w http.ResponseWriter, r *http.Request) {
	list, unread, err := a.store.Notifications(r.Context(), viewer(r).ID)
	respond(w, r, map[string]any{"notifications": list, "unread": unread}, err)
}

func (a *API) markRead(w http.ResponseWriter, r *http.Request) {
	var in struct{ ID string }
	if !readJSON(w, r, &in) {
		return
	}
	respond(w, r, nil, a.store.MarkRead(r.Context(), viewer(r).ID, in.ID))
}

func (a *API) listAreas(w http.ResponseWriter, r *http.Request) {
	list, err := a.store.AlertAreas(r.Context(), viewer(r).ID)
	respond(w, r, list, err)
}

func (a *API) addArea(w http.ResponseWriter, r *http.Request) {
	var in store.AlertArea
	if !readJSON(w, r, &in) {
		return
	}
	f := map[string]string{}
	in.Label = text(f, "label", in.Label, 1, 60, "Name this area (up to 60 characters).")
	if !validPoint(in.Lat, in.Lng) {
		f["location"] = "The map position isn't valid."
	}
	if in.RadiusKm < 1 || in.RadiusKm > 100 {
		f["radiusKm"] = "Choose a radius from 1 to 100 km."
	}
	if !slices.Contains(severities, in.MinSeverity) {
		f["minSeverity"] = "Choose a severity."
	}
	if len(f) > 0 {
		invalid(w, f)
		return
	}
	area, err := a.store.AddAlertArea(r.Context(), viewer(r).ID, in)
	if err != nil {
		failErr(w, r, err)
		return
	}
	ok(w, http.StatusCreated, area, "Area saved.")
}

func (a *API) deleteArea(w http.ResponseWriter, r *http.Request) {
	respond(w, r, nil, a.store.DeleteAlertArea(r.Context(), viewer(r).ID, chi.URLParam(r, "id")))
}
