package calc

import (
	"scrumy/internal/models"
	"testing"
)

func TestComputeDeliveryStats(t *testing.T) {
	issue := func(category, changed string, sp float64, unplanned bool) models.JiraIssue {
		return models.JiraIssue{StatusCategoryKey: category, StatusCategoryChangedDate: changed, StoryPoints: sp, IsUnplanned: unplanned, TimeSpentHours: 1}
	}
	got := ComputeDeliveryStats(&models.JiraSnapshotData{Issues: []models.JiraIssue{
		issue("done", "2026-06-01T09:00:00.000+0530", 3, false), // first day
		issue("done", "2026-06-12T23:00:00.000+0530", 2, true),  // last day
		issue("done", "2026-05-30T10:00:00.000+0530", 8, false), // earlier sprint
		issue("done", "2026-06-13T10:00:00.000+0530", 5, false), // finished too late
		issue("indeterminate", "2026-06-02T10:00:00.000Z", 1, false),
	}}, "2026-06-01", "2026-06-12")

	want := models.DeliveryStats{DeliveredSP: 5, DeliveredUnplannedSP: 2, SpilloverCount: 2, SpilloverSP: 6, UnplannedCount: 1, UnplannedHours: 1, HoursLogged: 5}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestComputeVelocity(t *testing.T) {
	snaps := map[string]models.ForecastSnapshot{}
	var sprints []models.ForecastSprint
	add := func(id, end, state, dataState string, delivered float64, inHistory bool) {
		snaps[id] = models.ForecastSnapshot{DataState: dataState, Stats: models.DeliveryStats{DeliveredSP: delivered}}
		sprints = append(sprints, models.ForecastSprint{SnapshotID: id, EndDate: end, State: state, InHistory: inHistory})
	}
	if v := ComputeVelocity(sprints, snaps); v.Sprints != 0 {
		t.Fatalf("expected no history, got %+v", v)
	}
	add("old", "2026-01-01", "finished", "complete", 100, true) // fourth newest
	add("a", "2026-02-01", "finished", "complete", 20, true)
	add("b", "2026-03-01", "finished", "complete", 28, true)
	add("c", "2026-04-01", "finished", "complete", 30, true)
	add("stale", "2026-05-01", "finished", "partial", 2, true)
	add("running", "2026-06-01", "active", "partial", 4, true)
	add("dup", "2026-07-01", "finished", "complete", 90, false)

	if v := ComputeVelocity(sprints, snaps); v.Average != 26 || v.Sprints != 3 {
		t.Fatalf("got %+v, want 26 over 3", v)
	}
}
