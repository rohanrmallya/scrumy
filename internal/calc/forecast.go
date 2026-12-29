package calc

import (
	"math"
	"scrumy/internal/models"
	"sort"
	"strings"
)

// velocitySprints is how many recent sprints the velocity average covers.
const velocitySprints = 3

// ComputeDeliveryStats reads a snapshot as the outcome of the window start..end (YYYY-MM-DD).
// An issue counts as delivered only if it reached Done inside the window, so a snapshot
// refreshed late does not take credit for work finished after the sprint.
func ComputeDeliveryStats(data *models.JiraSnapshotData, start, end string) models.DeliveryStats {
	var s models.DeliveryStats
	for _, issue := range data.Issues {
		s.HoursLogged += issue.TimeSpentHours
		if issue.IsUnplanned {
			s.UnplannedCount++
			s.UnplannedHours += issue.TimeSpentHours
		}

		done := strings.EqualFold(issue.StatusCategoryKey, "done") || strings.EqualFold(issue.Status, "done")
		changed := issue.StatusCategoryChangedDate
		if len(changed) > 10 {
			changed = changed[:10]
		}
		switch {
		case !done || changed > end:
			s.SpilloverCount++
			s.SpilloverSP += issue.StoryPoints
		case changed != "" && changed < start:
			// Finished in an earlier sprint and only had time logged in this one.
		default:
			s.DeliveredSP += issue.StoryPoints
			if issue.IsUnplanned {
				s.DeliveredUnplannedSP += issue.StoryPoints
			}
		}
	}
	for _, v := range []*float64{&s.DeliveredSP, &s.DeliveredUnplannedSP, &s.SpilloverSP, &s.UnplannedHours, &s.HoursLogged} {
		*v = math.Round(*v*100) / 100
	}
	return s
}

// ComputeVelocity averages delivered points over the latest finished sprints with complete data.
func ComputeVelocity(sprints []models.ForecastSprint, snapshots map[string]models.ForecastSnapshot) models.Velocity {
	var history []models.ForecastSprint
	for _, sp := range sprints {
		if sp.InHistory && sp.State == "finished" && snapshots[sp.SnapshotID].DataState == "complete" {
			history = append(history, sp)
		}
	}
	sort.SliceStable(history, func(i, j int) bool { return history[i].EndDate > history[j].EndDate })
	history = history[:min(len(history), velocitySprints)]

	if len(history) == 0 {
		return models.Velocity{}
	}
	total := 0.0
	for _, sp := range history {
		total += snapshots[sp.SnapshotID].Stats.DeliveredSP
	}
	return models.Velocity{Average: math.Round(total/float64(len(history))*100) / 100, Sprints: len(history)}
}
