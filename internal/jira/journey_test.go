package jira

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestClient_FetchUserJourney(t *testing.T) {
	worklog := func(account, started string, seconds int) string {
		return fmt.Sprintf(`{"author":{"accountId":%q},"started":%q,"timeSpentSeconds":%d}`, account, started, seconds)
	}
	issue := func(key, assignee, extra string) string {
		return fmt.Sprintf(`{"key":%q,"fields":{"summary":"s","status":{"name":"Done","statusCategory":{"key":"done"}},"assignee":{"accountId":%q},"sp":3%s}}`, key, assignee, extra)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case r.URL.Path == "/rest/api/3/myself":
			fmt.Fprint(w, `{"timeZone":"Asia/Kolkata"}`)
		case r.URL.Path == "/rest/api/3/search/jql" && strings.HasPrefix(q.Get("jql"), "worklogAuthor"):
			if q.Get("nextPageToken") == "" {
				// L-1 embeds only part of its worklogs.
				fmt.Fprintf(w, `{"nextPageToken":"p2","issues":[%s]}`, issue("L-1", "other", `,"worklog":{"total":2,"worklogs":[]}`))
				return
			}
			// L-2: in range by local time only. L-3: only someone else logged in range.
			fmt.Fprintf(w, `{"issues":[%s,%s]}`,
				issue("L-2", "me", `,"worklog":{"total":1,"worklogs":[`+worklog("me", "2025-12-31T20:00:00.000+0000", 3600)+`]}`),
				issue("L-3", "other", `,"worklog":{"total":1,"worklogs":[`+worklog("other", "2026-02-01T10:00:00.000+0000", 3600)+`]}`))
		case r.URL.Path == "/rest/api/3/search/jql":
			fmt.Fprintf(w, `{"issues":[%s,%s]}`,
				issue("L-2", "me", `,"statuscategorychangeddate":"2026-03-05T10:00:00.000+0530"`),
				issue("D-1", "me", `,"statuscategorychangeddate":"2026-02-05T10:00:00.000+0530"`))
		case r.URL.Path == "/rest/api/3/issue/L-1/worklog":
			if q.Get("startedAfter") == "" || q.Get("startedBefore") == "" {
				t.Error("worklog request is not date bounded")
			}
			// Served one per page to exercise startAt paging.
			started := map[string]string{"0": "2026-01-10T10:00:00.000+0530", "1": "2026-01-11T10:00:00.000+0530"}[q.Get("startAt")]
			fmt.Fprintf(w, `{"maxResults":1,"total":2,"worklogs":[%s]}`, worklog("me", started, 1800))
		default:
			t.Errorf("unexpected request %s", r.URL)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	got, err := NewClient(server.URL, "u", "t").FetchUserJourney("me", start, start.AddDate(1, 0, 0), "sp")
	if err != nil {
		t.Fatal(err)
	}

	var keys []string
	for _, item := range got.Items {
		keys = append(keys, item.Key)
	}
	if want := "L-2,D-1,L-1"; strings.Join(keys, ",") != want {
		t.Fatalf("items = %v, want %s", keys, want)
	}
	if got.Totals.HoursLogged != 2 || got.Totals.LoggedCount != 2 || got.Totals.CompletedCount != 2 || got.Totals.CompletedStoryPoints != 6 {
		t.Errorf("unexpected totals %+v", got.Totals)
	}
}
