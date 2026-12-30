package models

import "time"

type Team struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	// Aggregated counts for UI
	CapacityPlanCount int      `json:"capacity_plan_count,omitempty"`
	PresentationCount int      `json:"presentation_count,omitempty"`
	Admins            []string `json:"admins,omitempty"`   // List of user IDs who are admins
	IsAdmin           bool     `json:"is_admin,omitempty"` // Whether the current requester is an admin

	// Jira integration settings
	JiraURL      string `json:"jira_url"`
	JiraUser     string `json:"jira_user"`
	JiraToken    string `json:"jira_token,omitempty"`
	JiraJQL      string `json:"jira_jql"`
	JiraSPField  string `json:"jira_sp_field"`
	JiraTokenSet bool   `json:"jira_token_set"`
	JiraInsecure bool   `json:"jira_insecure"`
}

// Plan is a deprecated alias for Team, kept for backward compatibility.
type Plan = Team

type JiraSnapshot struct {
	ID                    string                `json:"id"`
	TeamID                string                `json:"team_id"`
	Name                  string                `json:"name"`
	StartDate             string                `json:"start_date"` // YYYY-MM-DD
	EndDate               string                `json:"end_date"`   // YYYY-MM-DD
	AllWorklogs           bool                  `json:"all_worklogs"`
	Data                  any                   `json:"data"` // parsed JiraSnapshotData (or raw JSON bytes)
	AutoRefreshEnabled    bool                  `json:"auto_refresh_enabled"`
	AutoRefreshTime       string                `json:"auto_refresh_time"`     // HH:MM (24-hour)
	AutoRefreshTimezone   string                `json:"auto_refresh_timezone"` // IANA name
	NextRunAt             *time.Time            `json:"next_run_at,omitempty"`
	LastAutoRefreshedAt   *time.Time            `json:"last_auto_refreshed_at,omitempty"`
	LastAutoRefreshStatus string                `json:"last_auto_refresh_status,omitempty"` // 'success' | 'failed' | 'skipped'
	LastAutoRefreshMsg    string                `json:"last_auto_refresh_msg,omitempty"`
	CreatedAt             time.Time             `json:"created_at"`
	UpdatedAt             time.Time             `json:"updated_at"`
	RefreshHistory        []JiraSnapshotRefresh `json:"refresh_history"`
}

type JiraAutoRefreshAudit struct {
	ID              string    `json:"id"`
	SnapshotID      string    `json:"snapshot_id"`
	SnapshotName    string    `json:"snapshot_name,omitempty"`
	TeamID          string    `json:"team_id"`
	TeamName        string    `json:"team_name,omitempty"`
	TriggeredAt     time.Time `json:"triggered_at"`
	TriggerType     string    `json:"trigger_type"` // scheduled | manual | disabled
	Status          string    `json:"status"`       // success | failed | skipped
	Message         string    `json:"message"`
	PrevStoryPoints float64   `json:"prev_story_points"`
	NewStoryPoints  float64   `json:"new_story_points"`
	PrevHoursLogged float64   `json:"prev_hours_logged"`
	NewHoursLogged  float64   `json:"new_hours_logged"`
	PrevIssuesCount int       `json:"prev_issues_count"`
	NewIssuesCount  int       `json:"new_issues_count"`
	DurationMs      int64     `json:"duration_ms"`
}

type AutoRefreshJobInfo struct {
	SnapshotID            string     `json:"snapshot_id"`
	SnapshotName          string     `json:"snapshot_name"`
	TeamID                string     `json:"team_id"`
	TeamName              string     `json:"team_name"`
	StartDate             string     `json:"start_date"`
	EndDate               string     `json:"end_date"`
	IsActive              bool       `json:"is_active"`   // start_date <= today <= end_date
	DateStatus            string     `json:"date_status"` // "active" | "upcoming" | "expired"
	AutoRefreshEnabled    bool       `json:"auto_refresh_enabled"`
	AutoRefreshTime       string     `json:"auto_refresh_time"`
	AutoRefreshTimezone   string     `json:"auto_refresh_timezone"` // IANA name
	NextRunAt             *time.Time `json:"next_run_at,omitempty"`
	LastAutoRefreshedAt   *time.Time `json:"last_auto_refreshed_at,omitempty"`
	LastAutoRefreshStatus string     `json:"last_auto_refresh_status,omitempty"`
	LastAutoRefreshMsg    string     `json:"last_auto_refresh_msg,omitempty"`
	JiraConfigured        bool       `json:"jira_configured"`
}

type JiraUserRefreshDelta struct {
	AuthorName      string  `json:"author_name"`
	AuthorAccountID string  `json:"author_account_id,omitempty"`
	AuthorEmail     string  `json:"author_email,omitempty"`
	PrevHoursLogged float64 `json:"prev_hours_logged"`
	NewHoursLogged  float64 `json:"new_hours_logged"`
	HoursDelta      float64 `json:"hours_delta"`
	// IssueDeltas lists the tickets whose hours changed. Absent on history recorded before it was tracked.
	IssueDeltas []JiraIssueRefreshDelta `json:"issue_deltas,omitempty"`
}

type JiraIssueRefreshDelta struct {
	IssueKey     string  `json:"issue_key"`
	IssueSummary string  `json:"issue_summary"`
	PrevHours    float64 `json:"prev_hours_logged"`
	NewHours     float64 `json:"new_hours_logged"`
	HoursDelta   float64 `json:"hours_delta"`
}

type JiraZeroLogMember struct {
	Name          string  `json:"name"`
	Email         string  `json:"email,omitempty"`
	JiraAccountID string  `json:"jira_account_id,omitempty"`
	TotalHours    float64 `json:"total_hours"`
}

type JiraSnapshotRefresh struct {
	ID                string                 `json:"id"`
	SnapshotID        string                 `json:"snapshot_id"`
	RefreshedAt       time.Time              `json:"refreshed_at"`
	PrevStoryPoints   float64                `json:"prev_story_points"`
	NewStoryPoints    float64                `json:"new_story_points"`
	PrevHoursLogged   float64                `json:"prev_hours_logged"`
	NewHoursLogged    float64                `json:"new_hours_logged"`
	PrevWorklogsCount int                    `json:"prev_worklogs_count"`
	NewWorklogsCount  int                    `json:"new_worklogs_count"`
	PrevIssuesCount   int                    `json:"prev_issues_count"`
	NewIssuesCount    int                    `json:"new_issues_count"`
	UserDeltas        []JiraUserRefreshDelta `json:"user_deltas"`
	UserDeltasAll     []JiraUserRefreshDelta `json:"user_deltas_all"`
	ZeroLogMembers    []JiraZeroLogMember    `json:"zero_log_members,omitempty"`
}

type JiraIssue struct {
	Key                       string  `json:"key"`
	Summary                   string  `json:"summary"`
	Status                    string  `json:"status"`
	StatusCategoryKey         string  `json:"status_category_key"`
	StoryPoints               float64 `json:"story_points"`
	TimeSpentHours            float64 `json:"time_spent_hours"`
	TimeSpentHoursAll         float64 `json:"time_spent_hours_all"`
	StatusCategoryChangedDate string  `json:"status_category_changed_date"`
	IsUnplanned               bool    `json:"is_unplanned,omitempty"`
}

type JiraTotals struct {
	TotalStoryPoints float64 `json:"total_story_points"`
	TotalHoursLogged float64 `json:"total_hours_logged"`
	TotalWorkLogs    int     `json:"total_work_logs"`
	AvgHoursPerSP    float64 `json:"avg_hours_per_sp"`
}

type JiraWorklogItem struct {
	IssueKey     string  `json:"issue_key"`
	IssueSummary string  `json:"issue_summary"`
	HoursLogged  float64 `json:"hours_logged"`
}

type JiraLeaderboardEntry struct {
	AuthorName      string            `json:"author_name"`
	AuthorAccountID string            `json:"author_account_id,omitempty"`
	AuthorEmail     string            `json:"author_email,omitempty"`
	HoursLogged     float64           `json:"hours_logged"`
	Percentage      float64           `json:"percentage"`
	Worklogs        []JiraWorklogItem `json:"worklogs"`
}

type JiraSnapshotData struct {
	Issues         []JiraIssue            `json:"issues"`
	Totals         JiraTotals             `json:"totals"`
	Leaderboard    []JiraLeaderboardEntry `json:"leaderboard"`
	TotalsAll      JiraTotals             `json:"totals_all"`
	LeaderboardAll []JiraLeaderboardEntry `json:"leaderboard_all"`
}

type User struct {
	ID            string    `json:"id"`
	Username      string    `json:"username"`
	Email         string    `json:"email"`
	JiraAccountID string    `json:"jira_account_id,omitempty"`
	PasswordHash  string    `json:"-"`
	Role          string    `json:"role"` // admin | user
	CreatedAt     time.Time `json:"created_at"`
}

type TeamMate struct {
	ID            string    `json:"id"`
	TeamID        string    `json:"team_id"`
	UserID        *string   `json:"user_id,omitempty"`
	Username      string    `json:"username,omitempty"` // populated if linked to a user
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	JiraAccountID string    `json:"jira_account_id,omitempty"`
	Role          string    `json:"role"`
	AvatarURL     string    `json:"avatar_url"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Session struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

type CapacityPlan struct {
	ID              string       `json:"id"`
	TeamID          string       `json:"team_id"`
	Name            string       `json:"name"`
	Status          string       `json:"status"` // draft | active | archived
	HoursPerSP      float64      `json:"hours_per_sp"`
	ProductiveHours float64      `json:"productive_hours"`
	LoadingFactor   float64      `json:"loading_factor"`
	CreatedAt       time.Time    `json:"created_at"`
	UpdatedAt       time.Time    `json:"updated_at"`
	Members         []TeamMember `json:"members,omitempty"`
	Sprints         []Sprint     `json:"sprints,omitempty"`
}

type TeamMember struct {
	ID             string  `json:"id"`
	CapacityPlanID string  `json:"capacity_plan_id"`
	Name           string  `json:"name"`
	Role           string  `json:"role"`
	UtilizationPct float64 `json:"utilization_pct"`
	SortOrder      int     `json:"sort_order"`
}

type Sprint struct {
	ID             string        `json:"id"`
	CapacityPlanID string        `json:"capacity_plan_id"`
	Name           string        `json:"name"`
	StartDate      string        `json:"start_date"` // YYYY-MM-DD
	EndDate        string        `json:"end_date"`   // YYYY-MM-DD
	SortOrder      int           `json:"sort_order"`
	SnapshotID     string        `json:"snapshot_id"` // empty if no snapshot is linked
	Leaves         []SprintLeave `json:"leaves,omitempty"`
}

type SprintLeave struct {
	ID       string  `json:"id"`
	SprintID string  `json:"sprint_id"`
	MemberID string  `json:"member_id"`
	Leaves   float64 `json:"leaves"`
}

// SprintSummary holds calculated values for one sprint
type SprintSummary struct {
	SprintID         string  `json:"sprint_id"`
	SprintName       string  `json:"sprint_name"`
	GrossPersonDays  float64 `json:"gross_person_days"`
	Leaves           float64 `json:"leaves"`
	NetPersonDays    float64 `json:"net_person_days"`
	LoadedPersonDays float64 `json:"loaded_person_days"`
	TargetSP         float64 `json:"target_sp"`
	ThinTarget       float64 `json:"thin_target"`
	StretchTarget    float64 `json:"stretch_target"`
}

type CapacitySummary struct {
	Sprints []SprintSummary `json:"sprints"`
	Totals  SprintSummary   `json:"totals"`
}

type Presentation struct {
	ID         string    `json:"id"`
	TeamID     string    `json:"team_id"`
	Type       string    `json:"type"`        // intro | retro
	TemplateID string    `json:"template_id"` // default | minimalist
	Title      string    `json:"title"`
	Status     string    `json:"status"` // draft | published
	SprintName string    `json:"sprint_name"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Content    any       `json:"content,omitempty"`
}
type Learning struct {
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Tags    []string `json:"tags"`
}

type Change struct {
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Tags    []string `json:"tags"`
}

type Contributor struct {
	Name         string `json:"name"`
	Contribution string `json:"contribution"`
}

// IntroContent is the JSON structure for a Scrum Intro presentation
type IntroContent struct {
	Learnings    []Learning    `json:"learnings"`
	Changes      []Change      `json:"changes"`
	PreviousData PreviousData  `json:"previous_data"`
	Epics        []Epic        `json:"epics"`
	Contributors []Contributor `json:"contributors"`
	ClosingText  string        `json:"closing_text"`
}

// RetroContent is the JSON structure for a Sprint Retro presentation
type RetroContent struct {
	PreviousData PreviousData  `json:"previous_data"`
	Feedback     []string      `json:"feedback"`
	Contributors []Contributor `json:"contributors"`
	ClosingText  string        `json:"closing_text"`
}

type PreviousData struct {
	TotalSPDelivered    float64 `json:"total_sp_delivered"`
	TotalHoursLogged    float64 `json:"total_hours_logged"`
	AvgHoursPerSP       float64 `json:"avg_hours_per_sp"`
	PlannedSP           float64 `json:"planned_sp"`
	ExecutedSP          float64 `json:"executed_sp"`
	TotalEpicsDelivered int     `json:"total_epics_delivered"`
}

type Epic struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Summary   string  `json:"summary"`
	WhyNeeded string  `json:"why_needed"`
	WhenDoing string  `json:"when_doing"`
	Audience  string  `json:"audience"`
	TotalSP   float64 `json:"total_sp"`
}

// SnapshotDemo is a snapshot issue that has been marked for a demo.
type SnapshotDemo struct {
	IssueKey    string `json:"issue_key"`
	Summary     string `json:"summary"`
	ScheduledAt string `json:"scheduled_at"` // YYYY-MM-DDTHH:MM, empty if unscheduled
}

// UserJourney is one person's work between two dates. It is computed on request and never stored.
type UserJourney struct {
	StartDate string            `json:"start_date"` // YYYY-MM-DD
	EndDate   string            `json:"end_date"`   // YYYY-MM-DD
	Items     []UserJourneyItem `json:"items"`
	Totals    UserJourneyTotals `json:"totals"`
}

type UserJourneyItem struct {
	Key               string  `json:"key"`
	Summary           string  `json:"summary"`
	IssueType         string  `json:"issue_type"`
	Status            string  `json:"status"`
	StatusCategoryKey string  `json:"status_category_key"`
	AssigneeName      string  `json:"assignee_name"`
	AssignedToMe      bool    `json:"assigned_to_me"`
	StoryPoints       float64 `json:"story_points"`
	HoursLogged       float64 `json:"hours_logged"`     // by this person, within the range
	LastLoggedDate    string  `json:"last_logged_date"` // empty if they logged nothing
	CompletedByMe     bool    `json:"completed_by_me"`  // assigned to them and moved to Done within the range
	CompletedDate     string  `json:"completed_date"`
	ActivityDate      string  `json:"activity_date"` // latest of the two dates above
}

type UserJourneyTotals struct {
	LoggedCount          int     `json:"logged_count"`
	CompletedCount       int     `json:"completed_count"`
	HoursLogged          float64 `json:"hours_logged"`
	CompletedStoryPoints float64 `json:"completed_story_points"`
}

// SavedJourney is a stored UserJourney. It is visible to its subject and to team admins.
type SavedJourney struct {
	ID            string       `json:"id"`
	TeamID        string       `json:"team_id"`
	Name          string       `json:"name"`
	SubjectName   string       `json:"subject_name"`
	StartDate     string       `json:"start_date"`
	EndDate       string       `json:"end_date"`
	CreatedByName string       `json:"created_by_name"`
	CreatedAt     *time.Time   `json:"created_at"`
	RefreshedAt   *time.Time   `json:"refreshed_at"`
	CanDelete     bool         `json:"can_delete"`
	CanHighlight  bool         `json:"can_highlight"`  // only whoever saved it
	Data          *UserJourney `json:"data,omitempty"` // left out of lists
	// Notes of the highlighted work items, by issue key. A note may be empty.
	Highlights map[string]string `json:"highlights,omitempty"` // left out of lists
}

// DeliveryStats is what a snapshot says happened between its start and end dates.
type DeliveryStats struct {
	DeliveredSP          float64 `json:"delivered_sp"`
	DeliveredUnplannedSP float64 `json:"delivered_unplanned_sp"`
	UnplannedCount       int     `json:"unplanned_count"`
	UnplannedHours       float64 `json:"unplanned_hours"`
	HoursLogged          float64 `json:"hours_logged"`
}

// ForecastSnapshot is a snapshot's delivery figures and the sprint it is compared with.
type ForecastSnapshot struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	StartDate string        `json:"start_date"`
	EndDate   string        `json:"end_date"`
	DataState string        `json:"data_state"` // none | partial | complete
	Stats     DeliveryStats `json:"stats"`
	PlannedSP *float64      `json:"planned_sp"` // target of the linked sprint, null if unlinked
}

// ForecastSprint is one capacity plan sprint next to what its snapshot shows.
type ForecastSprint struct {
	SprintID   string  `json:"sprint_id"`
	SprintName string  `json:"sprint_name"`
	PlanID     string  `json:"plan_id"`
	PlanName   string  `json:"plan_name"`
	StartDate  string  `json:"start_date"`
	EndDate    string  `json:"end_date"`
	State      string  `json:"state"` // upcoming | active | finished
	TargetSP   float64 `json:"target_sp"`
	SnapshotID string  `json:"snapshot_id"`
	// InHistory marks the one row per snapshot used for trends, when several plans link it.
	InHistory bool `json:"in_history"`
}

// Velocity is the average delivered by the most recent finished sprints.
type Velocity struct {
	Average float64 `json:"average"`
	Sprints int     `json:"sprints"` // how many went into the average, 0 if there is no history
}

type Forecast struct {
	Velocity  Velocity           `json:"velocity"`
	Sprints   []ForecastSprint   `json:"sprints"`
	Snapshots []ForecastSnapshot `json:"snapshots"`
}
