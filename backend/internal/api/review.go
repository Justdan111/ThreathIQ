package api

import (
	"net/http"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/Justdan111/ThreathIQ/backend/internal/live"
)

func (a *API) review(w http.ResponseWriter, r *http.Request) {
	var in struct{ Status, Note string }
	if !readJSON(w, r, &in) {
		return
	}
	f := map[string]string{}
	in.Note = text(f, "note", in.Note, 0, 500, "Use 500 characters or fewer.")
	if !slices.Contains(statuses, in.Status) {
		f["status"] = "Must be one of: " + strings.Join(statuses, ", ") + "."
	}
	if in.Status == "rejected" && in.Note == "" {
		f["note"] = "Tell the reporter why."
	}
	if len(f) > 0 {
		invalid(w, f)
		return
	}
	id := chi.URLParam(r, "id")
	told, err := a.store.Review(r.Context(), viewer(r), id, in.Status, in.Note)
	if err != nil {
		failErr(w, r, err)
		return
	}
	a.hub.Broadcast(live.Event{Kind: "incident", ID: id})
	a.hub.SendTo(told, live.Event{Kind: "notification"})
	a.getIncident(w, r)
}

// reporter is a POST because looking has an effect: it is written to the log.
func (a *API) reporter(w http.ResponseWriter, r *http.Request) {
	p, err := a.store.Reporter(r.Context(), viewer(r), chi.URLParam(r, "id"))
	respond(w, r, p, err)
}

func (a *API) auditLog(w http.ResponseWriter, r *http.Request) {
	list, err := a.store.AuditLog(r.Context())
	respond(w, r, list, err)
}
