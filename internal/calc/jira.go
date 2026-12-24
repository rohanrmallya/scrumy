package calc

import (
	"math"
	"scrumy/internal/models"
	"sort"
)

// ComputeUserDeltas calculates the change in logged hours for each contributor between two leaderboard states.
func ComputeUserDeltas(oldEntries, newEntries []models.JiraLeaderboardEntry) []models.JiraUserRefreshDelta {
	oldMap := make(map[string]float64)
	authorAccountIDMap := make(map[string]string)
	authorEmailMap := make(map[string]string)

	for _, e := range oldEntries {
		oldMap[e.AuthorName] = e.HoursLogged
		if e.AuthorAccountID != "" {
			authorAccountIDMap[e.AuthorName] = e.AuthorAccountID
		}
		if e.AuthorEmail != "" {
			authorEmailMap[e.AuthorName] = e.AuthorEmail
		}
	}

	newMap := make(map[string]float64)
	for _, e := range newEntries {
		newMap[e.AuthorName] = e.HoursLogged
		if e.AuthorAccountID != "" {
			authorAccountIDMap[e.AuthorName] = e.AuthorAccountID
		}
		if e.AuthorEmail != "" {
			authorEmailMap[e.AuthorName] = e.AuthorEmail
		}
	}

	oldWorklogs := make(map[string][]models.JiraWorklogItem)
	newWorklogs := make(map[string][]models.JiraWorklogItem)
	// Older snapshots stored hours without per-ticket worklogs; comparing against
	// them would report every ticket as newly logged.
	noDetail := make(map[string]bool)
	for _, e := range oldEntries {
		oldWorklogs[e.AuthorName] = e.Worklogs
		noDetail[e.AuthorName] = e.HoursLogged > 0 && len(e.Worklogs) == 0
	}
	for _, e := range newEntries {
		newWorklogs[e.AuthorName] = e.Worklogs
	}

	authors := make(map[string]bool)
	for a := range oldMap {
		authors[a] = true
	}
	for a := range newMap {
		authors[a] = true
	}

	var deltas []models.JiraUserRefreshDelta
	for author := range authors {
		prev := oldMap[author]
		curr := newMap[author]
		delta := math.Round((curr-prev)*100) / 100
		prev = math.Round(prev*100) / 100
		curr = math.Round(curr*100) / 100

		var issueDeltas []models.JiraIssueRefreshDelta
		if !noDetail[author] {
			issueDeltas = computeIssueDeltas(oldWorklogs[author], newWorklogs[author])
		}

		deltas = append(deltas, models.JiraUserRefreshDelta{
			IssueDeltas:     issueDeltas,
			AuthorName:      author,
			AuthorAccountID: authorAccountIDMap[author],
			AuthorEmail:     authorEmailMap[author],
			PrevHoursLogged: prev,
			NewHoursLogged:  curr,
			HoursDelta:      delta,
		})
	}

	// Sort by highest delta first, then by new hours logged descending, then by name alphabetically
	sort.Slice(deltas, func(i, j int) bool {
		if deltas[i].HoursDelta != deltas[j].HoursDelta {
			return deltas[i].HoursDelta > deltas[j].HoursDelta
		}
		if deltas[i].NewHoursLogged != deltas[j].NewHoursLogged {
			return deltas[i].NewHoursLogged > deltas[j].NewHoursLogged
		}
		return deltas[i].AuthorName < deltas[j].AuthorName
	})

	if deltas == nil {
		deltas = []models.JiraUserRefreshDelta{}
	}
	return deltas
}

// computeIssueDeltas returns the tickets whose logged hours differ, largest increase first.
func computeIssueDeltas(oldItems, newItems []models.JiraWorklogItem) []models.JiraIssueRefreshDelta {
	byKey := make(map[string]*models.JiraIssueRefreshDelta)
	get := func(item models.JiraWorklogItem) *models.JiraIssueRefreshDelta {
		d, ok := byKey[item.IssueKey]
		if !ok {
			d = &models.JiraIssueRefreshDelta{IssueKey: item.IssueKey}
			byKey[item.IssueKey] = d
		}
		d.IssueSummary = item.IssueSummary
		return d
	}
	for _, item := range oldItems {
		get(item).PrevHours += item.HoursLogged
	}
	for _, item := range newItems {
		get(item).NewHours += item.HoursLogged
	}

	var deltas []models.JiraIssueRefreshDelta
	for _, d := range byKey {
		d.HoursDelta = math.Round((d.NewHours-d.PrevHours)*100) / 100
		if d.HoursDelta == 0 {
			continue
		}
		d.PrevHours = math.Round(d.PrevHours*100) / 100
		d.NewHours = math.Round(d.NewHours*100) / 100
		deltas = append(deltas, *d)
	}
	sort.Slice(deltas, func(i, j int) bool {
		if deltas[i].HoursDelta != deltas[j].HoursDelta {
			return deltas[i].HoursDelta > deltas[j].HoursDelta
		}
		return deltas[i].IssueKey < deltas[j].IssueKey
	})
	return deltas
}
