package calc

import (
	"scrumy/internal/models"
	"testing"
)

func TestComputeUserDeltas(t *testing.T) {
	oldEntries := []models.JiraLeaderboardEntry{
		{AuthorName: "Alice", HoursLogged: 10.0},
		{AuthorName: "Bob", HoursLogged: 15.0},
		{AuthorName: "Charlie", HoursLogged: 5.0},
	}

	newEntries := []models.JiraLeaderboardEntry{
		{AuthorName: "Alice", HoursLogged: 15.5}, // +5.5
		{AuthorName: "Bob", HoursLogged: 15.0},   // 0.0
		{AuthorName: "Charlie", HoursLogged: 4.0}, // -1.0
		{AuthorName: "Diana", HoursLogged: 8.0},  // +8.0 (new)
	}

	deltas := ComputeUserDeltas(oldEntries, newEntries)

	if len(deltas) != 4 {
		t.Fatalf("expected 4 deltas, got %d", len(deltas))
	}

	// First should be Diana (+8.0)
	if deltas[0].AuthorName != "Diana" || deltas[0].HoursDelta != 8.0 || deltas[0].PrevHoursLogged != 0.0 || deltas[0].NewHoursLogged != 8.0 {
		t.Errorf("expected Diana +8.0, got %+v", deltas[0])
	}

	// Second should be Alice (+5.5)
	if deltas[1].AuthorName != "Alice" || deltas[1].HoursDelta != 5.5 || deltas[1].PrevHoursLogged != 10.0 || deltas[1].NewHoursLogged != 15.5 {
		t.Errorf("expected Alice +5.5, got %+v", deltas[1])
	}

	// Third should be Bob (0.0)
	if deltas[2].AuthorName != "Bob" || deltas[2].HoursDelta != 0.0 || deltas[2].PrevHoursLogged != 15.0 || deltas[2].NewHoursLogged != 15.0 {
		t.Errorf("expected Bob 0.0, got %+v", deltas[2])
	}

	// Fourth should be Charlie (-1.0)
	if deltas[3].AuthorName != "Charlie" || deltas[3].HoursDelta != -1.0 || deltas[3].PrevHoursLogged != 5.0 || deltas[3].NewHoursLogged != 4.0 {
		t.Errorf("expected Charlie -1.0, got %+v", deltas[3])
	}
}

func TestComputeUserDeltasIssueBreakdown(t *testing.T) {
	entry := func(name string, hours float64, items ...models.JiraWorklogItem) models.JiraLeaderboardEntry {
		return models.JiraLeaderboardEntry{AuthorName: name, HoursLogged: hours, Worklogs: items}
	}
	item := func(key string, hours float64) models.JiraWorklogItem {
		return models.JiraWorklogItem{IssueKey: key, HoursLogged: hours}
	}

	deltas := ComputeUserDeltas(
		[]models.JiraLeaderboardEntry{
			entry("Mover", 5, item("A-1", 3), item("A-2", 2)),
			entry("Legacy", 4),
		},
		[]models.JiraLeaderboardEntry{
			entry("Mover", 5, item("A-2", 2), item("A-3", 3)),
			entry("Legacy", 6, item("A-1", 6)),
		},
	)

	got := map[string][]models.JiraIssueRefreshDelta{}
	for _, d := range deltas {
		got[d.AuthorName] = d.IssueDeltas
	}

	// Unchanged A-2 is omitted; hours moved from A-1 to A-3 show despite an equal total.
	mover := got["Mover"]
	if len(mover) != 2 || mover[0].IssueKey != "A-3" || mover[0].HoursDelta != 3 || mover[1].IssueKey != "A-1" || mover[1].HoursDelta != -3 {
		t.Errorf("unexpected breakdown for Mover: %+v", mover)
	}
	// No previous per-ticket data means there is nothing to compare against.
	if len(got["Legacy"]) != 0 {
		t.Errorf("expected no breakdown for Legacy, got %+v", got["Legacy"])
	}
}
