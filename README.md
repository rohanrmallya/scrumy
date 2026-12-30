# Scrumy

Scrumy helps a scrum team plan how much work fits in a sprint, then shows what happened to it. You enter people, sprints and leave to get a story point target. Scrumy reads issues and worklogs from Jira to report on the sprint, and turns the numbers into slides for the kickoff and retro.

It is one Go binary with the web app built in and a SQLite file for storage.

![A team page listing its capacity plans, presentations and Jira snapshots](docs/images/team-overview.png)

- [Try it with demo data](#try-it-with-demo-data)
- [Features](#features)
- [Run it for your team](#run-it-for-your-team)
- [Developer guide](docs/development.md)

## Try it with demo data

You need Go 1.26+, Node.js 22.12+, a C compiler and the `sqlite3` command line tool.

```bash
(cd web && npm ci)
make build
SCRUMY_DB=demo.db ./scrumy
```

In a second terminal, fill the database:

```bash
SCRUMY_DB=demo.db ./bootstrap-test-data.sh
```

Open <http://localhost:8080> and log in as `root` with password `root`. Every screenshot below comes from this data.

The demo team uses a fake Jira, so nothing leaves your machine. Pressing **Refresh** on a snapshot works, but replaces its seeded issues with the three in `jira_mock.json`. Run the seed script again to get them back.

## Features

### Capacity plans

A capacity plan works out how many story points a team can take on in each sprint.

![A capacity plan with people, sprint leave, velocity settings and a summary table](docs/images/capacity-plan.png)

Add people with the share of their time the team gets, add sprints, and enter each person's days off. The summary updates as you edit:

| Column | How it is calculated | Sprint 25 above |
|---|---|---|
| Gross days | weekdays in the sprint × total utilization | 9 × 4.9 = 44.1 |
| Leaves | each person's days off × their utilization | 5.2 |
| Net days | gross − leaves | 38.9 |
| Loaded days | net × loading factor, which leaves room for meetings | 38.9 × 80% = 31.12 |
| Target SP | loaded days × productive hours per day ÷ hours per story point | 31.12 × 6 ÷ 6 = 31.12 |
| Thin, Stretch | 75% and 125% of the target | 23.34, 38.9 |

Weekdays are Monday to Friday. Public holidays are not known to Scrumy, so enter them as leave.

### Planning forecast

Link a sprint to a snapshot and Scrumy compares what you planned with what was delivered.

![The planning forecast with velocity, a planned against delivered chart and a table of sprints](docs/images/forecast.png)

In a capacity plan, a new sprint gets a snapshot with the same name and dates, refreshed daily at 23:00, unless you untick the box. For sprints you already have, use **Create missing snapshots**, or open a sprint to create one or link an existing one. You can also link from a snapshot's page. Creating snapshots needs the [Jira connection](#jira-connection).

The capacity plan then comments on the sprint being planned, for example "Your target is 31, but you averaged 26 over the last three sprints". **Planning forecast** on the team page shows the velocity trend and, for each sprint:

| Figure | What it counts |
|---|---|
| Planned | the sprint's target in the capacity plan, as the plan stands now |
| Delivered | points on issues that reached Done between the sprint's dates |
| Unplanned | delivered points and logged hours on issues labelled unplanned |

Velocity is the average delivered by the last three finished sprints, across all the team's plans. A sprint counts only if its snapshot was fetched on or after its last day.

A snapshot holds only issues that changed status category or had time logged, so work that nobody touched is not in it. Delivered can differ from a snapshot's **Points done**, which also counts issues finished outside the dates.

### Jira connection

Each team has its own connection, under **Settings** on the team page.

![Jira connection settings: URL, email, API token, base JQL and story points field](docs/images/jira-settings.png)

Enter your Jira Cloud URL, an account email and an [API token](https://id.atlassian.com/manage-profile/security/api-tokens). The base JQL says which issues belong to the team, for example `project = PHX AND issuetype in (Story, Bug, Task)`. Leave out dates and `ORDER BY`: Scrumy adds each snapshot's dates itself. **How to write this** opens a guide with more examples.

The story points field is detected by name if you leave it blank.

### Snapshots

A snapshot is a saved copy of the team's Jira issues and worklogs for a date range, usually one sprint. It picks up issues that changed status category or had time logged between the two dates.

![A snapshot overview with totals, planned and unplanned work, and hours by person](docs/images/snapshot-overview.png)

The overview shows points finished and in progress, hours logged, and hours per point. Open a person to see which issues their time went to. The small green number is what the latest refresh added.

Only time logged inside the date range counts, unless you tick **Include all worklogs**. Team mates with no hours are listed in a warning, as are those who added no time between the last two refreshes, and people who logged time but aren't on the team can be added from here. **Export CSV** downloads one row per person and issue.

#### Planned and unplanned work

Every issue starts as planned. On the **Issues** tab, a team admin can click the label to mark one as unplanned, such as a hotfix. The overview then splits hours and points between the two. The label survives later refreshes.

![The Issues tab with planned and unplanned labels and demo buttons](docs/images/snapshot-issues.png)

#### Demos

Press **Demo** on an issue to put it on the list for the sprint demo, then give it a time on the **Demos** tab. **Copy schedule** copies the running order as text to paste into chat or an invite.

![The Demos tab with a time for each issue and the resulting schedule](docs/images/snapshot-demos.png)

#### Refresh history

Each refresh records what changed since the one before. Select a refresh to see who added hours, or **See changes by ticket** for the detail.

![Refresh history with a chart of hours, a table of refreshes and changes by person](docs/images/snapshot-history.png)

#### Daily refresh

<img src="docs/images/daily-refresh.png" width="460" alt="Daily refresh settings with a checkbox and a time">

A snapshot can refresh itself once a day at a time you choose. It runs only between the snapshot's start and end dates. The **Auto-Refresh Jobs** and **Refresh Log** tabs on the team's snapshots page show upcoming runs and past results.

### Presentations

Scrumy builds two kinds of slide deck:

- **Intro**, for the sprint kickoff: contributors, last sprint's numbers, learnings, changes, and a slide for each epic.
- **Retro**, for the end of the sprint: contributors, the sprint's numbers, and feedback.

![The presentation editor with contributors and sprint data](docs/images/presentation-editor.png)

You fill in a form and the template lays out the slides. **Import from snapshots** fills in points, hours and hours per point, plus planned capacity if the snapshots are linked to sprints. **Add from snapshots** lists everyone who logged time. Epics are not in Jira snapshots, so enter those yourself.

Publish the deck to present it. Move with the arrow keys and press Escape to leave. On a retro's feedback slide you can add items while the team talks.

There are three templates:

| Default | Minimalist | Fire |
|---|---|---|
| ![Metrics slide in the Default template](docs/images/slide-default.png) | ![Metrics slide in the Minimalist template](docs/images/slide-minimalist.png) | ![Metrics slide in the Fire template](docs/images/slide-fire.png) |

### Team mates

Team mates are the people whose Jira work you want to follow.

![The Team Mates tab with email, role, linked Scrumy user and Jira ID](docs/images/team-mates.png)

If you give an email but no Jira account ID, Scrumy tries to look the ID up in Jira when you save. An email that matches a Scrumy account links the two, which lets that person see their own user journey.

### User journeys

A user journey lists what one person worked on between two dates, up to a year apart. It is useful for a review or a self-assessment.

![A user journey summarised by work item type, with hours, owned, logged and done counts](docs/images/user-journey.png)

It includes issues they logged time on and issues assigned to them that were completed in the period, from any project the team's Jira account can read. You can save a journey, refresh it later, or export it as CSV.

**Summary by type** shows hours logged and the number of items owned, logged on and done for each Jira issue type. **Work items** lists them by month. You can filter both by activity, status, type and hours.

Whoever saved a journey can highlight work items in it and add a short note to each. Everyone who can see the journey can filter on **Highlighted only**. Highlights are kept when the journey is refreshed.

![Work items grouped by month, with two highlighted and annotated](docs/images/user-journey-items.png)

People can generate their own journey. Team admins can generate one for anyone on the team. A saved journey is visible only to its subject and to team admins.

### Users and permissions

| | Can do |
|---|---|
| Anyone who can reach the server | View teams, plans, snapshots and presentations, add retro feedback, and register an account |
| Logged-in user | Create teams, and generate their own user journey |
| Team admin | Change everything in their team, including the Jira connection |
| Super admin | Everything above for every team, plus the admin console |

Whoever creates a team is its first admin, and can add others in the team's settings.

> [!WARNING]
> Viewing does not require a login. That includes names, logged hours, and the Jira URL, email and JQL of each team, though never the API token. Keep Scrumy on a private network or behind a proxy that checks who is visiting.

![The admin console with a form to add users and a table of existing ones](docs/images/admin-console.png)

In the admin console, super admins manage accounts and reset passwords, refresh every snapshot at once, make someone an admin of every team, and check daily refreshes across teams. Any user with the **Admin** role is a super admin.

## Run it for your team

Build the binary as in [the demo](#try-it-with-demo-data), then start it with your own super admin:

```bash
SCRUMY_SUPERADMIN=jane SCRUMY_SUPERADMIN_PASSWORD='choose-a-password' ./scrumy
```

| Variable | Default | |
|---|---|---|
| `PORT` | `8080` | Port to listen on |
| `SCRUMY_DB` | `scrumy.db` | Path to the SQLite file, created if missing |
| `SCRUMY_SUPERADMIN` | `root` | Super admin username |
| `SCRUMY_SUPERADMIN_PASSWORD` | `root` | Password used when that account is first created |

If the super admin username already exists, the account keeps its password and becomes an admin. Changing the password variable later has no effect, so change the password from the user menu instead.

The binary needs no other files. To back up, copy the database with `sqlite3 scrumy.db ".backup backup.db"`, which is safe while the server is running. The database holds Jira API tokens in plain text, so protect the file and its backups.

### Docker

```bash
docker build -t scrumy .
mkdir -p data
docker run -p 8080:8080 \
  -v "$PWD/data:/data" -e SCRUMY_DB=/data/scrumy.db \
  -e SCRUMY_SUPERADMIN=jane -e SCRUMY_SUPERADMIN_PASSWORD='choose-a-password' \
  scrumy
```

Without the volume, the data is lost when the container is removed. The container runs as a non-root user, so on Linux you may need to make `data` writable for it.

## Contributing

The [developer guide](docs/development.md) covers local setup, how the code is laid out, and tests.
