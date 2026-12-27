package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/Justdan111/ThreathIQ/backend/internal/store"
)

const demoPassword = "Demo-Password-1"

// seed adds invented demo data. It refuses to touch a database that has users.
func seed(ctx context.Context, pool *pgxpool.Pool) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(demoPassword), 12)
	if err != nil {
		return err
	}
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return fmt.Errorf("the database already has %d users; seed needs an empty one", n)
		}
		people := []struct{ name, email, org, role string }{
			{"Demo Admin", "admin@example.com", "ThreatIQ", "admin"},
			{"Demo User", "user@example.com", "Wuse Community Watch", "user"},
			{"Sample Neighbour", "neighbour@example.com", "Lekki Residents", "user"},
			{"Sample Shopkeeper", "shopkeeper@example.com", "Garki Traders", "user"},
		}
		ids := make([]string, len(people))
		for i, p := range people {
			ids[i] = store.NewID("usr")
			if _, err := tx.Exec(ctx, `INSERT INTO users (id,name,email,password_hash,organization,role,email_verified) VALUES ($1,$2,$3,$4,$5,$6,true)`,
				ids[i], p.name, p.email, string(hash), p.org, p.role); err != nil {
				return err
			}
		}
		places := []struct {
			name     string
			lat, lng float64
		}{
			{"Wuse Market, Abuja", 9.0667, 7.4667}, {"Garki Area 11, Abuja", 9.0333, 7.4917},
			{"Maitama, Abuja", 9.0882, 7.4951}, {"Lekki Phase 1, Lagos", 6.4478, 3.4723},
			{"Victoria Island, Lagos", 6.4281, 3.4219}, {"Ikeja, Lagos", 6.6018, 3.3515},
			{"Old Aba Road, Port Harcourt", 4.8396, 7.0336}, {"Sabon Gari, Kano", 12.0167, 8.5333},
		}
		events := []struct{ category, severity, title, desc string }{
			{"accident", "critical", "Multi-vehicle collision", "Several vehicles have collided and traffic is blocked in both directions. Emergency services are on the scene."},
			{"suspicious", "high", "People checking parked cars", "Two people were seen trying the doors of parked cars along the street late in the evening, then leaving on foot."},
			{"closure", "medium", "Road closed for repairs", "One lane is closed while crews repair the surface. Expect delays and use another route if you can."},
			{"theft", "high", "Phone snatched near the bus stop", "A phone was taken by someone on a motorcycle close to the bus stop. Nobody was hurt."},
			{"hazard", "medium", "Fallen power line", "A power line is down across the pavement after last night's wind. Keep well away and keep children clear."},
			{"natural", "high", "Flooding on the main road", "Water is above kerb height after heavy rain and small cars are getting stuck. Avoid the underpass."},
			{"hazard", "critical", "Strong smell of gas", "There is a strong smell of gas around the shops and people are leaving the area. Do not use naked flames."},
			{"other", "low", "Street lights out", "The street lights have been off for several nights, leaving the walkway very dark after about seven."},
		}
		for n := range 64 {
			p, e := places[(n*5+n/8)%len(places)], events[(n*3+n/5)%len(events)]
			status := []string{"verified", "verified", "resolved", "pending", "verified", "rejected"}[n%6]
			if n < 5 {
				status = []string{"pending", "pending", "verified", "pending", "verified"}[n]
			}
			hoursAgo := float64(n*n)*0.35 + float64(n)*2 + 0.2
			reporter := ids[1+n%2]
			id := store.NewID("inc")
			if _, err := tx.Exec(ctx, `INSERT INTO incidents (id,category,title,description,location,lat,lng,severity,status,anonymous,reported_by,confidence,created_at,updated_at,reviewed_at,reviewed_by,review_note)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9::text,$10,$11,$12, now()-make_interval(secs=>$13*3600), now()-make_interval(secs=>$13*3600),
					CASE WHEN $9::text='pending' THEN NULL ELSE now()-make_interval(secs=>$13*3600*0.9) END,
					CASE WHEN $9::text='pending' THEN NULL ELSE $14 END, CASE WHEN $9::text='rejected' THEN 'Could not be confirmed.' ELSE '' END)`,
				id, e.category, e.title, e.desc, p.name, p.lat+float64(n%7-3)*0.0021, p.lng+float64(n%5-2)*0.0027,
				e.severity, status, n%3 != 0, reporter, 38+(n%4)*12, hoursAgo, ids[0]); err != nil {
				return err
			}
			for v := range n % 4 {
				voter := []string{ids[3], ids[0], ids[1+(n+1)%2]}[v]
				if _, err := tx.Exec(ctx, `INSERT INTO incident_votes (incident_id,user_id,vote,created_at) VALUES ($1,$2,'confirm', now()-make_interval(secs=>$3*3000))`, id, voter, hoursAgo); err != nil {
					return err
				}
			}
		}
		_, err := tx.Exec(ctx, `INSERT INTO alert_areas (id,user_id,label,lat,lng,radius_km,min_severity) VALUES ($1,$2,'Home',9.0667,7.4667,5,'medium')`, store.NewID("area"), ids[1])
		return err
	})
	if err == nil {
		fmt.Printf("Demo data added. Sign in as admin@example.com or user@example.com with %s\n", demoPassword)
	}
	return err
}
