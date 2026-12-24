package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"scrumy/internal/models"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestSnapshotDemos(t *testing.T) {
	database, _, _, jiraH := setupTestDB(t)
	mustExec := func(q string, args ...any) {
		if _, err := database.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	mustExec(`INSERT INTO teams (id, name) VALUES ('t1', 'A'), ('t2', 'B')`)
	mustExec(`INSERT INTO users (id, username, password_hash, role) VALUES ('u1', 'lead', 'x', 'admin')`)
	mustExec(`INSERT INTO jira_snapshots (id, team_id, name, start_date, end_date, data) VALUES ('s1', 't1', 'S', '2026-01-01', '2026-01-14', ?)`,
		`{"issues":[{"key":"AB-1","summary":"Login"}]}`)

	admin := &models.User{ID: "u1", Username: "lead", Role: "admin"}
	call := func(h http.HandlerFunc, user *models.User, team, key, body string) (int, []models.SnapshotDemo) {
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("teamID", team)
		rctx.URLParams.Add("snapshotID", "s1")
		rctx.URLParams.Add("issueKey", key)
		ctx := context.WithValue(context.Background(), chi.RouteCtxKey, rctx)
		if user != nil {
			ctx = context.WithValue(ctx, userContextKey, user)
		}
		rec := httptest.NewRecorder()
		h(rec, httptest.NewRequest("PUT", "/", strings.NewReader(body)).WithContext(ctx))
		var list []models.SnapshotDemo
		if rec.Code == 200 {
			if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
				t.Fatal(err)
			}
		}
		return rec.Code, list
	}
	expect := func(got, want int) {
		t.Helper()
		if got != want {
			t.Fatalf("status %d, want %d", got, want)
		}
	}

	code, _ := call(jiraH.SaveDemo, nil, "t1", "AB-1", `{}`)
	expect(code, 403)
	code, _ = call(jiraH.SaveDemo, admin, "t1", "NOPE-1", `{}`)
	expect(code, 404)
	code, _ = call(jiraH.SaveDemo, admin, "t2", "AB-1", `{}`)
	expect(code, 404)
	code, _ = call(jiraH.SaveDemo, admin, "t1", "AB-1", `{"scheduled_at":"tomorrow"}`)
	expect(code, 400)

	code, list := call(jiraH.SaveDemo, admin, "t1", "AB-1", `{"scheduled_at":"2026-01-15T14:30"}`)
	expect(code, 200)
	// Marking again without a time keeps the schedule, even after the issue leaves the snapshot.
	mustExec(`UPDATE jira_snapshots SET data='{"issues":[]}' WHERE id='s1'`)
	code, list = call(jiraH.SaveDemo, admin, "t1", "AB-1", `{}`)
	expect(code, 200)
	if len(list) != 1 || list[0].ScheduledAt != "2026-01-15T14:30" || list[0].Summary != "Login" {
		t.Fatalf("unexpected demos: %+v", list)
	}

	code, list = call(jiraH.DeleteDemo, admin, "t1", "AB-1", ``)
	expect(code, 200)
	if len(list) != 0 {
		t.Fatalf("expected no demos, got %+v", list)
	}
}
