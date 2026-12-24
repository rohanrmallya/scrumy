package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"scrumy/internal/models"
	"time"

	"github.com/go-chi/chi/v5"
)

const demoTimeLayout = "2006-01-02T15:04"

func (h *JiraHandler) ListDemos(w http.ResponseWriter, r *http.Request) {
	snapshotID := chi.URLParam(r, "snapshotID")
	if _, ok := h.loadSnapshotData(w, teamIDParam(r), snapshotID); !ok {
		return
	}
	h.respondDemos(w, snapshotID)
}

// SaveDemo marks an issue for demo, and sets its time when scheduled_at is given.
func (h *JiraHandler) SaveDemo(w http.ResponseWriter, r *http.Request) {
	teamID := teamIDParam(r)
	snapshotID := chi.URLParam(r, "snapshotID")
	issueKey := chi.URLParam(r, "issueKey")

	user := h.Auth.GetUserFromContext(r.Context())
	if user == nil || !h.Auth.IsTeamAdmin(user.ID, teamID) {
		respondErr(w, http.StatusForbidden, "forbidden")
		return
	}

	var body struct {
		ScheduledAt *string `json:"scheduled_at"`
	}
	if err := decode(r, &body); err != nil {
		respondErr(w, 400, "invalid body")
		return
	}
	if body.ScheduledAt != nil && *body.ScheduledAt != "" {
		if _, err := time.Parse(demoTimeLayout, *body.ScheduledAt); err != nil {
			respondErr(w, 400, "scheduled_at must look like YYYY-MM-DDTHH:MM")
			return
		}
	}

	data, ok := h.loadSnapshotData(w, teamID, snapshotID)
	if !ok {
		return
	}
	summary, inSnapshot := "", false
	for _, issue := range data.Issues {
		if issue.Key == issueKey {
			summary, inSnapshot = issue.Summary, true
			break
		}
	}
	// An already marked issue stays editable even if a refresh dropped it.
	if !inSnapshot {
		var n int
		h.DB.QueryRow(`SELECT COUNT(*) FROM snapshot_demos WHERE snapshot_id=? AND issue_key=?`, snapshotID, issueKey).Scan(&n)
		if n == 0 {
			respondErr(w, 404, "issue not found in snapshot")
			return
		}
	}

	_, err := h.DB.Exec(`INSERT OR IGNORE INTO snapshot_demos (snapshot_id, issue_key, summary) VALUES (?, ?, ?)`,
		snapshotID, issueKey, summary)
	if err == nil && body.ScheduledAt != nil {
		_, err = h.DB.Exec(`UPDATE snapshot_demos SET scheduled_at=? WHERE snapshot_id=? AND issue_key=?`,
			*body.ScheduledAt, snapshotID, issueKey)
	}
	if err != nil {
		respondErr(w, 500, err.Error())
		return
	}
	h.respondDemos(w, snapshotID)
}

func (h *JiraHandler) DeleteDemo(w http.ResponseWriter, r *http.Request) {
	teamID := teamIDParam(r)
	snapshotID := chi.URLParam(r, "snapshotID")

	user := h.Auth.GetUserFromContext(r.Context())
	if user == nil || !h.Auth.IsTeamAdmin(user.ID, teamID) {
		respondErr(w, http.StatusForbidden, "forbidden")
		return
	}
	if _, ok := h.loadSnapshotData(w, teamID, snapshotID); !ok {
		return
	}
	if _, err := h.DB.Exec(`DELETE FROM snapshot_demos WHERE snapshot_id=? AND issue_key=?`,
		snapshotID, chi.URLParam(r, "issueKey")); err != nil {
		respondErr(w, 500, err.Error())
		return
	}
	h.respondDemos(w, snapshotID)
}

// loadSnapshotData also confirms the snapshot belongs to the team. It writes the error response itself.
func (h *JiraHandler) loadSnapshotData(w http.ResponseWriter, teamID, snapshotID string) (models.JiraSnapshotData, bool) {
	var data models.JiraSnapshotData
	var dataStr string
	err := h.DB.QueryRow(`SELECT data FROM jira_snapshots WHERE id=? AND team_id=?`, snapshotID, teamID).Scan(&dataStr)
	if err == sql.ErrNoRows {
		respondErr(w, 404, "snapshot not found")
		return data, false
	}
	if err == nil {
		err = json.Unmarshal([]byte(dataStr), &data)
	}
	if err != nil {
		respondErr(w, 500, err.Error())
		return data, false
	}
	return data, true
}

func (h *JiraHandler) respondDemos(w http.ResponseWriter, snapshotID string) {
	rows, err := h.DB.Query(`SELECT issue_key, summary, scheduled_at FROM snapshot_demos WHERE snapshot_id=? ORDER BY issue_key`, snapshotID)
	if err != nil {
		respondErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	list := []models.SnapshotDemo{}
	for rows.Next() {
		var d models.SnapshotDemo
		if err := rows.Scan(&d.IssueKey, &d.Summary, &d.ScheduledAt); err != nil {
			respondErr(w, 500, err.Error())
			return
		}
		list = append(list, d)
	}
	respond(w, 200, list)
}
