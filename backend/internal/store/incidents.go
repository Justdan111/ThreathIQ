package store

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Justdan111/ThreathIQ/backend/internal/score"
)

type Person struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

type Photo struct {
	ID     string `json:"id"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type Incident struct {
	ID          string   `json:"id"`
	Category    string   `json:"category"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Location    string   `json:"location"`
	Lat         *float64 `json:"lat"`
	Lng         *float64 `json:"lng"`
	// Approximate means lat and lng are only within about a kilometre.
	Approximate bool `json:"approximate"`
	// DetailsRemoved means the report is old enough to have lost its photos and
	// exact position; see package retention.
	DetailsRemoved bool       `json:"detailsRemoved"`
	Severity       string     `json:"severity"`
	Status         string     `json:"status"`
	Verified       bool       `json:"verified"`
	Confidence     int        `json:"confidence"`
	Anonymous      bool       `json:"anonymous"`
	ReviewNote     string     `json:"reviewNote"`
	ReviewedAt     *time.Time `json:"reviewedAt"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
	Confirmations  int        `json:"confirmations"`
	Flags          int        `json:"flags"`
	Comments       int        `json:"comments"`
	MyVote         *string    `json:"myVote"`
	Mine           bool       `json:"mine"`
	// ReportedBy is null on an anonymous report, even for admins: they have to
	// ask through Reporter, which leaves a record.
	ReportedBy *Person `json:"reportedBy"`
	Evidence   []Photo `json:"evidence,omitempty"`
}

// $1 is always the viewer's id.
const incidentSelect = `
	SELECT i.id, i.category, i.title, i.description, i.location, i.lat, i.lng, i.public_lat, i.public_lng, i.redacted_at IS NOT NULL,
		i.severity, i.status, i.confidence,
		i.anonymous, i.review_note, i.reviewed_at, i.created_at, i.updated_at,
		(SELECT count(*) FROM incident_votes v WHERE v.incident_id=i.id AND v.vote='confirm'),
		(SELECT count(*) FROM incident_votes v WHERE v.incident_id=i.id AND v.vote='flag'),
		(SELECT count(*) FROM comments c WHERE c.incident_id=i.id),
		(SELECT v.vote FROM incident_votes v WHERE v.incident_id=i.id AND v.user_id=$1),
		coalesce(i.reported_by=$1, false), u.id, u.name, u.role
	FROM incidents i LEFT JOIN users u ON u.id=i.reported_by`

// visible hides rejected reports from everyone but admins and the reporter.
func visible(viewer User) string {
	if viewer.Admin() {
		return "true"
	}
	return "(i.status <> 'rejected' OR i.reported_by=$1)"
}

func scanIncident(row pgx.Row, viewer User) (Incident, error) {
	var i Incident
	var id, name, role *string
	var lat, lng *float64 // blurred
	err := row.Scan(&i.ID, &i.Category, &i.Title, &i.Description, &i.Location, &i.Lat, &i.Lng, &lat, &lng, &i.DetailsRemoved, &i.Severity, &i.Status,
		&i.Confidence, &i.Anonymous, &i.ReviewNote, &i.ReviewedAt, &i.CreatedAt, &i.UpdatedAt, &i.Confirmations,
		&i.Flags, &i.Comments, &i.MyVote, &i.Mine, &id, &name, &role)
	if err != nil {
		return i, notFound(err)
	}
	// Only the reporter and admins get the exact spot, which could be a home.
	if lat != nil && (i.DetailsRemoved || (!i.Mine && !viewer.Admin())) {
		i.Lat, i.Lng, i.Approximate = lat, lng, true
	}
	i.Verified = i.Status == "verified" || i.Status == "resolved"
	if id != nil && (!i.Anonymous || i.Mine) {
		i.ReportedBy = &Person{*id, *name, *role}
	}
	return i, nil
}

type Filter struct {
	Page, Limit                        int
	Severity, Category, Status, Search string
	Sort                               string
	Mine                               bool
}

func (s *Store) ListIncidents(ctx context.Context, viewer User, f Filter) ([]Incident, int, error) {
	args := []any{viewer.ID}
	where := []string{visible(viewer), "$1::text IS NOT NULL"}
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if f.Severity != "" {
		add("i.severity=$%d", f.Severity)
	}
	if f.Category != "" {
		add("i.category=$%d", f.Category)
	}
	if f.Status != "" {
		add("i.status=$%d", f.Status)
	} else if !f.Mine {
		where = append(where, "i.status <> 'rejected'") // listed only when asked for
	}
	if f.Search != "" {
		add("strpos(lower(i.title || ' ' || i.description || ' ' || i.location), lower($%d)) > 0", f.Search)
	}
	if f.Mine {
		where = append(where, "i.reported_by=$1")
	}
	cond := " WHERE " + strings.Join(where, " AND ")

	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM incidents i`+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	order := map[string]string{
		"oldest":   "i.created_at, i.id",
		"severity": "severity_rank(i.severity) DESC, i.created_at DESC, i.id",
	}[f.Sort]
	if order == "" {
		order = "i.created_at DESC, i.id"
	}
	args = append(args, f.Limit, (f.Page-1)*f.Limit)
	rows, err := s.pool.Query(ctx, incidentSelect+cond+fmt.Sprintf(" ORDER BY %s LIMIT $%d OFFSET $%d", order, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	list, err := collectIncidents(rows, viewer)
	return list, total, err
}

func collectIncidents(rows pgx.Rows, viewer User) ([]Incident, error) {
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Incident, error) { return scanIncident(r, viewer) })
}

func (s *Store) Incident(ctx context.Context, viewer User, id string) (Incident, error) {
	i, err := scanIncident(s.pool.QueryRow(ctx, incidentSelect+` WHERE i.id=$2 AND `+visible(viewer), viewer.ID, id), viewer)
	if err != nil {
		return i, err
	}
	rows, err := s.pool.Query(ctx, `SELECT id, width, height FROM evidence WHERE incident_id=$1 ORDER BY created_at, id`, id)
	if err != nil {
		return i, err
	}
	i.Evidence, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Photo])
	return i, err
}

type NewIncident struct {
	Category, Title, Description, Location, Severity string
	Lat, Lng                                         *float64
	Anonymous                                        bool
	Photos                                           []Photo
}

// CreateIncident returns the new id and the admins notified, if any.
func (s *Store) CreateIncident(ctx context.Context, reporter User, n NewIncident) (string, []string, error) {
	id := NewID("inc")
	var told []string
	err := s.tx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO incidents (id, category, title, description, location, lat, lng, severity, anonymous, reported_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
			id, n.Category, n.Title, n.Description, n.Location, n.Lat, n.Lng, n.Severity, n.Anonymous, reporter.ID)
		if err != nil {
			return err
		}
		for _, p := range n.Photos {
			if _, err := tx.Exec(ctx, `INSERT INTO evidence (id, incident_id, width, height) VALUES ($1,$2,$3,$4)`, p.ID, id, p.Width, p.Height); err != nil {
				return err
			}
		}
		if n.Severity == "critical" {
			rows, err := tx.Query(ctx, `SELECT id FROM users WHERE role='admin' AND id<>$1`, reporter.ID)
			if err != nil {
				return err
			}
			if told, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
				return err
			}
			if err := notify(ctx, tx, told, "moderation", "Critical report needs review", n.Title+" · "+n.Location, &id); err != nil {
				return err
			}
		}
		return rescore(ctx, tx, id)
	})
	return id, told, err
}

// rescore recomputes confidence from what is stored. Old reports keep their last
// score, since the photos and reporter it was based on are gone.
func rescore(ctx context.Context, tx pgx.Tx, id string) error {
	var sig score.Signals
	err := tx.QueryRow(ctx, `
		SELECT i.description, i.lat IS NOT NULL,
			(SELECT count(*) FROM evidence e WHERE e.incident_id=i.id),
			count(v.*) FILTER (WHERE v.vote='confirm'),
			count(v.*) FILTER (WHERE v.vote='flag'),
			(SELECT count(*) FROM incidents p WHERE p.reported_by=i.reported_by AND p.id<>i.id AND p.status<>'pending'),
			(SELECT count(*) FROM incidents p WHERE p.reported_by=i.reported_by AND p.id<>i.id AND p.status IN ('verified','resolved'))
		FROM incidents i LEFT JOIN incident_votes v ON v.incident_id=i.id
		WHERE i.id=$1 GROUP BY i.id`, id).
		Scan(&sig.Description, &sig.HasCoordinates, &sig.Photos, &sig.Confirms, &sig.Flags,
			&sig.ReporterReviewed, &sig.ReporterVerified)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE incidents SET confidence=$2 WHERE id=$1 AND redacted_at IS NULL`, id, score.Confidence(sig))
	return err
}
