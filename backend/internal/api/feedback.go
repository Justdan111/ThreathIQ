package api

import (
	"net/http"
	"slices"

	"github.com/go-chi/chi/v5"

	"github.com/Justdan111/ThreathIQ/backend/internal/live"
)

func (a *API) vote(w http.ResponseWriter, r *http.Request) {
	var in struct{ Vote string }
	if !readJSON(w, r, &in) {
		return
	}
	if !slices.Contains([]string{"", "confirm", "flag"}, in.Vote) {
		invalid(w, map[string]string{"vote": "Must be confirm, flag, or empty to withdraw."})
		return
	}
	id := chi.URLParam(r, "id")
	if err := a.store.Vote(r.Context(), viewer(r), id, in.Vote); err != nil {
		failErr(w, r, err)
		return
	}
	a.hub.Broadcast(live.Event{Kind: "incident", ID: id})
	a.getIncident(w, r)
}

func (a *API) listComments(w http.ResponseWriter, r *http.Request) {
	list, err := a.store.Comments(r.Context(), viewer(r), chi.URLParam(r, "id"))
	respond(w, r, list, err)
}

func (a *API) addComment(w http.ResponseWriter, r *http.Request) {
	var in struct{ Body string }
	if !readJSON(w, r, &in) {
		return
	}
	f := map[string]string{}
	in.Body = text(f, "body", in.Body, 1, 1000, "Write 1 to 1,000 characters.")
	if len(f) > 0 {
		invalid(w, f)
		return
	}
	id := chi.URLParam(r, "id")
	told, err := a.store.AddComment(r.Context(), viewer(r), id, in.Body)
	if err != nil {
		failErr(w, r, err)
		return
	}
	a.hub.Broadcast(live.Event{Kind: "comment", ID: id})
	a.hub.SendTo(told, live.Event{Kind: "notification"})
	ok(w, http.StatusCreated, nil, "Comment added.")
}

func (a *API) deleteComment(w http.ResponseWriter, r *http.Request) {
	incident, err := a.store.DeleteComment(r.Context(), viewer(r), chi.URLParam(r, "id"))
	if err != nil {
		failErr(w, r, err)
		return
	}
	a.hub.Broadcast(live.Event{Kind: "comment", ID: incident})
	ok(w, http.StatusOK, nil, "Comment deleted.")
}

func (a *API) contributors(w http.ResponseWriter, r *http.Request) {
	c, err := a.store.Contributors(r.Context())
	respond(w, r, c, err)
}
