package server

import (
	"net/http"
	"time"

	"github.com/abjelosevic88/pocket-homelab-wallet/internal/store"
)

// ---------- passes for a phone that may be offline ----------
//
// Pocket Hub keeps the tickets and boarding passes coming up on the person's
// phone (encrypted in the browser), so they open at the gate without a
// connection. Unlike the widget, this answer carries what is needed to show
// the pass: the barcode, the booking reference, the seat. It opens only for
// the wallet:passes link (or the person's own sign-in), never for a pocket:*
// capability.

// offlineDays is how far ahead passes are kept on the phone.
const offlineDays = 30

// offlinePasses is how many passes go to the phone at most.
const offlinePasses = 12

type offlinePass struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	KindLabel   string `json:"kind_label"`
	Name        string `json:"name"`
	Issuer      string `json:"issuer,omitempty"`
	StartsAt    string `json:"starts_at,omitempty"`
	EndsAt      string `json:"ends_at,omitempty"`
	Venue       string `json:"venue,omitempty"`
	Destination string `json:"destination,omitempty"`
	Seat        string `json:"seat,omitempty"`
	Gate        string `json:"gate,omitempty"`
	Ref         string `json:"ref,omitempty"`
	Holder      string `json:"holder,omitempty"`
	Color       string `json:"color,omitempty"`
	CodeFormat  string `json:"code_format,omitempty"`
	CodeSVG     string `json:"code_svg,omitempty"`
	URL         string `json:"url"`
}

// handleOfflinePasses lists the passes coming up in the next 30 days and the
// pinned passes that are not over yet, soonest first, each with its barcode
// drawn as SVG.
func (s *Server) handleOfflinePasses(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid := actorID(ctx)
	now := time.Now()
	until := store.AddDays(now.Format("2006-01-02"), offlineDays)
	out := []offlinePass{}
	seen := map[int64]bool{}
	add := func(c store.Card) {
		if seen[c.ID] || len(out) == offlinePasses || passOver(c, now) {
			return
		}
		seen[c.ID] = true
		p := offlinePass{ID: cardKey(c), Kind: c.Kind, KindLabel: store.KindLabel(c.Kind), Name: c.Name, Issuer: c.Issuer, StartsAt: c.StartsAt, EndsAt: c.EndsAt,
			Venue: c.Venue, Destination: c.Destination, Seat: c.Seat, Gate: c.Gate, Ref: c.Ref, Holder: c.Holder, Color: c.Color, CodeFormat: c.CodeFormat, URL: cardURL(c)}
		if c.CodeFormat != "" && c.CodeValue != "" {
			if svg, err := codeSVG(c.CodeFormat, c.CodeValue); err == nil {
				p.CodeSVG = string(svg)
			}
		}
		out = append(out, p)
	}
	for _, c := range s.upcoming(ctx, uid, now, 0) {
		if d := c.Day(); d != "" && d <= until {
			add(c)
		}
	}
	pinned, err := s.store.ListCards(ctx, uid, store.CardFilter{Group: store.GroupPasses, Pinned: true, Sort: "starts"})
	if err != nil {
		s.fail(w, err, "offline passes")
		return
	}
	for _, c := range pinned {
		add(c)
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"passes": out})
}
