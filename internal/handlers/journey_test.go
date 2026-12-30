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

func TestSavedUserJourneys(t *testing.T) {
	database, _, _, jiraH := setupTestDB(t)
	mustExec := func(q string) {
		if _, err := database.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	mustExec(`INSERT INTO teams (id, name, jira_url, jira_user, jira_token) VALUES ('t1', 'A', 'mock', 'u', 't')`)
	mustExec(`INSERT INTO users (id, username, password_hash, role) VALUES ('u1', 'alice', 'x', 'user'), ('u2', 'bob', 'x', 'user'), ('u3', 'lead', 'x', 'user')`)
	mustExec(`INSERT INTO team_admins (team_id, user_id) VALUES ('t1', 'u3')`)
	mustExec(`INSERT INTO team_mates (id, team_id, user_id, name, jira_account_id) VALUES ('m1', 't1', 'u1', 'Alice', 'jira-alice-101'), ('m2', 't1', 'u2', 'Bob', 'jira-bob-102')`)

	alice := &models.User{ID: "u1", Username: "alice", Role: "user"}
	bob := &models.User{ID: "u2", Username: "bob", Role: "user"}
	lead := &models.User{ID: "u3", Username: "lead", Role: "user"}

	call := func(h http.HandlerFunc, user *models.User, journeyID, body string, want int) []byte {
		t.Helper()
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("teamID", "t1")
		rctx.URLParams.Add("journeyID", journeyID)
		ctx := context.WithValue(context.Background(), chi.RouteCtxKey, rctx)
		ctx = context.WithValue(ctx, userContextKey, user)
		rec := httptest.NewRecorder()
		h(rec, httptest.NewRequest("POST", "/", strings.NewReader(body)).WithContext(ctx))
		if rec.Code != want {
			t.Fatalf("status %d, want %d: %s", rec.Code, want, rec.Body)
		}
		return rec.Body.Bytes()
	}
	count := func(user *models.User) int {
		var list []models.SavedJourney
		if err := json.Unmarshal(call(jiraH.ListUserJourneys, user, "", "", 200), &list); err != nil {
			t.Fatal(err)
		}
		return len(list)
	}
	body := func(mate string) string {
		return `{"mate_id":"` + mate + `","start_date":"2026-01-01","end_date":"2026-12-31"}`
	}

	call(jiraH.UserJourney, alice, "", body("m2"), 403)
	call(jiraH.SaveUserJourney, alice, "", body("m2"), 403)
	call(jiraH.UserJourney, lead, "", body("missing"), 404)

	var saved models.SavedJourney
	if err := json.Unmarshal(call(jiraH.SaveUserJourney, lead, "", body("m1"), 201), &saved); err != nil {
		t.Fatal(err)
	}
	if saved.SubjectName != "Alice" || saved.Data == nil || len(saved.Data.Items) == 0 {
		t.Fatalf("unexpected journey %+v", saved)
	}

	// The subject and admins see it; another member does not even learn it exists.
	if count(alice) != 1 || count(lead) != 1 || count(bob) != 0 {
		t.Fatal("wrong visibility")
	}
	call(jiraH.GetUserJourney, bob, saved.ID, "", 404)
	call(jiraH.RefreshUserJourney, bob, saved.ID, "", 404)
	call(jiraH.DeleteUserJourney, bob, saved.ID, "", 404)

	// Only whoever saved it may highlight, and highlights survive a refresh.
	key := saved.Data.Items[0].Key
	highlight := func(h http.HandlerFunc, user *models.User, issueKey, body string, want int) models.SavedJourney {
		t.Helper()
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("teamID", "t1")
		rctx.URLParams.Add("journeyID", saved.ID)
		rctx.URLParams.Add("issueKey", issueKey)
		ctx := context.WithValue(context.Background(), chi.RouteCtxKey, rctx)
		ctx = context.WithValue(ctx, userContextKey, user)
		rec := httptest.NewRecorder()
		h(rec, httptest.NewRequest("PUT", "/", strings.NewReader(body)).WithContext(ctx))
		if rec.Code != want {
			t.Fatalf("status %d, want %d: %s", rec.Code, want, rec.Body)
		}
		var j models.SavedJourney
		if want == 200 {
			if err := json.Unmarshal(rec.Body.Bytes(), &j); err != nil {
				t.Fatal(err)
			}
		}
		return j
	}
	highlight(jiraH.SaveJourneyHighlight, alice, key, `{}`, 403)
	highlight(jiraH.SaveJourneyHighlight, bob, key, `{}`, 404)
	highlight(jiraH.SaveJourneyHighlight, lead, "NOPE-1", `{}`, 404)
	highlight(jiraH.SaveJourneyHighlight, lead, key, `{"note":"`+strings.Repeat("é", 281)+`"}`, 400)
	highlight(jiraH.SaveJourneyHighlight, lead, key, `{"note":"first"}`, 200)
	highlight(jiraH.SaveJourneyHighlight, lead, key, `{"note":" Led the rollout "}`, 200)

	var refreshed models.SavedJourney
	if err := json.Unmarshal(call(jiraH.RefreshUserJourney, alice, saved.ID, "", 200), &refreshed); err != nil {
		t.Fatal(err)
	}
	if refreshed.Highlights[key] != "Led the rollout" || refreshed.CanHighlight {
		t.Fatalf("unexpected highlights %+v", refreshed)
	}
	highlight(jiraH.DeleteJourneyHighlight, alice, key, "", 403)
	if got := highlight(jiraH.DeleteJourneyHighlight, lead, key, "", 200); len(got.Highlights) != 0 {
		t.Fatalf("highlight was not removed: %+v", got.Highlights)
	}
	// Alice did not save it, so only an admin can delete it.
	call(jiraH.DeleteUserJourney, alice, saved.ID, "", 403)
	call(jiraH.DeleteUserJourney, lead, saved.ID, "", 200)
	if count(lead) != 0 {
		t.Fatal("journey was not deleted")
	}
}

func TestUserJourney_Access(t *testing.T) {
	database, _, _, jiraH := setupTestDB(t)
	mustExec := func(q string) {
		if _, err := database.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	mustExec(`INSERT INTO teams (id, name, jira_url, jira_user, jira_token) VALUES ('t1', 'A', 'mock', 'u', 't')`)
	mustExec(`INSERT INTO users (id, username, password_hash, role) VALUES ('u1', 'alice', 'x', 'user'), ('u2', 'boss', 'x', 'admin')`)
	mustExec(`INSERT INTO team_mates (id, team_id, user_id, name, jira_account_id) VALUES ('m1', 't1', 'u1', 'Alice', 'jira-alice-101')`)

	call := func(user *models.User, body string) (int, models.UserJourney) {
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("teamID", "t1")
		ctx := context.WithValue(context.Background(), chi.RouteCtxKey, rctx)
		if user != nil {
			ctx = context.WithValue(ctx, userContextKey, user)
		}
		rec := httptest.NewRecorder()
		jiraH.UserJourney(rec, httptest.NewRequest("POST", "/", strings.NewReader(body)).WithContext(ctx))
		var journey models.UserJourney
		if rec.Code == http.StatusOK {
			if err := json.Unmarshal(rec.Body.Bytes(), &journey); err != nil {
				t.Fatal(err)
			}
		}
		return rec.Code, journey
	}
	expect := func(got, want int) {
		t.Helper()
		if got != want {
			t.Fatalf("status %d, want %d", got, want)
		}
	}

	alice := &models.User{ID: "u1", Username: "alice", Role: "user"}
	year := `{"start_date":"2026-01-01","end_date":"2027-01-01"}`

	code, _ := call(nil, year)
	expect(code, 401)
	// Even a super admin only gets their own journey, so needs their own link.
	code, _ = call(&models.User{ID: "u2", Username: "boss", Role: "admin"}, year)
	expect(code, 403)
	code, _ = call(alice, `{"start_date":"2026-01-01","end_date":"2027-01-02"}`)
	expect(code, 400)
	code, _ = call(alice, `{"start_date":"2026-02-01","end_date":"2026-01-01"}`)
	expect(code, 400)

	code, journey := call(alice, year)
	expect(code, 200)
	if journey.Totals.LoggedCount == 0 {
		t.Fatalf("expected logged items from the mock, got %+v", journey)
	}
}
