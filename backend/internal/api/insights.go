package api

import "net/http"

func (a *API) stats(w http.ResponseWriter, r *http.Request) {
	s, err := a.store.Stats(r.Context(), viewer(r))
	respond(w, r, s, err)
}

func (a *API) analytics(w http.ResponseWriter, r *http.Request) {
	s, err := a.store.Analytics(r.Context(), intParam(r, "days", 30, 7, 90))
	respond(w, r, s, err)
}
