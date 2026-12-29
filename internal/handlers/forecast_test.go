package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"scrumy/internal/models"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

func TestSprintSnapshotsAndForecast(t *testing.T) {
	database, _, _, jiraH := setupTestDB(t)
	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := database.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	mustExec(`INSERT INTO teams (id, name, jira_url, jira_user, jira_token) VALUES ('t1', 'A', 'mock', 'u', 'x'), ('t2', 'B', '', '', '')`)
	mustExec(`INSERT INTO users (id, username, password_hash, role) VALUES ('u1', 'lead', 'x', 'admin')`)
	mustExec(`INSERT INTO capacity_plans (id, team_id, name, status, hours_per_sp, productive_hours, loading_factor) VALUES ('p1', 't1', 'Q', 'active', 6, 6, 1)`)
	mustExec(`INSERT INTO team_members (id, capacity_plan_id, name, utilization_pct) VALUES ('m1', 'p1', 'Alice', 100)`)
	mustExec(`INSERT INTO sprints (id, capacity_plan_id, name, start_date, end_date) VALUES
		('past', 'p1', 'Sprint 1', '2026-06-01', '2026-06-12'),
		('next', 'p1', 'Sprint 2', '2099-01-05', '2099-01-16')`)
	mustExec(`INSERT INTO jira_snapshots (id, team_id, name, start_date, end_date) VALUES ('other', 't2', 'S', '2026-06-01', '2026-06-12')`)

	admin := &models.User{ID: "u1", Username: "lead", Role: "admin"}
	call := func(h http.HandlerFunc, user *models.User, team, sprint, body string) (int, string) {
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("teamID", team)
		rctx.URLParams.Add("cpID", "p1")
		rctx.URLParams.Add("sprintID", sprint)
		ctx := context.WithValue(context.Background(), chi.RouteCtxKey, rctx)
		if user != nil {
			ctx = context.WithValue(ctx, userContextKey, user)
		}
		rec := httptest.NewRecorder()
		h(rec, httptest.NewRequest("POST", "/", strings.NewReader(body)).WithContext(ctx))
		var out struct {
			SnapshotID string `json:"snapshot_id"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out.SnapshotID
	}
	expect := func(got, want int) {
		t.Helper()
		if got != want {
			t.Fatalf("status %d, want %d", got, want)
		}
	}

	code, _ := call(jiraH.CreateSprintSnapshot, nil, "t1", "past", `{}`)
	expect(code, 403)
	code, _ = call(jiraH.CreateSprintSnapshot, admin, "t2", "past", `{}`) // plan belongs to t1
	expect(code, 404)
	code, _ = call(jiraH.LinkSprintSnapshot, admin, "t1", "past", `{"snapshot_id":"other"}`)
	expect(code, 404)

	code, past := call(jiraH.CreateSprintSnapshot, admin, "t1", "past", `{"auto_refresh_enabled":true,"auto_refresh_timezone":"UTC"}`)
	expect(code, 200)
	code, _ = call(jiraH.CreateSprintSnapshot, admin, "t1", "past", `{}`)
	expect(code, 409)
	code, next := call(jiraH.CreateSprintSnapshot, admin, "t1", "next", `{"auto_refresh_enabled":true}`)
	expect(code, 200)
	var scheduled string
	if err := database.QueryRow(`SELECT group_concat(id) FROM jira_snapshots WHERE auto_refresh_enabled = 1`).Scan(&scheduled); err != nil || scheduled != next {
		t.Fatalf("only the upcoming sprint should be scheduled, got %q (%v)", scheduled, err)
	}

	forecast := func() *models.Forecast {
		t.Helper()
		f, err := jiraH.buildForecast("t1", time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC))
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	f := forecast()
	// The mock has SCRUM-101 (3 SP) and SCRUM-103 (8 SP) done in the window, SCRUM-102 (5 SP) open.
	if f.Velocity.Sprints != 1 || f.Velocity.Average != 11 {
		t.Fatalf("velocity %+v", f.Velocity)
	}
	for _, s := range f.Snapshots {
		switch s.ID {
		case past:
			if s.Name != "Sprint 1" || s.DataState != "complete" || s.Stats.SpilloverSP != 5 || s.PlannedSP == nil || *s.PlannedSP != 10 {
				t.Fatalf("past snapshot %+v", s)
			}
		case next:
			if s.DataState != "none" || s.Stats.DeliveredSP != 0 {
				t.Fatalf("upcoming snapshot should be empty: %+v", s)
			}
		}
	}

	// Moving a snapshot to another sprint in the plan unlinks the first.
	code, _ = call(jiraH.LinkSprintSnapshot, admin, "t1", "next", `{"snapshot_id":"`+past+`"}`)
	expect(code, 200)
	for _, s := range forecast().Sprints {
		if want := map[string]string{"past": "", "next": past}[s.SprintID]; s.SnapshotID != want {
			t.Fatalf("sprint %s linked to %q, want %q", s.SprintID, s.SnapshotID, want)
		}
	}

	// Deleting a snapshot leaves the sprint in place, unlinked.
	mustExec(`DELETE FROM jira_snapshots WHERE id = ?`, past)
	if got := forecast(); len(got.Sprints) != 2 || got.Sprints[1].SnapshotID != "" {
		t.Fatalf("after delete: %+v", got.Sprints)
	}
}
