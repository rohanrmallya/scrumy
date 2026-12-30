-- Scrumy Database Schema

CREATE TABLE IF NOT EXISTS teams (
    id            TEXT PRIMARY KEY,
    name          TEXT NOT NULL,
    jira_url      TEXT NOT NULL DEFAULT '',
    jira_user     TEXT NOT NULL DEFAULT '',
    jira_token    TEXT NOT NULL DEFAULT '',
    jira_jql      TEXT NOT NULL DEFAULT '',
    jira_sp_field TEXT NOT NULL DEFAULT '',
    jira_insecure INTEGER NOT NULL DEFAULT 0,
    created_at    DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at    DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS jira_snapshots (
    id                       TEXT PRIMARY KEY,
    team_id                  TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    name                     TEXT NOT NULL,
    start_date               TEXT NOT NULL, -- YYYY-MM-DD
    end_date                 TEXT NOT NULL, -- YYYY-MM-DD
    all_worklogs             INTEGER NOT NULL DEFAULT 0,
    data                     TEXT NOT NULL DEFAULT '{}', -- JSON blob
    auto_refresh_enabled     INTEGER NOT NULL DEFAULT 0,
    auto_refresh_time        TEXT NOT NULL DEFAULT '09:00',
    auto_refresh_timezone    TEXT NOT NULL DEFAULT '', -- IANA zone of auto_refresh_time, '' = server local
    next_run_at              DATETIME, -- UTC
    last_auto_refreshed_at   DATETIME,
    last_auto_refresh_status TEXT NOT NULL DEFAULT '',
    last_auto_refresh_msg    TEXT NOT NULL DEFAULT '',
    data_fetched_at          DATETIME, -- UTC time data was last read from Jira, NULL = use refresh log or created_at
    created_at               DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at               DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS capacity_plans (
    id                  TEXT PRIMARY KEY,
    team_id             TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    name                TEXT NOT NULL,
    status              TEXT NOT NULL DEFAULT 'draft', -- draft | active | archived
    hours_per_sp        REAL NOT NULL DEFAULT 8,
    productive_hours    REAL NOT NULL DEFAULT 6,
    loading_factor      REAL NOT NULL DEFAULT 0.75,
    created_at          DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS team_members (
    id                TEXT PRIMARY KEY,
    capacity_plan_id  TEXT NOT NULL REFERENCES capacity_plans(id) ON DELETE CASCADE,
    name              TEXT NOT NULL,
    role              TEXT NOT NULL DEFAULT '',
    utilization_pct   REAL NOT NULL DEFAULT 100,
    sort_order        INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS sprints (
    id                TEXT PRIMARY KEY,
    capacity_plan_id  TEXT NOT NULL REFERENCES capacity_plans(id) ON DELETE CASCADE,
    name              TEXT NOT NULL,
    start_date        TEXT NOT NULL, -- YYYY-MM-DD
    end_date          TEXT NOT NULL, -- YYYY-MM-DD
    sort_order        INTEGER NOT NULL DEFAULT 0,
    snapshot_id       TEXT REFERENCES jira_snapshots(id) ON DELETE SET NULL -- what was delivered
);

CREATE TABLE IF NOT EXISTS sprint_leaves (
    id         TEXT PRIMARY KEY,
    sprint_id  TEXT NOT NULL REFERENCES sprints(id) ON DELETE CASCADE,
    member_id  TEXT NOT NULL REFERENCES team_members(id) ON DELETE CASCADE,
    leaves     REAL NOT NULL DEFAULT 0,
    UNIQUE(sprint_id, member_id)
);

CREATE TABLE IF NOT EXISTS presentations (
    id          TEXT PRIMARY KEY,
    team_id     TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    type        TEXT NOT NULL, -- intro | retro
    template_id TEXT NOT NULL DEFAULT 'default', -- default | minimalist
    title       TEXT NOT NULL,
    status      TEXT NOT NULL DEFAULT 'draft', -- draft | published
    sprint_name TEXT NOT NULL DEFAULT '',
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Stores the full JSON blob of presentation content
CREATE TABLE IF NOT EXISTS presentation_data (
    id              TEXT PRIMARY KEY,
    presentation_id TEXT NOT NULL REFERENCES presentations(id) ON DELETE CASCADE UNIQUE,
    content         TEXT NOT NULL DEFAULT '{}', -- JSON
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS users (
    id            TEXT PRIMARY KEY,
    username      TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role          TEXT NOT NULL DEFAULT 'user', -- admin | user
    email         TEXT NOT NULL DEFAULT '',
    jira_account_id TEXT NOT NULL DEFAULT '',
    created_at    DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- NOTE: idx_users_email and idx_users_jira_account_id are created by Migration 11,
-- not here, so opening a pre-existing database without those columns does not fail.

CREATE TABLE IF NOT EXISTS team_admins (
    team_id TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    PRIMARY KEY (team_id, user_id)
);

CREATE TABLE IF NOT EXISTS sessions (
    id         TEXT PRIMARY KEY,
    user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at DATETIME NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS team_mates (
    id              TEXT PRIMARY KEY,
    team_id         TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    user_id         TEXT REFERENCES users(id) ON DELETE SET NULL,
    name            TEXT NOT NULL,
    email           TEXT NOT NULL DEFAULT '',
    jira_account_id TEXT NOT NULL DEFAULT '',
    role            TEXT NOT NULL DEFAULT '',
    avatar_url      TEXT NOT NULL DEFAULT '',
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(team_id, name)
);

CREATE INDEX IF NOT EXISTS idx_team_mates_team_id ON team_mates(team_id);
CREATE INDEX IF NOT EXISTS idx_team_mates_user_id ON team_mates(user_id);
CREATE INDEX IF NOT EXISTS idx_team_mates_email ON team_mates(email);

-- NOTE: team_id indexes are created by Migration 7 (migratePlansToTeams), not here,
-- so that opening a pre-rename database (with plan_id columns) does not fail.
CREATE INDEX IF NOT EXISTS idx_team_members_capacity_plan_id ON team_members(capacity_plan_id);
CREATE INDEX IF NOT EXISTS idx_sprints_capacity_plan_id ON sprints(capacity_plan_id);
CREATE INDEX IF NOT EXISTS idx_sprint_leaves_sprint_id ON sprint_leaves(sprint_id);

CREATE TABLE IF NOT EXISTS jira_snapshot_refresh_logs (
    id                  TEXT PRIMARY KEY,
    snapshot_id         TEXT NOT NULL REFERENCES jira_snapshots(id) ON DELETE CASCADE,
    refreshed_at        DATETIME DEFAULT CURRENT_TIMESTAMP,
    prev_story_points   REAL NOT NULL,
    new_story_points    REAL NOT NULL,
    prev_hours_logged   REAL NOT NULL,
    new_hours_logged    REAL NOT NULL,
    prev_worklogs_count INTEGER NOT NULL,
    new_worklogs_count  INTEGER NOT NULL,
    prev_issues_count   INTEGER NOT NULL,
    new_issues_count    INTEGER NOT NULL,
    user_deltas         TEXT NOT NULL DEFAULT '[]',
    user_deltas_all     TEXT NOT NULL DEFAULT '[]',
    zero_log_members    TEXT NOT NULL DEFAULT '[]'
);

CREATE INDEX IF NOT EXISTS idx_jira_snapshot_refresh_logs_snapshot_id ON jira_snapshot_refresh_logs(snapshot_id);
 
CREATE TABLE IF NOT EXISTS jira_auto_refresh_audits (
    id                  TEXT PRIMARY KEY,
    snapshot_id         TEXT NOT NULL REFERENCES jira_snapshots(id) ON DELETE CASCADE,
    team_id             TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    triggered_at        DATETIME DEFAULT CURRENT_TIMESTAMP,
    trigger_type        TEXT NOT NULL DEFAULT 'scheduled', -- 'scheduled' | 'manual' | 'disabled'
    status              TEXT NOT NULL, -- 'success' | 'failed' | 'skipped'
    message             TEXT NOT NULL DEFAULT '',
    prev_story_points   REAL NOT NULL DEFAULT 0,
    new_story_points    REAL NOT NULL DEFAULT 0,
    prev_hours_logged   REAL NOT NULL DEFAULT 0,
    new_hours_logged    REAL NOT NULL DEFAULT 0,
    prev_issues_count   INTEGER NOT NULL DEFAULT 0,
    new_issues_count    INTEGER NOT NULL DEFAULT 0,
    duration_ms         INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_jira_auto_refresh_audits_snapshot_id ON jira_auto_refresh_audits(snapshot_id);
CREATE INDEX IF NOT EXISTS idx_jira_auto_refresh_audits_team_id ON jira_auto_refresh_audits(team_id);
CREATE INDEX IF NOT EXISTS idx_jira_auto_refresh_audits_triggered_at ON jira_auto_refresh_audits(triggered_at);


-- Issues picked for a demo. Kept apart from jira_snapshots.data so a refresh never touches them.
CREATE TABLE IF NOT EXISTS snapshot_demos (
    snapshot_id  TEXT NOT NULL REFERENCES jira_snapshots(id) ON DELETE CASCADE,
    issue_key    TEXT NOT NULL,
    summary      TEXT NOT NULL DEFAULT '', -- shown if the issue later drops out of the snapshot
    scheduled_at TEXT NOT NULL DEFAULT '', -- YYYY-MM-DDTHH:MM wall-clock time, '' = unscheduled
    PRIMARY KEY (snapshot_id, issue_key)
);

-- Saved user journeys: a stored snapshot of one person's work between two dates.
-- mate_id and subject_user_id are deliberately not foreign keys: a journey outlives both.
CREATE TABLE IF NOT EXISTS user_journeys (
    id              TEXT PRIMARY KEY,
    team_id         TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    name            TEXT NOT NULL,
    mate_id         TEXT NOT NULL,            -- team mate the journey is about
    subject_user_id TEXT NOT NULL DEFAULT '', -- their login at the time, if linked
    subject_name    TEXT NOT NULL,
    account_id      TEXT NOT NULL,            -- Jira account, reused on refresh
    start_date      TEXT NOT NULL,            -- YYYY-MM-DD
    end_date        TEXT NOT NULL,            -- YYYY-MM-DD
    data            TEXT NOT NULL DEFAULT '{}', -- JSON blob
    created_by      TEXT NOT NULL,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    refreshed_at    DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_user_journeys_team_id ON user_journeys(team_id);

-- Work items the person who saved a journey marked as worth attention. Kept apart
-- from the journey's data so that they survive a refresh from Jira.
CREATE TABLE IF NOT EXISTS user_journey_highlights (
    journey_id TEXT NOT NULL REFERENCES user_journeys(id) ON DELETE CASCADE,
    issue_key  TEXT NOT NULL,
    note       TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (journey_id, issue_key)
);
