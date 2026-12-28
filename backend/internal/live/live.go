// Package live fans events out to connected browsers. Events carry only a kind
// and an id; clients refetch through the API, so access rules apply in one place.
//
// The hub is in-process. Running several API instances needs a shared channel
// such as Postgres LISTEN/NOTIFY behind the same methods.
package live

import "sync"

type Event struct {
	Kind string `json:"kind"`
	ID   string `json:"id,omitempty"`
}

type Hub struct {
	mu   sync.Mutex
	subs map[chan Event]string
}

func NewHub() *Hub { return &Hub{subs: map[chan Event]string{}} }

func (h *Hub) Subscribe(userID string) (<-chan Event, func()) {
	ch := make(chan Event, 16)
	h.mu.Lock()
	h.subs[ch] = userID
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		delete(h.subs, ch)
		h.mu.Unlock()
	}
}

func (h *Hub) Broadcast(e Event) { h.send(e, func(string) bool { return true }) }

func (h *Hub) SendTo(userIDs []string, e Event) {
	want := make(map[string]bool, len(userIDs))
	for _, id := range userIDs {
		want[id] = true
	}
	h.send(e, func(id string) bool { return want[id] })
}

func (h *Hub) send(e Event, match func(string) bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch, id := range h.subs {
		if match(id) {
			select {
			case ch <- e:
			default: // a stalled client misses events rather than blocking everyone
			}
		}
	}
}
