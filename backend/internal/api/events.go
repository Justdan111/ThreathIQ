package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// events streams change notices. The connection closes after 15 minutes so that
// a signed-out browser has to authenticate again; EventSource reconnects itself.
func (a *API) events(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)
	if err := rc.SetWriteDeadline(time.Time{}); err != nil {
		failErr(w, r, err)
		return
	}
	_ = rc.SetReadDeadline(time.Time{})
	ch, stop := a.hub.Subscribe(viewer(r).ID)
	defer stop()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store, no-transform")
	w.Header().Set("X-Accel-Buffering", "no")
	fmt.Fprint(w, "retry: 3000\n\n")
	_ = rc.Flush()

	beat := time.NewTicker(25 * time.Second)
	defer beat.Stop()
	end := time.After(15 * time.Minute)
	for {
		select {
		case <-r.Context().Done():
			return
		case <-end:
			return
		case <-beat.C:
			fmt.Fprint(w, ": keep-alive\n\n")
		case e := <-ch:
			b, _ := json.Marshal(e)
			fmt.Fprintf(w, "data: %s\n\n", b)
		}
		if rc.Flush() != nil {
			return
		}
	}
}
