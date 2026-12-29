package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"scrumy/internal/calc"
	"scrumy/internal/models"
	"scrumy/internal/scheduler"
	"sort"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// sprintForRequest checks that the caller administers the team and that the sprint is in it.
func (h *JiraHandler) sprintForRequest(w http.ResponseWriter, r *http.Request) (teamID, cpID string, s models.Sprint, ok bool) {
	teamID, cpID = teamIDParam(r), chi.URLParam(r, "cpID")
	user := h.Auth.GetUserFromContext(r.Context())
	if user == nil || !h.Auth.IsTeamAdmin(user.ID, teamID) {
		respondErr(w, http.StatusForbidden, "forbidden")
		return
	}
	err := h.DB.QueryRow(`
		SELECT s.id, s.name, s.start_date, s.end_date, COALESCE(s.snapshot_id, '')
		FROM sprints s JOIN capacity_plans p ON p.id = s.capacity_plan_id
		WHERE s.id = ? AND p.id = ? AND p.team_id = ?
	`, chi.URLParam(r, "sprintID"), cpID, teamID).Scan(&s.ID, &s.Name, &s.StartDate, &s.EndDate, &s.SnapshotID)
	if err == sql.ErrNoRows {
		respondErr(w, 404, "sprint not found")
		return
	} else if err != nil {
		respondErr(w, 500, err.Error())
		return
	}
	return teamID, cpID, s, true
}

// setSprintSnapshot links a sprint, or unlinks it when snapshotID is empty.
// Within one plan a snapshot belongs to a single sprint, so linking it moves it.
func (h *JiraHandler) setSprintSnapshot(cpID, sprintID, snapshotID string) error {
	tx, err := h.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if snapshotID != "" {
		if _, err := tx.Exec(`UPDATE sprints SET snapshot_id = NULL WHERE capacity_plan_id = ? AND snapshot_id = ?`, cpID, snapshotID); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`UPDATE sprints SET snapshot_id = NULLIF(?, '') WHERE id = ?`, snapshotID, sprintID); err != nil {
		return err
	}
	return tx.Commit()
}

func (h *JiraHandler) LinkSprintSnapshot(w http.ResponseWriter, r *http.Request) {
	teamID, cpID, sprint, ok := h.sprintForRequest(w, r)
	if !ok {
		return
	}
	var body struct {
		SnapshotID string `json:"snapshot_id"`
	}
	if err := decode(r, &body); err != nil {
		respondErr(w, 400, "invalid body")
		return
	}
	if body.SnapshotID != "" {
		var found int
		if err := h.DB.QueryRow(`SELECT COUNT(*) FROM jira_snapshots WHERE id = ? AND team_id = ?`, body.SnapshotID, teamID).Scan(&found); err != nil || found == 0 {
			respondErr(w, 404, "snapshot not found")
			return
		}
	}
	if err := h.setSprintSnapshot(cpID, sprint.ID, body.SnapshotID); err != nil {
		respondErr(w, 500, err.Error())
		return
	}
	respond(w, 200, map[string]string{"snapshot_id": body.SnapshotID})
}

// CreateSprintSnapshot makes a snapshot named and dated after a sprint and links the two.
// A snapshot with the same name and dates, say from another plan, is linked instead.
func (h *JiraHandler) CreateSprintSnapshot(w http.ResponseWriter, r *http.Request) {
	teamID, cpID, sprint, ok := h.sprintForRequest(w, r)
	if !ok {
		return
	}
	var body struct {
		AutoRefreshEnabled bool   `json:"auto_refresh_enabled"`
		AutoRefreshTime    string `json:"auto_refresh_time"`
		Timezone           string `json:"auto_refresh_timezone"`
	}
	if err := decode(r, &body); err != nil {
		respondErr(w, 400, "invalid body")
		return
	}
	if sprint.SnapshotID != "" {
		respondErr(w, 409, "this sprint already has a snapshot")
		return
	}
	if body.AutoRefreshTime == "" {
		// Late in the day, so the run on the last day of the sprint sees that day's work.
		body.AutoRefreshTime = "23:00"
	}
	if !validTimezone(body.Timezone) {
		respondErr(w, 400, "invalid timezone")
		return
	}

	var id string
	err := h.DB.QueryRow(`SELECT id FROM jira_snapshots WHERE team_id = ? AND name = ? AND start_date = ? AND end_date = ? ORDER BY created_at DESC LIMIT 1`,
		teamID, sprint.Name, sprint.StartDate, sprint.EndDate).Scan(&id)
	if err == sql.ErrNoRows {
		var code int
		if id, code, err = h.insertSprintSnapshot(teamID, sprint, body.AutoRefreshEnabled, body.AutoRefreshTime, body.Timezone); err != nil {
			respondErr(w, code, err.Error())
			return
		}
	} else if err != nil {
		respondErr(w, 500, err.Error())
		return
	}

	if err := h.setSprintSnapshot(cpID, sprint.ID, id); err != nil {
		respondErr(w, 500, err.Error())
		return
	}
	respond(w, 200, map[string]string{"snapshot_id": id})
}

func (h *JiraHandler) insertSprintSnapshot(teamID string, sprint models.Sprint, autoRefresh bool, at, timezone string) (string, int, error) {
	client, jql, spField, err := h.getClientForTeam(teamID)
	if err != nil {
		return "", 400, err
	}

	// A sprint that hasn't started has nothing to read yet; the first refresh fills it.
	data := &models.JiraSnapshotData{
		Issues:         []models.JiraIssue{},
		Leaderboard:    []models.JiraLeaderboardEntry{},
		LeaderboardAll: []models.JiraLeaderboardEntry{},
	}
	var fetchedAt sql.NullString
	now := time.Now()
	_, status := scheduler.IsSnapshotActive(sprint.StartDate, sprint.EndDate, now.In(scheduler.Location(timezone)))
	// Daily refresh only runs during a sprint, so there is nothing to schedule once it is over.
	autoRefresh = autoRefresh && status != "expired"
	if status != "upcoming" {
		if data, err = client.FetchRetroData(jql, sprint.StartDate, sprint.EndDate, spField); err != nil {
			return "", 500, fmt.Errorf("failed to fetch data from Jira: %w", err)
		}
		fetchedAt = sql.NullString{String: now.UTC().Format("2006-01-02 15:04:05"), Valid: true}
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return "", 500, err
	}
	var nextRun sql.NullString
	if autoRefresh {
		nextRun = sql.NullString{String: scheduler.NextRunValue(at, timezone, now), Valid: true}
	}
	id := uuid.NewString()
	_, err = h.DB.Exec(`
		INSERT INTO jira_snapshots (
			id, team_id, name, start_date, end_date, data,
			auto_refresh_enabled, auto_refresh_time, auto_refresh_timezone, next_run_at, data_fetched_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, id, teamID, sprint.Name, sprint.StartDate, sprint.EndDate, string(jsonData),
		autoRefresh, at, timezone, nextRun, fetchedAt)
	if err != nil {
		return "", 500, err
	}
	return id, 200, nil
}

// GetForecast compares every sprint in the team's capacity plans with what its snapshot shows.
func (h *JiraHandler) GetForecast(w http.ResponseWriter, r *http.Request) {
	forecast, err := h.buildForecast(teamIDParam(r), time.Now())
	if err != nil {
		respondErr(w, 500, err.Error())
		return
	}
	respond(w, 200, forecast)
}

func (h *JiraHandler) buildForecast(teamID string, now time.Time) (*models.Forecast, error) {
	snapshots, err := h.forecastSnapshots(teamID)
	if err != nil {
		return nil, err
	}

	// Active plans first, then the latest edited: the first to link a snapshot speaks for it.
	rows, err := h.DB.Query(`
		SELECT id FROM capacity_plans WHERE team_id = ?
		ORDER BY CASE status WHEN 'active' THEN 0 WHEN 'draft' THEN 1 ELSE 2 END, updated_at DESC
	`, teamID)
	if err != nil {
		return nil, err
	}
	var planIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		planIDs = append(planIDs, id)
	}
	rows.Close()

	f := &models.Forecast{Sprints: []models.ForecastSprint{}, Snapshots: []models.ForecastSnapshot{}}
	plans := &CapacityHandler{DB: h.DB, Auth: h.Auth}
	today := now.Format("2006-01-02")
	for _, planID := range planIDs {
		cp, err := plans.loadFull(planID)
		if err != nil {
			return nil, err
		}
		for i, summary := range calc.ComputeSummary(&cp).Sprints {
			s := cp.Sprints[i]
			row := models.ForecastSprint{
				SprintID: s.ID, SprintName: s.Name, PlanID: cp.ID, PlanName: cp.Name,
				StartDate: s.StartDate, EndDate: s.EndDate, State: "active",
				TargetSP: summary.TargetSP, SnapshotID: s.SnapshotID,
			}
			if today < s.StartDate {
				row.State = "upcoming"
			} else if today > s.EndDate {
				row.State = "finished"
			}
			if snap, ok := snapshots[s.SnapshotID]; ok && snap.PlannedSP == nil {
				target := summary.TargetSP
				snap.PlannedSP = &target
				snapshots[s.SnapshotID] = snap
				row.InHistory = true
			}
			f.Sprints = append(f.Sprints, row)
		}
	}
	sort.SliceStable(f.Sprints, func(i, j int) bool { return f.Sprints[i].StartDate < f.Sprints[j].StartDate })

	f.Velocity = calc.ComputeVelocity(f.Sprints, snapshots)
	for _, s := range snapshots {
		f.Snapshots = append(f.Snapshots, s)
	}
	sort.Slice(f.Snapshots, func(i, j int) bool {
		a, b := f.Snapshots[i], f.Snapshots[j]
		if a.StartDate != b.StartDate {
			return a.StartDate > b.StartDate
		}
		return a.ID < b.ID
	})
	return f, nil
}

func (h *JiraHandler) forecastSnapshots(teamID string) (map[string]models.ForecastSnapshot, error) {
	rows, err := h.DB.Query(`
		SELECT s.id, s.name, s.start_date, s.end_date, s.data, s.auto_refresh_timezone,
		       COALESCE(s.data_fetched_at,
		                (SELECT MAX(refreshed_at) FROM jira_snapshot_refresh_logs WHERE snapshot_id = s.id),
		                s.created_at)
		FROM jira_snapshots s WHERE s.team_id = ?
	`, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[string]models.ForecastSnapshot{}
	for rows.Next() {
		var s models.ForecastSnapshot
		var dataStr, timezone, fetched string
		if err := rows.Scan(&s.ID, &s.Name, &s.StartDate, &s.EndDate, &dataStr, &timezone, &fetched); err != nil {
			return nil, err
		}
		var data models.JiraSnapshotData
		_ = json.Unmarshal([]byte(dataStr), &data)
		s.Stats = calc.ComputeDeliveryStats(&data, s.StartDate, s.EndDate)
		s.DataState = dataState(fetched, timezone, s.StartDate, s.EndDate)
		out[s.ID] = s
	}
	return out, rows.Err()
}

// dataState says how much of the window had passed when the data was last read from Jira.
func dataState(fetched, timezone, start, end string) string {
	t := parseDBTime(fetched)
	if t == nil {
		return "none"
	}
	switch day := t.In(scheduler.Location(timezone)).Format("2006-01-02"); {
	case day < start:
		return "none"
	case day < end:
		return "partial"
	}
	return "complete"
}
