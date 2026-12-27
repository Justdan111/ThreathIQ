package api

import "net/http"

func (a *API) stats(w http.ResponseWriter, r *http.Request) {
	s, err := a.store.Stats(r.Context(), viewer(r))
	respond(w, r, s, err)
}
