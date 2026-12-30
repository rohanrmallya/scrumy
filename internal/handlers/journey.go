package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"scrumy/internal/models"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type journeyRequest struct {
	Name      string `json:"name"`       // only used when saving
	MateID    string `json:"mate_id"`    // empty means the requester
	StartDate string `json:"start_date"` // YYYY-MM-DD
	EndDate   string `json:"end_date"`   // YYYY-MM-DD
}

// journeySubject is the person a journey is about.
type journeySubject struct {
	mateID, userID, name, accountID, email string
}

type httpError struct {
	status int
	msg    string
}

func (h *JiraHandler) requireUser(w http.ResponseWriter, r *http.Request) *models.User {
	user := h.Auth.GetUserFromContext(r.Context())
	if user == nil {
		respondErr(w, http.StatusUnauthorized, "authentication required")
	}
	return user
}

// journeySubjectFor finds the team mate a journey is wanted for. Anyone may ask
// for themselves; only team admins may ask for someone else.
func (h *JiraHandler) journeySubjectFor(user *models.User, teamID, mateID string) (*journeySubject, *httpError) {
	query := `SELECT id, COALESCE(user_id, ''), name, jira_account_id, email FROM team_mates WHERE team_id = ? AND `
	arg := mateID
	if mateID == "" {
		query += `user_id = ? ORDER BY jira_account_id = '' LIMIT 1`
		arg = user.ID
	} else {
		query += `id = ?`
	}

	var s journeySubject
	err := h.DB.QueryRow(query, teamID, arg).Scan(&s.mateID, &s.userID, &s.name, &s.accountID, &s.email)
	if err != nil && err != sql.ErrNoRows {
		return nil, &httpError{http.StatusInternalServerError, err.Error()}
	}
	if mateID != "" && (err == sql.ErrNoRows || s.userID != user.ID) && !h.Auth.IsTeamAdmin(user.ID, teamID) {
		return nil, &httpError{http.StatusForbidden, "only team admins can generate a journey for someone else"}
	}
	if err == sql.ErrNoRows {
		if mateID != "" {
			return nil, &httpError{http.StatusNotFound, "team mate not found"}
		}
		return nil, &httpError{http.StatusForbidden, "your login is not linked to a team mate in this team; ask a team admin to add you under Team Mates with your email"}
	}
	return &s, nil
}

// journeyDates parses the date range: both inclusive and at most a year apart.
func journeyDates(startDate, endDate string) (time.Time, time.Time, error) {
	start, startErr := time.Parse("2006-01-02", startDate)
	end, endErr := time.Parse("2006-01-02", endDate)
	switch {
	case startErr != nil || endErr != nil:
		return start, end, fmt.Errorf("start_date and end_date are required as YYYY-MM-DD")
	case end.Before(start):
		return start, end, fmt.Errorf("end date must not be before start date")
	case end.After(start.AddDate(1, 0, 0)):
		return start, end, fmt.Errorf("dates can be at most 1 year apart")
	}
	return start, end, nil
}

// buildJourney reads the request and fetches the journey it asks for from Jira.
func (h *JiraHandler) buildJourney(r *http.Request, user *models.User, teamID string) (journeyRequest, *journeySubject, *models.UserJourney, *httpError) {
	var body journeyRequest
	fail := func(e *httpError) (journeyRequest, *journeySubject, *models.UserJourney, *httpError) {
		return body, nil, nil, e
	}
	if err := decode(r, &body); err != nil {
		return fail(&httpError{http.StatusBadRequest, "invalid body"})
	}
	start, end, err := journeyDates(body.StartDate, body.EndDate)
	if err != nil {
		return fail(&httpError{http.StatusBadRequest, err.Error()})
	}
	subject, httpErr := h.journeySubjectFor(user, teamID, body.MateID)
	if httpErr != nil {
		return fail(httpErr)
	}
	client, _, spField, err := h.getClientForTeam(teamID)
	if err != nil {
		return fail(&httpError{http.StatusBadRequest, err.Error()})
	}
	if subject.accountID == "" {
		if subject.email == "" {
			return fail(&httpError{http.StatusBadRequest, subject.name + " has no email or Jira account ID under Team Mates"})
		}
		if subject.accountID, err = client.FindAccountIDByEmail(subject.email); err != nil {
			return fail(&httpError{http.StatusBadRequest, err.Error() + "; a team admin can set the Jira account ID under Team Mates"})
		}
	}
	journey, err := client.FetchUserJourney(subject.accountID, start, end, spField)
	if err != nil {
		return fail(&httpError{http.StatusBadGateway, err.Error()})
	}
	return body, subject, journey, nil
}

// UserJourney generates a journey without storing it.
func (h *JiraHandler) UserJourney(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil {
		return
	}
	_, _, journey, httpErr := h.buildJourney(r, user, teamIDParam(r))
	if httpErr != nil {
		respondErr(w, httpErr.status, httpErr.msg)
		return
	}
	respond(w, http.StatusOK, journey)
}

// SaveUserJourney generates a journey and stores it. The data always comes from
// Jira, never from the request.
func (h *JiraHandler) SaveUserJourney(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil {
		return
	}
	teamID := teamIDParam(r)
	body, subject, journey, httpErr := h.buildJourney(r, user, teamID)
	if httpErr != nil {
		respondErr(w, httpErr.status, httpErr.msg)
		return
	}

	name := strings.TrimSpace(body.Name)
	if name == "" {
		name = fmt.Sprintf("%s: %s to %s", subject.name, body.StartDate, body.EndDate)
	}
	data, err := json.Marshal(journey)
	if err != nil {
		respondErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	id := uuid.New().String()
	if _, err := h.DB.Exec(`
		INSERT INTO user_journeys (id, team_id, name, mate_id, subject_user_id, subject_name, account_id, start_date, end_date, data, created_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, id, teamID, name, subject.mateID, subject.userID, subject.name, subject.accountID, body.StartDate, body.EndDate, string(data), user.ID); err != nil {
		respondErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.respondSavedJourney(w, http.StatusCreated, user, teamID, id)
}

// savedJourneys returns the team's saved journeys the user may see: their own, or
// all of them for a team admin. A non-empty id narrows it to that one.
func (h *JiraHandler) savedJourneys(user *models.User, teamID, id string) ([]models.SavedJourney, error) {
	isAdmin := h.Auth.IsTeamAdmin(user.ID, teamID)
	rows, err := h.DB.Query(`
		SELECT j.id, j.team_id, j.name, j.subject_name, j.start_date, j.end_date,
		       COALESCE(u.username, ''), j.created_by, j.created_at, j.refreshed_at,
		       CASE WHEN ? = '' THEN '' ELSE j.data END
		FROM user_journeys j
		LEFT JOIN users u ON u.id = j.created_by
		WHERE j.team_id = ? AND (? = '' OR j.id = ?)
		  AND (? OR j.subject_user_id = ? OR EXISTS (
		        SELECT 1 FROM team_mates tm
		        WHERE tm.id = j.mate_id AND tm.user_id = ? AND tm.jira_account_id IN ('', j.account_id)))
		ORDER BY j.created_at DESC, j.rowid DESC
	`, id, teamID, id, id, isAdmin, user.ID, user.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	journeys := []models.SavedJourney{}
	for rows.Next() {
		var j models.SavedJourney
		var createdBy, createdAt, refreshedAt, data string
		if err := rows.Scan(&j.ID, &j.TeamID, &j.Name, &j.SubjectName, &j.StartDate, &j.EndDate,
			&j.CreatedByName, &createdBy, &createdAt, &refreshedAt, &data); err != nil {
			return nil, err
		}
		j.CreatedAt, j.RefreshedAt = parseDBTime(createdAt), parseDBTime(refreshedAt)
		j.CanDelete = isAdmin || createdBy == user.ID
		j.CanHighlight = createdBy == user.ID
		if data != "" {
			if err := json.Unmarshal([]byte(data), &j.Data); err != nil {
				return nil, err
			}
		}
		journeys = append(journeys, j)
	}
	return journeys, rows.Err()
}

// savedJourney loads the journey named in the URL. It answers "not found" both for
// a missing journey and for one the user may not see.
func (h *JiraHandler) savedJourney(w http.ResponseWriter, user *models.User, teamID, id string) *models.SavedJourney {
	journeys, err := h.savedJourneys(user, teamID, id)
	if err != nil {
		respondErr(w, http.StatusInternalServerError, err.Error())
		return nil
	}
	if id == "" || len(journeys) != 1 {
		respondErr(w, http.StatusNotFound, "journey not found")
		return nil
	}
	highlights, err := h.journeyHighlights(id)
	if err != nil {
		respondErr(w, http.StatusInternalServerError, err.Error())
		return nil
	}
	journeys[0].Highlights = highlights
	return &journeys[0]
}

func (h *JiraHandler) journeyHighlights(journeyID string) (map[string]string, error) {
	rows, err := h.DB.Query("SELECT issue_key, note FROM user_journey_highlights WHERE journey_id = ?", journeyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	highlights := map[string]string{}
	for rows.Next() {
		var key, note string
		if err := rows.Scan(&key, &note); err != nil {
			return nil, err
		}
		highlights[key] = note
	}
	return highlights, rows.Err()
}

const maxHighlightNote = 280

// highlightTarget loads the journey and work item named in the URL, for a change
// to its highlight. Only whoever saved the journey may make one.
func (h *JiraHandler) highlightTarget(w http.ResponseWriter, r *http.Request) (*models.User, *models.SavedJourney, string) {
	user := h.requireUser(w, r)
	if user == nil {
		return nil, nil, ""
	}
	saved := h.savedJourney(w, user, teamIDParam(r), chi.URLParam(r, "journeyID"))
	if saved == nil {
		return nil, nil, ""
	}
	if !saved.CanHighlight {
		respondErr(w, http.StatusForbidden, "only whoever saved this journey can highlight its work items")
		return nil, nil, ""
	}
	return user, saved, chi.URLParam(r, "issueKey")
}

// SaveJourneyHighlight highlights a work item, or changes the note on one.
func (h *JiraHandler) SaveJourneyHighlight(w http.ResponseWriter, r *http.Request) {
	user, saved, key := h.highlightTarget(w, r)
	if saved == nil {
		return
	}
	var body struct {
		Note string `json:"note"`
	}
	if err := decode(r, &body); err != nil {
		respondErr(w, http.StatusBadRequest, "invalid body")
		return
	}
	note := strings.TrimSpace(body.Note)
	if utf8.RuneCountInString(note) > maxHighlightNote {
		respondErr(w, http.StatusBadRequest, fmt.Sprintf("a note can be at most %d characters", maxHighlightNote))
		return
	}
	if saved.Data == nil || !slices.ContainsFunc(saved.Data.Items, func(i models.UserJourneyItem) bool { return i.Key == key }) {
		respondErr(w, http.StatusNotFound, "work item not in this journey")
		return
	}
	if _, err := h.DB.Exec(`
		INSERT INTO user_journey_highlights (journey_id, issue_key, note) VALUES (?, ?, ?)
		ON CONFLICT (journey_id, issue_key) DO UPDATE SET note = excluded.note
	`, saved.ID, key, note); err != nil {
		respondErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.respondSavedJourney(w, http.StatusOK, user, saved.TeamID, saved.ID)
}

func (h *JiraHandler) DeleteJourneyHighlight(w http.ResponseWriter, r *http.Request) {
	user, saved, key := h.highlightTarget(w, r)
	if saved == nil {
		return
	}
	if _, err := h.DB.Exec("DELETE FROM user_journey_highlights WHERE journey_id = ? AND issue_key = ?", saved.ID, key); err != nil {
		respondErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.respondSavedJourney(w, http.StatusOK, user, saved.TeamID, saved.ID)
}

func (h *JiraHandler) respondSavedJourney(w http.ResponseWriter, status int, user *models.User, teamID, id string) {
	if j := h.savedJourney(w, user, teamID, id); j != nil {
		respond(w, status, j)
	}
}

func (h *JiraHandler) ListUserJourneys(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil {
		return
	}
	journeys, err := h.savedJourneys(user, teamIDParam(r), "")
	if err != nil {
		respondErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond(w, http.StatusOK, journeys)
}

func (h *JiraHandler) GetUserJourney(w http.ResponseWriter, r *http.Request) {
	if user := h.requireUser(w, r); user != nil {
		h.respondSavedJourney(w, http.StatusOK, user, teamIDParam(r), chi.URLParam(r, "journeyID"))
	}
}

// RefreshUserJourney re-reads Jira for the same person and dates. The stored data
// is left alone if that fails.
func (h *JiraHandler) RefreshUserJourney(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil {
		return
	}
	teamID := teamIDParam(r)
	saved := h.savedJourney(w, user, teamID, chi.URLParam(r, "journeyID"))
	if saved == nil {
		return
	}

	var accountID string
	if err := h.DB.QueryRow("SELECT account_id FROM user_journeys WHERE id = ?", saved.ID).Scan(&accountID); err != nil {
		respondErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	start, end, err := journeyDates(saved.StartDate, saved.EndDate)
	if err != nil {
		respondErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	client, _, spField, err := h.getClientForTeam(teamID)
	if err != nil {
		respondErr(w, http.StatusBadRequest, err.Error())
		return
	}
	journey, err := client.FetchUserJourney(accountID, start, end, spField)
	if err != nil {
		respondErr(w, http.StatusBadGateway, err.Error())
		return
	}
	data, err := json.Marshal(journey)
	if err != nil {
		respondErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if _, err := h.DB.Exec("UPDATE user_journeys SET data = ?, refreshed_at = CURRENT_TIMESTAMP WHERE id = ?", string(data), saved.ID); err != nil {
		respondErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.respondSavedJourney(w, http.StatusOK, user, teamID, saved.ID)
}

func (h *JiraHandler) DeleteUserJourney(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil {
		return
	}
	saved := h.savedJourney(w, user, teamIDParam(r), chi.URLParam(r, "journeyID"))
	if saved == nil {
		return
	}
	if !saved.CanDelete {
		respondErr(w, http.StatusForbidden, "only team admins or whoever saved this journey can delete it")
		return
	}
	if _, err := h.DB.Exec("DELETE FROM user_journeys WHERE id = ?", saved.ID); err != nil {
		respondErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond(w, http.StatusOK, map[string]bool{"deleted": true})
}
