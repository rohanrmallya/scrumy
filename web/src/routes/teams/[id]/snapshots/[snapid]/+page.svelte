<script lang="ts">
  import Alert from '$lib/components/Alert.svelte';
  import Avatar from '$lib/components/Avatar.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import Modal from '$lib/components/Modal.svelte';
  import SearchInput from '$lib/components/SearchInput.svelte';
  import { localScheduleTime, scheduleFields, timezoneLabel } from '$lib/schedule';
  import { page } from '$app/stores';
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { api, type JiraSnapshot, type Team, type TeamMate, type JiraUserRefreshDelta, type JiraLeaderboardEntry, type SnapshotDemo } from '$lib/api';
  import SnapshotDemos from '$lib/components/SnapshotDemos.svelte';
  import SnapshotSprints from '$lib/components/SnapshotSprints.svelte';
  import { sprintFigures } from '$lib/forecast';
  import { deltaClass, signed } from '$lib/format';

  const teamID = $derived($page.params.id as string);
  const snapshotID = $derived($page.params.snapid as string);

  let team = $state<Team | null>(null);
  let snapshot = $state<JiraSnapshot | null>(null);
  let teamMates = $state<TeamMate[]>([]);
  let demos = $state<SnapshotDemo[]>([]);
  let togglingDemoKey = $state('');
  const demoKeys = $derived(new Set(demos.map((d) => d.issue_key)));
  let loading = $state(true);
  let error = $state('');

  let leaderboardSearchQuery = $state('');
  let expandedDevelopers = $state<Record<string, boolean>>({});
  let refreshing = $state(false);
  let deleting = $state(false);

  let addingMateName = $state<string | null>(null);
  let bulkAddingAll = $state(false);
  let mateActionNotice = $state('');
  let mateActionError = $state('');

  let showAllWorklogs = $state(false);
  let expandedRefreshContributors = $state<Record<string, boolean>>({});
  let selectedHistoryId = $state<string>('');

  function formatHistoryDateTime(utcString: string) {
    if (!utcString) return '—';
    try {
      const d = new Date(utcString);
      if (isNaN(d.getTime())) return utcString;
      const day = String(d.getDate()).padStart(2, '0');
      const mon = d.toLocaleString('en-GB', { month: 'short' });
      const year = d.getFullYear();
      const hh = String(d.getHours()).padStart(2, '0');
      const mm = String(d.getMinutes()).padStart(2, '0');
      return `${day} ${mon} ${year}, ${hh}:${mm}`;
    } catch {
      return utcString;
    }
  }


  function formatSprintRange(start: string, end: string) {
    try {
      const fmt = (s: string) => {
        const d = new Date(s);
        if (isNaN(d.getTime())) return s;
        return `${String(d.getDate()).padStart(2, '0')} ${d.toLocaleString('en-GB', { month: 'short' })} ${d.getFullYear()}`;
      };
      return `${fmt(start)} – ${fmt(end)}`;
    } catch {
      return `${start} – ${end}`;
    }
  }

  async function copyJql(text: string) {
    try {
      await navigator.clipboard.writeText(text);
    } catch { /* noop */ }
  }

  const historyDesc = $derived((snapshot?.refresh_history || []).slice());
  const historyAsc = $derived(
    (snapshot?.refresh_history || []).slice().sort(
      (a, b) => new Date(a.refreshed_at).getTime() - new Date(b.refreshed_at).getTime()
    )
  );

  const selectedHistory = $derived.by(() => {
    const list = snapshot?.refresh_history || [];
    if (list.length === 0) return null;
    if (selectedHistoryId) {
      const found = list.find((r) => r.id === selectedHistoryId);
      if (found) return found;
    }
    return list[0];
  });

  const selectedHistoryPrev = $derived.by(() => {
    const list = historyAsc;
    if (!selectedHistory || list.length === 0) return null;
    const idx = list.findIndex((r) => r.id === selectedHistory.id);
    if (idx > 0) return list[idx - 1];
    return null;
  });

  const selectedDeltas = $derived.by(() => {
    if (!selectedHistory) return [];
    const hasAll = !!snapshot?.data?.totals_all && !!snapshot?.data?.leaderboard_all;
    const activeShowAll = showAllWorklogs && hasAll;
    const base =
      activeShowAll && selectedHistory.user_deltas_all
        ? selectedHistory.user_deltas_all
        : selectedHistory.user_deltas || [];
    return [...base]
      .filter((d) => d.hours_delta !== 0)
      .sort((a, b) => b.hours_delta - a.hours_delta);
  });

  // One column per calendar day across the sprint, so the chart stays the same
  // size however often the snapshot is refreshed.
  let chartWidth = $state(0);
  let hoverDay = $state<number | null>(null);

  const dayKey = (d: Date) => d.toLocaleDateString('en-CA');
  const shortDay = (key: string) =>
    new Date(`${key}T00:00`).toLocaleDateString('en-GB', { day: 'numeric', month: 'short' });

  // Four equal steps of a round size: 1, 2, 5, 10, 20, 50 …
  function niceMax(value: number, steps: number) {
    const rough = Math.max(1, value) / steps;
    const mag = 10 ** Math.floor(Math.log10(rough));
    return steps * mag * ([1, 2, 5, 10].find((m) => m * mag >= rough) ?? 10);
  }

  const historyChart = $derived.by(() => {
    const byDay = new Map<string, { total: number; added: number; ids: string[] }>();
    for (const log of historyAsc) {
      const at = new Date(log.refreshed_at);
      if (isNaN(at.getTime())) continue; // a bad date would never end the day loop below
      const key = dayKey(at);
      const day = byDay.get(key) ?? { total: 0, added: 0, ids: [] };
      day.total = log.new_hours_logged || 0;
      day.added += (log.new_hours_logged || 0) - (log.prev_hours_logged || 0);
      day.ids.push(log.id);
      byDay.set(key, day);
    }

    const keys = [...byDay.keys()];
    const first = [snapshot?.start_date?.slice(0, 10), keys[0]].filter(Boolean).sort()[0]!;
    const last = [snapshot?.end_date?.slice(0, 10), keys.at(-1)].filter(Boolean).sort().at(-1)!;
    const dates: string[] = [];
    for (const d = new Date(`${first}T00:00`); dayKey(d) <= last && dates.length < 400; d.setDate(d.getDate() + 1)) dates.push(dayKey(d));

    const W = chartWidth || 640;
    const L = 36, R = 8;
    const TOP = 10, TOTAL_H = 130;            // running total
    const ADD_TOP = 182, ADD_H = 70;          // added per day
    const H = ADD_TOP + ADD_H + 24;
    const slot = (W - L - R) / Math.max(1, dates.length);

    const values = [...byDay.values()];
    const maxTotal = niceMax(Math.max(0, ...values.map((v) => v.total)) * 1.05, 4);
    const maxAdd = niceMax(Math.max(0, ...values.map((v) => Math.abs(v.added))), 2);
    // Removed worklogs make a day negative; only then make room below zero.
    const hasNegative = values.some((v) => v.added < -0.001);
    const zeroY = ADD_TOP + (hasNegative ? ADD_H / 2 : ADD_H);
    const addScale = (hasNegative ? ADD_H / 2 : ADD_H) / maxAdd;

    const days = dates.map((key, i) => {
      const hit = byDay.get(key);
      const x = L + slot * i + slot / 2;
      const barH = hit && Math.abs(hit.added) > 0.001 ? Math.max(2, Math.abs(hit.added) * addScale) : 0;
      return {
        key, x, hit, barH,
        barY: hit && hit.added < 0 ? zeroY : zeroY - barH,
        y: hit ? TOP + TOTAL_H - (Math.max(0, hit.total) / maxTotal) * TOTAL_H : 0,
      };
    });
    const pts = days.filter((d) => d.hit);
    const line = pts.map((p) => `${p.x},${p.y}`).join(' ');
    const base = TOP + TOTAL_H;
    const area = pts.length ? `${pts[0].x},${base} ${line} ${pts.at(-1)!.x},${base}` : '';

    const totalGrid = [0, 1, 2, 3, 4].map((g) => ({ y: base - (TOTAL_H * g) / 4, label: (maxTotal * g) / 4 }));
    const addGrid = (hasNegative ? [-maxAdd, 0, maxAdd] : [0, maxAdd / 2, maxAdd]).map((v) => ({ y: zeroY - v * addScale, label: v }));

    // Weekly date labels, thinned on narrow screens or long ranges.
    const every = 7 * Math.max(1, Math.ceil(52 / (slot * 7)));
    const ticks = days.filter((_, i) => i % every === 0);

    return { W, H, L, R, TOP, ADD_TOP, ADD_H, slot, days, pts, line, area, totalGrid, addGrid, ticks };
  });

  // The day the readout describes: hovered, otherwise the selected refresh's.
  const activeDay = $derived.by(() => {
    if (hoverDay !== null && historyChart.days[hoverDay]?.hit) return historyChart.days[hoverDay];
    return historyChart.days.find((d) => d.hit?.ids.includes(selectedHistory?.id ?? ''));
  });

  // Contributor Refresh Breakdown Modal State
  let showRefreshBreakdownModal = $state(false);
  let selectedRefreshLogId = $state<string>('');
  let modalSearchQuery = $state('');
  let modalOnlyChanges = $state(false);
  let modalExpandedAuthor = $state('');
  let modalSortBy = $state<'delta' | 'hours' | 'name'>('delta');

  let editAutoRefreshEnabled = $state(false);
  let editAutoRefreshTime = $state('09:00');
  let savingAutoRefresh = $state(false);
  let runningAutoRefreshNow = $state(false);
  let autoRefreshNotice = $state('');
  let autoRefreshError = $state('');
  let showAutoRefreshModal = $state(false);

  const snapshotActiveStatus = $derived.by(() => {
    if (!snapshot) return 'unknown';
    const today = new Date().toLocaleDateString('en-CA'); // local YYYY-MM-DD
    if (today < snapshot.start_date) return 'upcoming';
    if (today > snapshot.end_date) return 'expired';
    return 'active';
  });

  async function loadData() {
    loading = true;
    error = '';
    try {
      const [p, s, tm, dm] = await Promise.all([
        api.teams.get(teamID),
        api.jira.getSnapshot(teamID, snapshotID),
        api.teams.mates.list(teamID).catch(() => []),
        api.jira.listDemos(teamID, snapshotID)
      ]);
      demos = dm;
      team = p;
      snapshot = s;
      teamMates = tm || [];
      if (s) {
        showAllWorklogs = s.all_worklogs;
        editSnapshotName = s.name;
        editSnapshotStart = s.start_date;
        editSnapshotEnd = s.end_date;
        editAutoRefreshEnabled = !!s.auto_refresh_enabled;
        editAutoRefreshTime = localScheduleTime(s);
      }
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  }

  onMount(loadData);

  function formatDateTime(utcString: string) {
    if (!utcString) return '—';
    try {
      const date = new Date(utcString);
      if (isNaN(date.getTime())) return utcString;
      return date.toLocaleString(undefined, {
        month: 'short',
        day: 'numeric',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit'
      });
    } catch {
      return utcString;
    }
  }

  let doneIssuesOnly = $state(false);
  let activityFilter = $state<'all' | 'planned' | 'unplanned'>('all');
  let togglingIssueKey = $state<string>('');

  let activeTab = $state<'overview' | 'issues' | 'demos' | 'history' | 'settings'>('overview');
  let issueSearchQuery = $state('');
  let issueClassificationFilter = $state<'all' | 'planned' | 'unplanned'>('all');

  // Lookup map for issues by key
  const issueMap = $derived.by(() => {
    const map: Record<string, any> = {};
    if (snapshot?.data?.issues) {
      for (const issue of snapshot.data.issues) {
        map[issue.key] = issue;
      }
    }
    return map;
  });

  const filteredIssues = $derived.by(() => {
    const issues = snapshot?.data?.issues || [];
    return issues.filter((issue) => {
      if (issueClassificationFilter === 'planned' && issue.is_unplanned) return false;
      if (issueClassificationFilter === 'unplanned' && !issue.is_unplanned) return false;
      if (issueSearchQuery.trim()) {
        const q = issueSearchQuery.trim().toLowerCase();
        const hay = `${issue.key} ${issue.summary || ''} ${issue.status || ''}`.toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });
  });

  // Planned vs Unplanned Summary Metrics
  const plannedStats = $derived.by(() => {
    if (!snapshot?.data?.issues) {
      return {
        plannedHours: 0,
        unplannedHours: 0,
        plannedSP: 0,
        unplannedSP: 0,
        plannedPct: 100,
        unplannedPct: 0,
        plannedCount: 0,
        unplannedCount: 0,
        totalHours: 0,
      };
    }

    const issues = snapshot.data.issues;
    let plannedHours = 0;
    let unplannedHours = 0;
    let plannedSP = 0;
    let unplannedSP = 0;
    let plannedCount = 0;
    let unplannedCount = 0;

    for (const issue of issues) {
      const isUnplanned = !!issue.is_unplanned;
      const hours = showAllWorklogs && issue.time_spent_hours_all !== undefined 
        ? (issue.time_spent_hours_all || 0) 
        : (issue.time_spent_hours || 0);
      
      const isDone = (issue.status_category_key === 'done' || issue.status?.toLowerCase() === 'done');
      const sp = isDone ? (issue.story_points || 0) : 0;

      if (isUnplanned) {
        unplannedHours += hours;
        unplannedSP += sp;
        unplannedCount++;
      } else {
        plannedHours += hours;
        plannedSP += sp;
        plannedCount++;
      }
    }

    const totalHours = plannedHours + unplannedHours;
    const plannedPct = totalHours > 0 ? (plannedHours / totalHours) * 100 : 100;
    const unplannedPct = totalHours > 0 ? (unplannedHours / totalHours) * 100 : 0;

    return {
      plannedHours: Math.round(plannedHours * 100) / 100,
      unplannedHours: Math.round(unplannedHours * 100) / 100,
      plannedSP: Math.round(plannedSP * 10) / 10,
      unplannedSP: Math.round(unplannedSP * 10) / 10,
      plannedPct: Math.round(plannedPct),
      unplannedPct: Math.round(unplannedPct),
      plannedCount,
      unplannedCount,
      totalHours: Math.round(totalHours * 100) / 100,
    };
  });

  async function toggleIssuePlanned(issueKey: string, currentUnplanned: boolean) {
    if (!snapshot) return;
    const targetVal = !currentUnplanned;

    // Optimistic local update
    if (snapshot.data?.issues) {
      snapshot.data.issues = snapshot.data.issues.map(iss => 
        iss.key === issueKey ? { ...iss, is_unplanned: targetVal } : iss
      );
    }
    togglingIssueKey = issueKey;
    try {
      const updated = await api.jira.toggleIssuePlanned(teamID, snapshotID, issueKey, targetVal);
      snapshot = updated;
    } catch (e: any) {
      alert(`Failed to update issue: ${e.message}`);
      if (snapshot.data?.issues) {
        snapshot.data.issues = snapshot.data.issues.map(iss => 
          iss.key === issueKey ? { ...iss, is_unplanned: currentUnplanned } : iss
        );
      }
    } finally {
      togglingIssueKey = '';
    }
  }

  async function toggleDemo(issueKey: string) {
    const marked = demoKeys.has(issueKey);
    const scheduled = demos.find((d) => d.issue_key === issueKey)?.scheduled_at;
    if (scheduled && !confirm(`Remove ${issueKey} from demos? Its scheduled time will be lost.`)) return;
    togglingDemoKey = issueKey;
    try {
      demos = marked
        ? await api.jira.deleteDemo(teamID, snapshotID, issueKey)
        : await api.jira.saveDemo(teamID, snapshotID, issueKey);
    } catch (e: any) {
      alert(`Failed to update demo: ${e.message}`);
    } finally {
      togglingDemoKey = '';
    }
  }

  // Derived filtered snapshot totals and leaderboard based on whether we only want worklog data of done tasks
  const computedData = $derived.by(() => {
    if (!snapshot || !snapshot.data) return {
      leaderboard: [],
      totalHoursLogged: 0,
      totalWorkLogs: 0,
      avgHoursPerSP: 0
    };

    const issues = snapshot.data.issues || [];
    
    // Choose correct source of totals & leaderboard based on showAllWorklogs toggle
    // Support fallback to window metrics if totals_all or leaderboard_all is missing (for older snapshots)
    const hasAllMetrics = !!snapshot.data.totals_all && !!snapshot.data.leaderboard_all;
    const activeShowAll = showAllWorklogs && hasAllMetrics;

    const baseLeaderboard = activeShowAll 
      ? (snapshot.data.leaderboard_all || []) 
      : (snapshot.data.leaderboard || []);
      
    const baseTotals = activeShowAll 
      ? (snapshot.data.totals_all || snapshot.data.totals) 
      : snapshot.data.totals;

    // Create lookup map for issue category/status & unplanned flag
    const doneStatusMap: Record<string, boolean> = {};
    const unplannedStatusMap: Record<string, boolean> = {};
    for (const issue of issues) {
      const isDone = (issue.status_category_key === 'done' || 
                      issue.status?.toLowerCase() === 'done');
      doneStatusMap[issue.key] = isDone;
      unplannedStatusMap[issue.key] = !!issue.is_unplanned;
    }

    let filteredSP = 0;
    for (const issue of issues) {
      const isDone = (issue.status_category_key === 'done' || issue.status?.toLowerCase() === 'done');
      if (!isDone) continue;
      const isUnplanned = !!issue.is_unplanned;
      if (activityFilter === 'planned' && isUnplanned) continue;
      if (activityFilter === 'unplanned' && !isUnplanned) continue;
      filteredSP += (issue.story_points || 0);
    }

    // Filtered leaderboard
    let totalHoursLogged = 0;
    let totalWorkLogs = 0;
    const newLeaderboard = baseLeaderboard.map(entry => {
      const allEntryWorklogs = entry.worklogs || [];

      // Calculate developer's planned vs unplanned hours
      let devPlannedHours = 0;
      let devUnplannedHours = 0;
      for (const wl of allEntryWorklogs) {
        if (doneIssuesOnly && !doneStatusMap[wl.issue_key]) continue;
        if (unplannedStatusMap[wl.issue_key]) {
          devUnplannedHours += wl.hours_logged;
        } else {
          devPlannedHours += wl.hours_logged;
        }
      }

      // Filter worklogs by active filter
      const filteredWorklogs = allEntryWorklogs.filter(wl => {
        if (doneIssuesOnly && !doneStatusMap[wl.issue_key]) return false;
        if (activityFilter === 'planned' && unplannedStatusMap[wl.issue_key]) return false;
        if (activityFilter === 'unplanned' && !unplannedStatusMap[wl.issue_key]) return false;
        return true;
      });

      const hoursLogged = filteredWorklogs.reduce((sum, wl) => sum + wl.hours_logged, 0);
      totalHoursLogged += hoursLogged;
      totalWorkLogs += filteredWorklogs.length;

      const devTotalHours = devPlannedHours + devUnplannedHours;
      const devPlannedPct = devTotalHours > 0 ? Math.round((devPlannedHours / devTotalHours) * 100) : 100;
      const devUnplannedPct = devTotalHours > 0 ? Math.round((devUnplannedHours / devTotalHours) * 100) : 0;

      return {
        ...entry,
        hours_logged: hoursLogged,
        worklogs: filteredWorklogs,
        planned_hours: Math.round(devPlannedHours * 100) / 100,
        unplanned_hours: Math.round(devUnplannedHours * 100) / 100,
        planned_pct: devPlannedPct,
        unplanned_pct: devUnplannedPct,
      };
    }).filter(entry => entry.hours_logged > 0);

    // Re-calculate percentages
    for (const entry of newLeaderboard) {
      entry.percentage = totalHoursLogged > 0 ? (entry.hours_logged / totalHoursLogged) * 100 : 0;
    }

    // Sort leaderboard descending by hours
    newLeaderboard.sort((a, b) => b.hours_logged - a.hours_logged);

    // Re-calculate average hours per SP
    const targetSP = (activityFilter === 'all' && !doneIssuesOnly) ? baseTotals.total_story_points : filteredSP;
    const avgHoursPerSP = targetSP > 0 ? totalHoursLogged / targetSP : 0;

    return {
      leaderboard: newLeaderboard,
      totalHoursLogged: Math.round(totalHoursLogged * 100) / 100,
      totalWorkLogs,
      avgHoursPerSP: Math.round(avgHoursPerSP * 100) / 100,
    };
  });

  // Story points and logged hours for issues currently in Jira's "In Progress" status category.
  // Follows the planned/unplanned filter and the "Include all worklogs" toggle.
  const inProgressStats = $derived.by(() => {
    const useAll = showAllWorklogs && !!snapshot?.data?.totals_all;
    let sp = 0;
    let hours = 0;
    for (const issue of snapshot?.data?.issues || []) {
      if (issue.status_category_key !== 'indeterminate') continue;
      if (activityFilter === 'planned' && issue.is_unplanned) continue;
      if (activityFilter === 'unplanned' && !issue.is_unplanned) continue;
      sp += issue.story_points || 0;
      hours += (useAll ? issue.time_spent_hours_all : issue.time_spent_hours) || 0;
    }
    return {
      sp: Math.round(sp * 10) / 10,
      hoursPerSP: sp > 0 ? Math.round((hours / sp) * 100) / 100 : 0,
    };
  });

  const filteredLeaderboard = $derived(
    (computedData?.leaderboard || []).filter(entry =>
      entry.author_name.toLowerCase().includes(leaderboardSearchQuery.trim().toLowerCase())
    )
  );

  const latestRefresh = $derived(
    snapshot?.refresh_history && snapshot.refresh_history.length > 0
      ? snapshot.refresh_history[0]
      : null
  );

  const userDeltaMap = $derived.by(() => {
    const map: Record<string, JiraUserRefreshDelta> = {};
    if (!latestRefresh) return map;
    const hasAll = !!snapshot?.data?.totals_all && !!snapshot?.data?.leaderboard_all;
    const activeShowAll = showAllWorklogs && hasAll;
    const deltas = activeShowAll && latestRefresh.user_deltas_all
      ? latestRefresh.user_deltas_all
      : (latestRefresh.user_deltas || []);
    for (const d of deltas) {
      map[d.author_name] = d;
    }
    return map;
  });

  function findTeamMate(entry: { author_name: string; author_email?: string; author_account_id?: string }) {
    if (!teamMates.length) return null;
    return teamMates.find(m => {
      if (m.email && entry.author_email && m.email.toLowerCase().trim() === entry.author_email.toLowerCase().trim()) {
        return true;
      }
      if (m.jira_account_id && entry.author_account_id && m.jira_account_id === entry.author_account_id) {
        return true;
      }
      return m.name.toLowerCase().trim() === entry.author_name.toLowerCase().trim();
    }) || null;
  }

  const unaddedLeaderboardContributors = $derived.by(() => {
    const list = computedData?.leaderboard || [];
    const unadded: JiraLeaderboardEntry[] = [];
    const seen = new Set<string>();
    for (const entry of list) {
      if (!entry.author_name) continue;
      const mate = findTeamMate(entry);
      const key = (entry.author_email || entry.author_name).toLowerCase().trim();
      if (!mate && !seen.has(key)) {
        seen.add(key);
        unadded.push(entry);
      }
    }
    return unadded;
  });

  const zeroWorklogTeamMates = $derived.by(() => {
    if (!teamMates.length) return [];
    const lb = computedData?.leaderboard || [];
    return teamMates.filter(mate => {
      const entry = lb.find(e => {
        if (mate.email && e.author_email && mate.email.toLowerCase().trim() === e.author_email.toLowerCase().trim()) return true;
        if (mate.jira_account_id && e.author_account_id && mate.jira_account_id === e.author_account_id) return true;
        return mate.name.toLowerCase().trim() === e.author_name.toLowerCase().trim();
      });
      return !entry || (entry.hours_logged === 0);
    });
  });

  // The latest refresh is compared with the one before it, or with the snapshot's creation.
  const previousRefreshAt = $derived(
    snapshot?.refresh_history?.[1]?.refreshed_at || snapshot?.created_at || ''
  );

  // Team mates who added no time in the latest refresh. Those with nothing at all
  // are already listed by the period warning.
  const idleSinceRefreshTeamMates = $derived.by(() => {
    if (!latestRefresh) return [];
    const logged = Object.values(userDeltaMap)
      .filter(d => d.hours_delta > 0 || d.issue_deltas?.some(i => i.hours_delta > 0))
      .map(findTeamMate);
    return teamMates.filter(mate => !zeroWorklogTeamMates.includes(mate) && !logged.includes(mate));
  });

  async function addContributorToTeam(entry: JiraLeaderboardEntry) {
    addingMateName = entry.author_name;
    mateActionNotice = '';
    mateActionError = '';
    try {
      await api.teams.mates.add(teamID, {
        name: entry.author_name,
        email: entry.author_email || '',
        jira_account_id: entry.author_account_id || ''
      });
      teamMates = await api.teams.mates.list(teamID);
      mateActionNotice = `Added "${entry.author_name}" to team mates.`;
      setTimeout(() => { if (mateActionNotice.includes(entry.author_name)) mateActionNotice = ''; }, 4000);
    } catch (e: any) {
      mateActionError = `Failed to add "${entry.author_name}": ${e.message}`;
    } finally {
      addingMateName = null;
    }
  }

  async function addAllLeaderboardContributors() {
    if (!unaddedLeaderboardContributors.length) return;
    bulkAddingAll = true;
    mateActionNotice = '';
    mateActionError = '';
    try {
      const payload = unaddedLeaderboardContributors.map(e => ({
        name: e.author_name,
        email: e.author_email || '',
        jira_account_id: e.author_account_id || ''
      }));
      const added = await api.teams.mates.bulkAdd(teamID, payload);
      teamMates = await api.teams.mates.list(teamID);
      mateActionNotice = `Added ${added.added_count} to the team.`;
      setTimeout(() => { mateActionNotice = ''; }, 4000);
    } catch (e: any) {
      mateActionError = `Failed to add contributors: ${e.message}`;
    } finally {
      bulkAddingAll = false;
    }
  }

  function openRefreshBreakdown(logId?: string) {
    if (logId) {
      selectedRefreshLogId = logId;
    } else if (snapshot?.refresh_history && snapshot.refresh_history.length > 0) {
      selectedRefreshLogId = snapshot.refresh_history[0].id;
    }
    modalSearchQuery = '';
    modalOnlyChanges = false;
    modalExpandedAuthor = '';
    modalSortBy = 'delta';
    showRefreshBreakdownModal = true;
  }

  const selectedRefreshLog = $derived(
    (snapshot?.refresh_history || []).find(r => r.id === selectedRefreshLogId) || 
    (snapshot?.refresh_history?.[0] ?? null)
  );

  const selectedRefreshDeltas = $derived.by(() => {
    if (!selectedRefreshLog) return [];
    const hasAll = !!snapshot?.data?.totals_all && !!snapshot?.data?.leaderboard_all;
    const activeShowAll = showAllWorklogs && hasAll;
    const base = activeShowAll && selectedRefreshLog.user_deltas_all
      ? selectedRefreshLog.user_deltas_all
      : (selectedRefreshLog.user_deltas || []);
    
    let filtered = base.filter(d => {
      if (modalOnlyChanges && d.hours_delta === 0 && !d.issue_deltas?.length) return false;
      if (modalSearchQuery.trim()) {
        return d.author_name.toLowerCase().includes(modalSearchQuery.trim().toLowerCase());
      }
      return true;
    });

    return [...filtered].sort((a, b) => {
      if (modalSortBy === 'delta') {
        if (a.hours_delta !== b.hours_delta) return b.hours_delta - a.hours_delta;
        return b.new_hours_logged - a.new_hours_logged;
      } else if (modalSortBy === 'hours') {
        return b.new_hours_logged - a.new_hours_logged;
      } else {
        return a.author_name.localeCompare(b.author_name);
      }
    });
  });

  // Snapshot settings form state (Settings tab)
  let editSnapshotName = $state('');
  let editSnapshotStart = $state('');
  let editSnapshotEnd = $state('');
  let updatingSnapshot = $state(false);
  let editSnapshotError = $state('');
  let snapshotSaved = $state(false);

  function resetSnapshotForm() {
    if (!snapshot) return;
    editSnapshotName = snapshot.name;
    editSnapshotStart = snapshot.start_date;
    editSnapshotEnd = snapshot.end_date;
    editAutoRefreshEnabled = !!snapshot.auto_refresh_enabled;
    editAutoRefreshTime = localScheduleTime(snapshot);
    editSnapshotError = '';
    snapshotSaved = false;
    autoRefreshNotice = '';
    autoRefreshError = '';
  }

  async function saveEditedSnapshot() {
    if (!snapshot) return;
    if (!editSnapshotName.trim() || !editSnapshotStart || !editSnapshotEnd) {
      editSnapshotError = 'Name, start date, and end date are required';
      return;
    }
    updatingSnapshot = true;
    editSnapshotError = '';
    snapshotSaved = false;
    try {
      const updated = await api.jira.updateSnapshot(teamID, snapshot.id, {
        name: editSnapshotName.trim(),
        start_date: editSnapshotStart,
        end_date: editSnapshotEnd,
        auto_refresh_enabled: editAutoRefreshEnabled,
        ...scheduleFields(editAutoRefreshTime, snapshot),
      });
      snapshot = updated;
      snapshotSaved = true;
    } catch (e: any) {
      editSnapshotError = e.message;
    } finally {
      updatingSnapshot = false;
    }
  }

  async function saveAutoRefreshSchedule(enabledVal?: boolean) {
    if (!snapshot) return;
    savingAutoRefresh = true;
    autoRefreshNotice = '';
    autoRefreshError = '';
    try {
      const isEn = enabledVal !== undefined ? enabledVal : editAutoRefreshEnabled;
      const res = await api.jira.updateAutoRefresh(teamID, snapshot.id, {
        auto_refresh_enabled: isEn,
        ...scheduleFields(editAutoRefreshTime, snapshot),
      });
      snapshot.auto_refresh_enabled = res.auto_refresh_enabled;
      snapshot.auto_refresh_time = res.auto_refresh_time;
      snapshot.auto_refresh_timezone = res.auto_refresh_timezone;
      snapshot.next_run_at = res.next_run_at;
      editAutoRefreshEnabled = !!res.auto_refresh_enabled;
      editAutoRefreshTime = localScheduleTime(res);
      autoRefreshNotice = isEn ? `Auto-refresh scheduled for ${localScheduleTime(res)} ${timezoneLabel()} daily` : 'Auto-refresh disabled';
      setTimeout(() => { autoRefreshNotice = ''; }, 4000);
    } catch (e: any) {
      autoRefreshError = e.message;
    } finally {
      savingAutoRefresh = false;
    }
  }

  async function triggerAutoRefreshTest() {
    if (!snapshot) return;
    if (!confirm('Run auto-refresh right now? This will record an audit entry and update snapshot data.')) return;
    runningAutoRefreshNow = true;
    autoRefreshNotice = '';
    autoRefreshError = '';
    try {
      const res = await api.jira.runAutoRefresh(teamID, snapshot.id);
      const audit = res.audit;
      if (audit?.status === 'success') {
        autoRefreshNotice = `Auto-refresh executed successfully (${audit.duration_ms}ms)`;
        await loadData();
      } else if (audit?.status === 'skipped') {
        autoRefreshNotice = `ℹ️ Auto-refresh skipped: ${audit.message || 'Outside sprint active dates'}`;
      } else {
        autoRefreshError = `Auto-refresh ${audit?.status || 'failed'}: ${audit?.message || 'Unknown error'}`;
      }
    } catch (e: any) {
      autoRefreshError = e.message;
    } finally {
      runningAutoRefreshNow = false;
    }
  }

  async function refreshSnapshot() {
    if (!confirm('Re-fetch snapshot data from Jira?')) return;
    refreshing = true;
    try {
      const updated = await api.jira.refreshSnapshot(teamID, snapshotID);
      snapshot = updated;
      if (updated) {
        showAllWorklogs = updated.all_worklogs;
      }
      teamMates = await api.teams.mates.list(teamID).catch(() => teamMates);
      leaderboardSearchQuery = '';
      expandedDevelopers = {};
      const zeroCount = updated?.refresh_history?.[0]?.zero_log_members?.length || 0;
      if (zeroCount > 0) {
        alert(`Snapshot refreshed. Note: ${zeroCount} team member(s) have 0 logged hours.`);
      } else {
        alert('Snapshot refreshed successfully!');
      }
    } catch (e: any) {
      alert(`Failed to refresh: ${e.message}`);
    } finally {
      refreshing = false;
    }
  }

  async function deleteSnapshot() {
    if (!confirm('Are you sure you want to delete this snapshot?')) return;
    deleting = true;
    try {
      await api.jira.deleteSnapshot(teamID, snapshotID);
      goto(`/teams/${teamID}`);
    } catch (e: any) {
      alert(`Failed to delete: ${e.message}`);
      deleting = false;
    }
  }

  async function createRetroFromSnapshot() {
    if (!snapshot) return;
    try {
      const title = snapshot.name.toLowerCase().endsWith('retro') ? snapshot.name : `${snapshot.name} Retro`;
      const pres = await api.presentations.create(teamID, {
        type: 'retro',
        template_id: 'default',
        title: title,
        sprint_name: snapshot.name,
      });

      const figures = sprintFigures(await api.capacity.forecast(teamID), [snapshot.id]);
      const delivered = figures?.delivered_sp ?? snapshot.data.totals.total_story_points;

      const content = {
        previous_data: {
          total_sp_delivered: delivered,
          total_hours_logged: computedData.totalHoursLogged,
          total_work_logs: computedData.totalWorkLogs,
          avg_hours_per_sp: computedData.avgHoursPerSP,
          planned_sp: figures?.planned_sp ?? 0,
          executed_sp: delivered,
          total_epics_delivered: 0,
        },
        feedback: ['', ''],
        contributors: [],
        closing_text: '',
      };

      await api.presentations.update(teamID, pres.id, {
        title: title,
        template_id: 'default',
        sprint_name: snapshot.name,
        content: content,
      });

      goto(`/teams/${teamID}/presentations/${pres.id}/edit`);
    } catch (e: any) {
      alert(`Failed to create presentation: ${e.message}`);
    }
  }

  function exportToCSV() {
    if (!snapshot || !computedData || !computedData.leaderboard) return;

    // Create lookup map for issue details to enrich worklogs
    const issueMap: Record<string, { story_points: number; status: string; status_changed: string; is_unplanned: boolean }> = {};
    if (snapshot.data.issues) {
      for (const issue of snapshot.data.issues) {
        issueMap[issue.key] = {
          story_points: issue.story_points,
          status: issue.status,
          status_changed: issue.status_category_changed_date,
          is_unplanned: !!issue.is_unplanned,
        };
      }
    }

    // CSV Headers
    const headers = [
      'Developer',
      'Issue Key',
      'Issue Summary',
      'Classification',
      'Story Points',
      'Issue Status',
      'Status Changed Date',
      'Logged Hours'
    ];

    const rows = [headers];

    for (const entry of computedData.leaderboard) {
      if (!entry.worklogs || entry.worklogs.length === 0) continue;
      for (const wl of entry.worklogs) {
        const issueDetails = issueMap[wl.issue_key] || { story_points: 0, status: 'Unknown', status_changed: '—', is_unplanned: false };
        
        let formattedDate = '—';
        if (issueDetails.status_changed && issueDetails.status_changed !== '—') {
          try {
            formattedDate = issueDetails.status_changed.split('T')[0] || issueDetails.status_changed;
          } catch {
            formattedDate = issueDetails.status_changed;
          }
        }

        rows.push([
          entry.author_name,
          wl.issue_key,
          wl.issue_summary || '',
          issueDetails.is_unplanned ? 'Unplanned' : 'Planned',
          issueDetails.story_points > 0 ? issueDetails.story_points.toString() : '—',
          issueDetails.status || '—',
          formattedDate,
          wl.hours_logged.toFixed(1)
        ]);
      }
    }

    // Helper to escape CSV cell values according to RFC 4180
    const csvContent = rows
      .map(row => 
        row
          .map(val => {
            const escaped = val.replace(/"/g, '""');
            // Check if wrapping is needed
            if (escaped.includes(',') || escaped.includes('\n') || escaped.includes('\r') || escaped.includes('"')) {
              return `"${escaped}"`;
            }
            return escaped;
          })
          .join(',')
      )
      .join('\r\n'); // Use Windows-style line breaks for maximum compatibility in Excel

    // Create download link and trigger click
    const blob = new Blob([new Uint8Array([0xEF, 0xBB, 0xBF]), csvContent], { type: 'text/csv;charset=utf-8;' }); // Include UTF-8 BOM for Excel compatibility
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    
    // Construct meaningful filename e.g. "scrumy_worklogs_sprint_name.csv"
    const cleanedSnapshotName = snapshot.name.replace(/[^a-z0-9]/gi, '_').toLowerCase();
    link.setAttribute('href', url);
    link.setAttribute('download', `scrumy_worklogs_${cleanedSnapshotName}.csv`);
    link.style.visibility = 'hidden';
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
    URL.revokeObjectURL(url);
  }
</script>

<svelte:head>
  <title>{snapshot?.name ?? 'Snapshot Details'} – Scrumy</title>
</svelte:head>

{#snippet issueKey(key: string)}
  {#if team?.jira_url}
    <a href="{team.jira_url}/browse/{key}" target="_blank" rel="noreferrer" class="link nowrap">{key}</a>
  {:else}
    <span class="font-medium nowrap">{key}</span>
  {/if}
{/snippet}

{#snippet zeroMembers(members: { name: string }[])}
  <div class="flex wrap gap-2" style="margin-top:8px;">
    {#each members as m}
      <span class="person"><Avatar name={m.name} small /> {m.name}</span>
    {/each}
  </div>
{/snippet}

{#snippet scheduleBadge()}
  {#if snapshotActiveStatus === 'active'}
    <span class="badge badge-success">Active</span>
  {:else if snapshotActiveStatus === 'upcoming'}
    <span class="badge badge-warning">Upcoming</span>
  {:else}
    <span class="badge">Ended</span>
  {/if}
{/snippet}

<div class="page-content fade-in">
  {#if loading}
    <div class="loading"><span class="spinner"></span> Loading snapshot…</div>
  {:else if error}
    <a href="/teams/{teamID}" class="back-link"><Icon name="arrow-left" size={14} /> Back to team</a>
    <Alert>{error}</Alert>
  {:else if snapshot}
    <a href="/teams/{teamID}/snapshots" class="back-link"><Icon name="arrow-left" size={14} /> Snapshots</a>
    <div class="page-header" style="margin-bottom:12px;">
      <div>
        <h1 class="text-2xl font-semibold">{snapshot.name}</h1>
        <p>
          {formatSprintRange(snapshot.start_date, snapshot.end_date)}
          · {showAllWorklogs && snapshot.data.totals_all ? 'all worklogs' : 'worklogs in range'}
        </p>
      </div>
      <div class="flex gap-2 wrap">
        {#if team?.is_admin}
          <button class="btn btn-secondary" onclick={() => (showAutoRefreshModal = true)} title="Daily refresh settings">
            <span class="dot" class:on={snapshot.auto_refresh_enabled && snapshotActiveStatus === 'active'}></span>
            {#if !snapshot.auto_refresh_enabled}
              Auto-refresh off
            {:else if snapshotActiveStatus === 'active' || snapshotActiveStatus === 'upcoming'}
              Daily, {localScheduleTime(snapshot)} {timezoneLabel()}
            {:else}
              Auto-refresh ended
            {/if}
          </button>
        {/if}
        <button class="btn btn-secondary" onclick={exportToCSV}><Icon name="download" /> Export CSV</button>
        {#if team?.is_admin}
          <button class="btn btn-primary" onclick={refreshSnapshot} disabled={refreshing}>
            {#if refreshing}<span class="spinner"></span> Refreshing…{:else}<Icon name="refresh" /> Refresh{/if}
          </button>
        {/if}
      </div>
    </div>

    <SnapshotSprints {teamID} {snapshotID} canEdit={!!team?.is_admin} />

    <div class="tabs">
      <button class="tab-btn" class:active={activeTab === 'overview'} onclick={() => (activeTab = 'overview')}>Overview</button>
      <button class="tab-btn" class:active={activeTab === 'issues'} onclick={() => (activeTab = 'issues')}>Issues<span class="count">{snapshot.data.issues?.length || 0}</span></button>
      <button class="tab-btn" class:active={activeTab === 'demos'} onclick={() => (activeTab = 'demos')}>Demos<span class="count">{demos.length}</span></button>
      <button
        class="tab-btn"
        class:active={activeTab === 'history'}
        onclick={() => { activeTab = 'history'; if (!selectedHistoryId && snapshot?.refresh_history?.[0]) selectedHistoryId = snapshot.refresh_history[0].id; }}
      >History<span class="count">{snapshot.refresh_history?.length || 0}</span></button>
      <button class="tab-btn" class:active={activeTab === 'settings'} onclick={() => { activeTab = 'settings'; resetSnapshotForm(); }}>Settings</button>
    </div>

    <div class="stack" style="gap:20px;">
      {#if activeTab === 'overview'}
        {#if mateActionNotice}<Alert tone="success" ondismiss={() => (mateActionNotice = '')}>{mateActionNotice}</Alert>{/if}
        {#if mateActionError}<Alert ondismiss={() => (mateActionError = '')}>{mateActionError}</Alert>{/if}

        <div class="stats">
          <div class="stat"><p class="stat-label">Points done</p><p class="stat-value">{snapshot.data.totals.total_story_points}</p></div>
          <div class="stat"><p class="stat-label">Points in progress</p><p class="stat-value">{inProgressStats.sp}</p></div>
          <div class="stat"><p class="stat-label">Hours logged</p><p class="stat-value">{computedData.totalHoursLogged}</p></div>
          <div class="stat"><p class="stat-label">Worklogs</p><p class="stat-value">{computedData.totalWorkLogs}</p></div>
          <div class="stat"><p class="stat-label">Hours / point</p><p class="stat-value">{computedData.avgHoursPerSP}</p></div>
          <div class="stat"><p class="stat-label">In progress, h / pt</p><p class="stat-value">{inProgressStats.hoursPerSP}</p></div>
        </div>

        {#if zeroWorklogTeamMates.length > 0}
          <Alert tone="warning">
            <strong class="font-medium">{zeroWorklogTeamMates.length} team mate{zeroWorklogTeamMates.length === 1 ? ' has' : 's have'} no hours logged in this period</strong>
            {@render zeroMembers(zeroWorklogTeamMates)}
          </Alert>
        {/if}

        {#if idleSinceRefreshTeamMates.length > 0}
          <Alert tone="warning">
            <strong class="font-medium">{idleSinceRefreshTeamMates.length} team mate{idleSinceRefreshTeamMates.length === 1 ? ' has' : 's have'} logged no new time since the refresh on {formatHistoryDateTime(previousRefreshAt)}</strong>
            {@render zeroMembers(idleSinceRefreshTeamMates)}
          </Alert>
        {/if}

        <section class="card card-body num">
          <div class="flex items-center justify-between wrap gap-3" style="margin-bottom:12px;">
            <h2 class="section-title">Planned and unplanned work</h2>
            <div class="flex wrap gap-4 text-sm text-muted">
              <span class="flex items-center gap-2"><span class="dot" style="background:var(--c-primary);"></span> Planned {plannedStats.plannedHours} h ({plannedStats.plannedPct}%) · {plannedStats.plannedSP} SP</span>
              <span class="flex items-center gap-2"><span class="dot" style="background:var(--c-unplanned);"></span> Unplanned {plannedStats.unplannedHours} h ({plannedStats.unplannedPct}%) · {plannedStats.unplannedSP} SP</span>
            </div>
          </div>
          <div class="meter" style="height:8px;">
            <span style="width:{plannedStats.plannedPct}%;"></span>
            <span class="unplanned" style="width:{plannedStats.unplannedPct}%;"></span>
          </div>
        </section>

        <section class="card clip">
          <div class="card-header">
            <h2>Hours by person<span class="count">{filteredLeaderboard.length}</span></h2>
            <div class="flex items-center wrap gap-4">
              <label class="check" title={!snapshot.data.totals_all ? 'Refresh this snapshot to enable this' : ''}>
                <input type="checkbox" bind:checked={showAllWorklogs} disabled={!snapshot.data.totals_all} />
                Include all worklogs
              </label>
              <label class="check"><input type="checkbox" bind:checked={doneIssuesOnly} /> Done issues only</label>
              <div class="segmented">
                {#each [['all', 'All'], ['planned', 'Planned'], ['unplanned', 'Unplanned']] as [value, label]}
                  <button type="button" class:active={activityFilter === value} aria-pressed={activityFilter === value} onclick={() => (activityFilter = value as typeof activityFilter)}>{label}</button>
                {/each}
              </div>
            </div>
          </div>
          <div class="toolbar">
            <div class="grow"><SearchInput bind:value={leaderboardSearchQuery} placeholder="Search people" /></div>
            {#if team?.is_admin && unaddedLeaderboardContributors.length > 0}
              <button type="button" class="btn btn-secondary" style="height:36px;" onclick={addAllLeaderboardContributors} disabled={bulkAddingAll}>
                <Icon name="plus" size={14} /> {bulkAddingAll ? 'Adding…' : `Add ${unaddedLeaderboardContributors.length} to team`}
              </button>
            {/if}
          </div>

          {#if !snapshot.data.leaderboard || snapshot.data.leaderboard.length === 0}
            <div class="empty-state">No work logged in this period.</div>
          {:else if filteredLeaderboard.length === 0}
            <div class="empty-state">Nobody matches these filters.</div>
          {:else}
            {#each filteredLeaderboard as entry (entry.author_name)}
              {@const isExpanded = !!expandedDevelopers[entry.author_name]}
              {@const uDelta = userDeltaMap[entry.author_name]}
              {@const mate = findTeamMate(entry)}
              <div class="person-row">
                <div class="person-head">
                  <button class="person-toggle num" aria-expanded={isExpanded} onclick={() => (expandedDevelopers[entry.author_name] = !isExpanded)}>
                    <Avatar name={entry.author_name} />
                    <span class="grow">
                      <span class="flex items-center justify-between wrap" style="gap:0 12px;">
                        <span class="flex items-center wrap" style="gap:0 10px;">
                          <span class="font-medium">{entry.author_name}</span>
                          {#if mate?.username}<span class="text-xs text-faint">@{mate.username}</span>{/if}
                          {#if entry.unplanned_hours}<span class="text-xs text-warning">{entry.unplanned_hours} h unplanned ({entry.unplanned_pct ?? 0}%)</span>{/if}
                        </span>
                        <span>
                          {#if uDelta && uDelta.hours_delta !== 0}
                            <span class="text-xs {deltaClass(uDelta.hours_delta)}" title="Change in the last refresh">{signed(uDelta.hours_delta)}</span>
                          {/if}
                          <span class="font-semibold" style="margin-left:6px;">{entry.hours_logged.toFixed(1)} h</span>
                          <span class="pct">{entry.percentage.toFixed(0)}%</span>
                        </span>
                      </span>
                      <span class="meter" style="height:4px; margin-top:6px;">
                        <span class:unplanned={activityFilter === 'unplanned'} style="width:{entry.percentage}%;"></span>
                      </span>
                    </span>
                    <span class="chevron" class:open={isExpanded}><Icon name="chevron-right" /></span>
                  </button>
                  {#if !mate && team?.is_admin}
                    <button type="button" class="btn btn-secondary btn-xs" onclick={() => addContributorToTeam(entry)} disabled={addingMateName === entry.author_name} aria-label="Add {entry.author_name} to team">
                      {addingMateName === entry.author_name ? 'Adding…' : 'Add to team'}
                    </button>
                  {/if}
                </div>

                {#if isExpanded}
                  <div class="person-detail">
                    {#if uDelta && uDelta.hours_delta !== 0}
                      <p class="text-xs text-muted num" style="padding:0 20px 8px;">
                        Last refresh: {uDelta.prev_hours_logged.toFixed(1)} → {uDelta.new_hours_logged.toFixed(1)} h
                      </p>
                    {/if}
                    {#if !entry.worklogs || entry.worklogs.length === 0}
                      <p class="text-sm text-muted" style="padding:0 20px;">No issue-level worklogs here. Refresh the snapshot to fetch them from Jira.</p>
                    {:else}
                      <div class="table-wrap">
                        <table class="table">
                          <thead><tr><th>Issue</th><th style="width:100%;">Summary</th><th>Type</th><th class="right">Hours</th></tr></thead>
                          <tbody>
                            {#each entry.worklogs as wl}
                              {@const unplanned = !!issueMap[wl.issue_key]?.is_unplanned}
                              <tr>
                                <td>{@render issueKey(wl.issue_key)}</td>
                                <td>{wl.issue_summary || '—'}</td>
                                <td class="nowrap {unplanned ? 'text-warning' : 'text-muted'}">{unplanned ? 'Unplanned' : 'Planned'}</td>
                                <td class="right font-medium">{wl.hours_logged.toFixed(1)}</td>
                              </tr>
                            {/each}
                          </tbody>
                        </table>
                      </div>
                    {/if}
                  </div>
                {/if}
              </div>
            {/each}
          {/if}
        </section>

        <p class="help" style="max-width:80ch;">
          Data comes from Jira. Points count issues that match the team's JQL and reached a done status between the snapshot dates.
          Hours count time logged between those dates, unless you include all worklogs.
        </p>
      {:else if activeTab === 'issues'}
        <section class="card clip">
          <div class="toolbar">
            <div class="grow"><SearchInput bind:value={issueSearchQuery} placeholder="Search by key, summary or status" /></div>
            <div class="segmented">
              {#each [['all', 'All'], ['planned', 'Planned'], ['unplanned', 'Unplanned']] as [value, label]}
                <button type="button" class:active={issueClassificationFilter === value} aria-pressed={issueClassificationFilter === value} onclick={() => (issueClassificationFilter = value as typeof issueClassificationFilter)}>{label}</button>
              {/each}
            </div>
            <span class="text-sm text-faint num">{filteredIssues.length} shown</span>
          </div>

          {#if !snapshot.data.issues || snapshot.data.issues.length === 0}
            <div class="empty-state">No issues found in this period.</div>
          {:else if filteredIssues.length === 0}
            <div class="empty-state">No issues match these filters.</div>
          {:else}
            <div class="table-wrap" style="max-height:70vh; overflow-y:auto;">
              <table class="table sticky">
                <thead>
                  <tr>
                    <th>Key</th>
                    <th style="width:100%;">Summary</th>
                    <th>Type</th>
                    <th>Status</th>
                    <th class="right">Points</th>
                    <th class="right">Hours</th>
                    <th>Demo</th>
                  </tr>
                </thead>
                <tbody>
                  {#each filteredIssues as issue (issue.key)}
                    <tr>
                      <td>{@render issueKey(issue.key)}</td>
                      <td style="min-width:220px;">{issue.summary}</td>
                      <td>
                        {#if team?.is_admin}
                          <button
                            type="button"
                            class="badge toggle {issue.is_unplanned ? 'badge-warning' : ''}"
                            onclick={() => toggleIssuePlanned(issue.key, !!issue.is_unplanned)}
                            disabled={togglingIssueKey === issue.key}
                            title="Mark as {issue.is_unplanned ? 'planned' : 'unplanned'}"
                          >{issue.is_unplanned ? 'Unplanned' : 'Planned'}</button>
                        {:else}
                          <span class="badge {issue.is_unplanned ? 'badge-warning' : ''}">{issue.is_unplanned ? 'Unplanned' : 'Planned'}</span>
                        {/if}
                      </td>
                      <td class="nowrap text-muted">{issue.status}</td>
                      <td class="right">{issue.story_points > 0 ? issue.story_points : '—'}</td>
                      <td class="right font-medium">
                        {(showAllWorklogs && issue.time_spent_hours_all !== undefined ? issue.time_spent_hours_all : issue.time_spent_hours).toFixed(1)}
                      </td>
                      <td>
                        {#if team?.is_admin}
                          <button
                            type="button"
                            class="btn btn-xs {demoKeys.has(issue.key) ? 'btn-primary' : 'btn-secondary'}"
                            aria-pressed={demoKeys.has(issue.key)}
                            onclick={() => toggleDemo(issue.key)}
                            disabled={togglingDemoKey === issue.key}
                          ><Icon name={demoKeys.has(issue.key) ? 'check' : 'plus'} size={12} /> Demo</button>
                        {:else if demoKeys.has(issue.key)}
                          <span class="badge badge-primary">Demo</span>
                        {/if}
                      </td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {/if}
        </section>
      {:else if activeTab === 'demos'}
        <SnapshotDemos
          {teamID}
          {snapshotID}
          bind:demos
          issues={issueMap}
          jiraURL={team?.jira_url}
          isAdmin={!!team?.is_admin}
          onremove={toggleDemo}
        />
      {:else if activeTab === 'history'}
        {#if historyDesc.length === 0}
          <div class="card empty-state">No refreshes yet. Each one will show here with what changed.</div>
        {:else}
          <div class="history-layout">
            <div class="stack" style="min-width:0; gap:20px;">
              <section class="card card-body">
                <div class="flex justify-between items-center wrap gap-3">
                  <h2 class="section-title">Hours logged</h2>
                  {#if activeDay?.hit}
                    <p class="text-sm text-muted">
                      {shortDay(activeDay.key)} · <strong style="color:var(--c-text)">{activeDay.hit.total.toFixed(1)} h</strong> total ·
                      {signed(activeDay.hit.added)} h that day{activeDay.hit.ids.length > 1 ? ` (${activeDay.hit.ids.length} refreshes)` : ''}
                    </p>
                  {/if}
                </div>
                <div bind:clientWidth={chartWidth}>
                  <svg class="chart" width={historyChart.W} height={historyChart.H} viewBox="0 0 {historyChart.W} {historyChart.H}" role="img" aria-label="Total hours logged, and hours added on each day">
                    {#if activeDay}
                      <rect x={activeDay.x - historyChart.slot / 2} y={historyChart.TOP} width={historyChart.slot} height={historyChart.ADD_TOP + historyChart.ADD_H - historyChart.TOP} fill="var(--c-primary-lt)" />
                    {/if}
                    {#each [...historyChart.totalGrid, ...historyChart.addGrid] as g}
                      <line x1={historyChart.L} y1={g.y} x2={historyChart.W - historyChart.R} y2={g.y} stroke="var(--c-border)" />
                      <text x={historyChart.L - 8} y={g.y + 4} text-anchor="end" fill="var(--c-text-3)">{g.label}</text>
                    {/each}
                    <polygon points={historyChart.area} fill="var(--c-primary)" opacity="0.08" />
                    <polyline points={historyChart.line} fill="none" stroke="var(--c-primary)" stroke-width="2" stroke-linejoin="round" stroke-linecap="round" />
                    {#if activeDay}
                      <circle cx={activeDay.x} cy={activeDay.y} r="4" fill="var(--c-primary)" stroke="var(--c-surface)" stroke-width="2" />
                    {/if}
                    <text x={historyChart.L} y={historyChart.ADD_TOP - 12} fill="var(--c-text-2)">Added per day</text>
                    {#each historyChart.days as d}
                      {#if d.barH}
                        <rect x={d.x - Math.min(24, historyChart.slot * 0.6) / 2} y={d.barY} width={Math.min(24, historyChart.slot * 0.6)} height={d.barH} rx="2" fill={d.hit!.added < 0 ? 'var(--c-danger)' : 'var(--c-primary)'} opacity={activeDay?.key === d.key ? 1 : 0.55} />
                      {/if}
                    {/each}
                    {#each historyChart.ticks as t}
                      <text x={t.x} y={historyChart.H - 6} text-anchor={t.x > historyChart.W - 30 ? 'end' : 'middle'} fill="var(--c-text-3)">{shortDay(t.key)}</text>
                    {/each}
                    <!-- Full-height hit areas. Keyboard users pick a refresh from the table below. -->
                    {#each historyChart.days as d, i}
                      {#if d.hit}
                        <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
                        <rect class="hit" x={d.x - historyChart.slot / 2} y="0" width={historyChart.slot} height={historyChart.H} fill="transparent"
                          onmouseenter={() => (hoverDay = i)} onmouseleave={() => (hoverDay = null)}
                          onclick={() => (selectedHistoryId = d.hit!.ids.at(-1)!)} />
                      {/if}
                    {/each}
                  </svg>
                </div>
              </section>

              <section class="card clip">
                <div class="card-header"><h2>Refreshes</h2></div>
                <div class="table-wrap">
                  <table class="table">
                    <thead>
                      <tr><th>When</th><th class="right">Hours</th><th class="right">Points</th><th class="right">Issues</th><th class="right">Worklogs</th><th>People</th></tr>
                    </thead>
                    <tbody>
                      {#each historyDesc as log (log.id)}
                        {@const deltas = ((showAllWorklogs && log.user_deltas_all) ? log.user_deltas_all : log.user_deltas) || []}
                        {@const people = [...deltas].sort((x, y) => y.hours_delta - x.hours_delta)}
                        <tr class="pick" class:selected={selectedHistory?.id === log.id} onclick={() => (selectedHistoryId = log.id)}>
                          <td><button type="button" class="plain font-medium nowrap" aria-pressed={selectedHistory?.id === log.id}>{formatHistoryDateTime(log.refreshed_at)}</button></td>
                          {@render change(log.new_hours_logged.toFixed(1), log.new_hours_logged - log.prev_hours_logged, 1)}
                          {@render change(log.new_story_points, log.new_story_points - log.prev_story_points, 0)}
                          {@render change(log.new_issues_count, log.new_issues_count - log.prev_issues_count, 0)}
                          {@render change(log.new_worklogs_count, log.new_worklogs_count - log.prev_worklogs_count, 0)}
                          <td>
                            <span class="avatars">
                              {#each people.slice(0, 4) as d}<Avatar name={d.author_name} small />{/each}
                              {#if people.length > 4}<span class="text-xs text-faint" style="margin-left:3px;">+{people.length - 4}</span>{/if}
                              {#if people.length === 0}<span class="text-faint">—</span>{/if}
                            </span>
                          </td>
                        </tr>
                      {/each}
                    </tbody>
                  </table>
                </div>
              </section>
            </div>

            <aside class="card detail">
              {#if selectedHistory}
                <div>
                  <h2 class="section-title">{formatHistoryDateTime(selectedHistory.refreshed_at)}</h2>
                  <p class="help">{selectedHistoryPrev ? `Compared with ${formatHistoryDateTime(selectedHistoryPrev.refreshed_at)}` : 'First refresh'}</p>
                </div>

                <dl class="num">
                  {#each [
                    ['Hours', selectedHistory.new_hours_logged - selectedHistory.prev_hours_logged, 1],
                    ['Points', selectedHistory.new_story_points - selectedHistory.prev_story_points, 0],
                    ['Issues', selectedHistory.new_issues_count - selectedHistory.prev_issues_count, 0],
                    ['Worklogs', selectedHistory.new_worklogs_count - selectedHistory.prev_worklogs_count, 0]
                  ] as [label, diff, digits]}
                    <div><dt>{label}</dt><dd class={deltaClass(diff as number)}>{signed(diff as number, digits as number)}</dd></div>
                  {/each}
                </dl>

                <div>
                  <h3>Changes by person</h3>
                  {#each selectedDeltas as d}
                    <div class="change num">
                      <Avatar name={d.author_name} small />
                      <span class="grow truncate">{d.author_name}</span>
                      <span class="text-xs text-faint">{d.prev_hours_logged.toFixed(1)} → {d.new_hours_logged.toFixed(1)}</span>
                      <span class="font-medium {deltaClass(d.hours_delta)}" style="min-width:42px; text-align:right;">{signed(d.hours_delta)}</span>
                    </div>
                  {:else}
                    <p class="text-sm text-muted">Nobody's hours changed.</p>
                  {/each}
                  <button class="btn btn-secondary btn-sm w-full" style="margin-top:12px;" onclick={() => openRefreshBreakdown(selectedHistory.id)}>See changes by ticket</button>
                </div>

                {#if selectedHistory.zero_log_members && selectedHistory.zero_log_members.length > 0}
                  <div>
                    <h3>No hours logged</h3>
                    {@render zeroMembers(selectedHistory.zero_log_members)}
                  </div>
                {/if}

                <div>
                  <h3>JQL filter</h3>
                  <div class="flex items-center gap-1">
                    <span class="font-mono text-xs text-muted grow" style="overflow-wrap:anywhere;">{team?.jira_jql || '—'}</span>
                    {#if team?.jira_jql}
                      <button class="btn-icon" onclick={() => copyJql(team?.jira_jql || '')} aria-label="Copy JQL" title="Copy JQL"><Icon name="copy" size={14} /></button>
                    {/if}
                  </div>
                </div>
              {:else}
                <p class="text-sm text-muted">Select a refresh to see what changed.</p>
              {/if}
            </aside>
          </div>
        {/if}
      {:else if activeTab === 'settings'}
        <div class="settings-col">
          <section class="card">
            <div class="card-header"><h2>General</h2></div>
            <div class="card-body stack">
              <div class="form-group">
                <label class="label" for="snapshot-name">Name</label>
                <input id="snapshot-name" class="input" bind:value={editSnapshotName} placeholder="e.g. Sprint 25" disabled={!team?.is_admin || updatingSnapshot} />
              </div>
              <div class="grid-2">
                <div class="form-group">
                  <label class="label" for="snapshot-start">Start date</label>
                  <input id="snapshot-start" type="date" class="input" bind:value={editSnapshotStart} disabled={!team?.is_admin || updatingSnapshot} />
                </div>
                <div class="form-group">
                  <label class="label" for="snapshot-end">End date</label>
                  <input id="snapshot-end" type="date" class="input" bind:value={editSnapshotEnd} disabled={!team?.is_admin || updatingSnapshot} />
                </div>
              </div>
              <p class="help">{team?.is_admin ? 'Changing the dates fetches the data from Jira again.' : 'Only team admins can edit this snapshot.'}</p>
              {#if editSnapshotError}<Alert>{editSnapshotError}</Alert>{/if}
              {#if snapshotSaved}<Alert tone="success">Snapshot settings saved</Alert>{/if}
              {#if team?.is_admin}
                <div><button class="btn btn-primary" onclick={saveEditedSnapshot} disabled={updatingSnapshot}>{updatingSnapshot ? 'Saving…' : 'Save changes'}</button></div>
              {/if}
            </div>
          </section>

          <section class="card">
            <div class="card-header">
              <h2>Daily refresh</h2>
              {#if snapshot.auto_refresh_enabled}{@render scheduleBadge()}{:else}<span class="badge">Off</span>{/if}
            </div>
            <div class="card-body stack">
              <p class="text-sm text-muted">
                Fetches new worklogs from Jira once a day between {formatSprintRange(snapshot.start_date, snapshot.end_date)}, then stops.
              </p>
              {#if snapshot.next_run_at || snapshot.last_auto_refreshed_at}
                <dl class="facts num">
                  {#if snapshot.next_run_at}<dt>Next run</dt><dd>{formatDateTime(snapshot.next_run_at)}</dd>{/if}
                  {#if snapshot.last_auto_refreshed_at}
                    <dt>Last run</dt>
                    <dd>
                      {formatDateTime(snapshot.last_auto_refreshed_at)}
                      {#if snapshot.last_auto_refresh_status}
                        <span class="badge cap {snapshot.last_auto_refresh_status === 'success' ? 'badge-success' : snapshot.last_auto_refresh_status === 'skipped' ? '' : 'badge-danger'}">{snapshot.last_auto_refresh_status}</span>
                      {/if}
                    </dd>
                  {/if}
                </dl>
              {/if}

              {#if team?.is_admin}
                <label class="check"><input type="checkbox" bind:checked={editAutoRefreshEnabled} /> Refresh from Jira every day</label>
                {#if editAutoRefreshEnabled}
                  <div class="form-group">
                    <label class="label" for="setting-auto-refresh-time">Time ({timezoneLabel()})</label>
                    <input id="setting-auto-refresh-time" type="time" class="input" style="width:auto; align-self:flex-start;" bind:value={editAutoRefreshTime} />
                  </div>
                {/if}
              {/if}
              {#if autoRefreshNotice}<Alert tone="success">{autoRefreshNotice}</Alert>{/if}
              {#if autoRefreshError}<Alert>{autoRefreshError}</Alert>{/if}
              {#if team?.is_admin}
                <div class="flex gap-2 wrap">
                  <button class="btn btn-primary" onclick={() => saveAutoRefreshSchedule()} disabled={savingAutoRefresh}>{savingAutoRefresh ? 'Saving…' : 'Save schedule'}</button>
                  <button class="btn btn-secondary" onclick={triggerAutoRefreshTest} disabled={runningAutoRefreshNow}>{runningAutoRefreshNow ? 'Running…' : 'Run now'}</button>
                </div>
              {/if}
            </div>
          </section>

          {#if team?.is_admin}
            <section class="card">
              <div class="card-body flex items-center justify-between wrap gap-3">
                <div>
                  <p class="font-semibold">Delete this snapshot</p>
                  <p class="text-sm text-muted">Removes it and its refresh history for good.</p>
                </div>
                <button class="btn btn-danger" onclick={deleteSnapshot} disabled={deleting}>{deleting ? 'Deleting…' : 'Delete snapshot'}</button>
              </div>
            </section>
          {/if}
        </div>
      {/if}
    </div>
  {/if}
</div>

{#snippet change(value: string | number, diff: number, digits: number)}
  <td class="right nowrap">{value} <span class="diff {deltaClass(diff)}">{signed(diff, digits)}</span></td>
{/snippet}

{#if showRefreshBreakdownModal && selectedRefreshLog}
  {@const totHoursDiff = selectedRefreshLog.new_hours_logged - selectedRefreshLog.prev_hours_logged}
  {@const totSpDiff = selectedRefreshLog.new_story_points - selectedRefreshLog.prev_story_points}
  <Modal title="Changes by ticket" hint="Who added or changed hours in this refresh." width={760} onclose={() => (showRefreshBreakdownModal = false)}>
    <div class="flex items-center wrap gap-3">
      <select class="input" style="width:auto;" aria-label="Refresh" bind:value={selectedRefreshLogId}>
        {#each (snapshot?.refresh_history || []) as r, idx}
          <option value={r.id}>{formatDateTime(r.refreshed_at)}{idx === 0 ? ' (latest)' : ''}</option>
        {/each}
      </select>
      <span class="text-sm num">
        <span class={deltaClass(totHoursDiff)}>{signed(totHoursDiff)} h</span> ·
        <span class={deltaClass(totSpDiff)}>{signed(totSpDiff)} SP</span>
      </span>
    </div>
    <div class="flex items-center wrap gap-3">
      <div class="grow" style="min-width:180px;"><SearchInput bind:value={modalSearchQuery} placeholder="Search people" /></div>
      <label class="check"><input type="checkbox" bind:checked={modalOnlyChanges} /> Only changes</label>
      <select class="input" style="width:auto;" aria-label="Sort by" bind:value={modalSortBy}>
        <option value="delta">Most added</option>
        <option value="hours">Most hours</option>
        <option value="name">Name</option>
      </select>
    </div>

    {#if selectedRefreshDeltas.some(d => d.hours_delta !== 0) && !selectedRefreshDeltas.some(d => d.issue_deltas?.length)}
      <p class="help">Ticket details weren't recorded for this refresh.</p>
    {/if}
    {#if selectedRefreshDeltas.length === 0}
      <div class="empty-state">Nobody matches these filters.</div>
    {:else}
      <div class="table-wrap bleed">
        <table class="table">
          <thead><tr><th style="width:100%;">Person</th><th class="right">Before</th><th class="right">After</th><th class="right">Change</th></tr></thead>
          <tbody>
            {#each selectedRefreshDeltas as d (d.author_name)}
              {@const open = modalExpandedAuthor === d.author_name}
              <tr>
                <td>
                  {#if d.issue_deltas?.length}
                    <button type="button" class="plain flex items-center gap-2" aria-expanded={open} onclick={() => (modalExpandedAuthor = open ? '' : d.author_name)}>
                      <span class="chevron" class:open><Icon name="chevron-right" size={13} /></span>
                      <span class="font-medium">{d.author_name}</span>
                      <span class="text-xs text-faint">{d.issue_deltas.length} ticket{d.issue_deltas.length === 1 ? '' : 's'}</span>
                    </button>
                  {:else}
                    <span class="font-medium" style="padding-left:21px;">{d.author_name}</span>
                  {/if}
                </td>
                <td class="right text-muted">{d.prev_hours_logged.toFixed(1)}</td>
                <td class="right">{d.new_hours_logged.toFixed(1)}</td>
                <td class="right font-medium {deltaClass(d.hours_delta)}">{signed(d.hours_delta)}</td>
              </tr>
              {#if open}
                {#each d.issue_deltas ?? [] as t}
                  <tr class="sub">
                    <td><div style="padding-left:21px;">{@render issueKey(t.issue_key)} <span class="text-muted">{t.issue_summary}</span></div></td>
                    <td class="right text-muted">{t.prev_hours_logged.toFixed(1)}</td>
                    <td class="right">{t.new_hours_logged.toFixed(1)}</td>
                    <td class="right {deltaClass(t.hours_delta)}">{signed(t.hours_delta)}</td>
                  </tr>
                {/each}
              {/if}
            {/each}
          </tbody>
        </table>
      </div>
    {/if}

    {#if selectedRefreshLog.zero_log_members && selectedRefreshLog.zero_log_members.length > 0}
      <div>
        <h3 class="text-sm font-semibold">No hours logged</h3>
        {@render zeroMembers(selectedRefreshLog.zero_log_members)}
      </div>
    {/if}
  </Modal>
{/if}

{#if showAutoRefreshModal && snapshot}
  <Modal title="Daily refresh" hint="{snapshot.name}, {formatSprintRange(snapshot.start_date, snapshot.end_date)}" width={460} onclose={() => (showAutoRefreshModal = false)}>
    <p class="flex items-center gap-2 text-sm text-muted">
      {@render scheduleBadge()}
      {#if snapshotActiveStatus === 'active'}
        Refreshes can run today.
      {:else if snapshotActiveStatus === 'upcoming'}
        Refreshes start on {snapshot.start_date}.
      {:else}
        This snapshot ended on {snapshot.end_date}, so refreshes have stopped.
      {/if}
    </p>
    <label class="check"><input type="checkbox" bind:checked={editAutoRefreshEnabled} /> Refresh from Jira every day</label>
    {#if editAutoRefreshEnabled}
      <div class="form-group">
        <label class="label" for="modal-auto-time">Time ({timezoneLabel()})</label>
        <input id="modal-auto-time" type="time" class="input" style="width:auto; align-self:flex-start;" bind:value={editAutoRefreshTime} />
      </div>
    {/if}
    {#if snapshot.next_run_at}<p class="help">Next run: {formatDateTime(snapshot.next_run_at)}</p>{/if}
    {#if autoRefreshNotice}<Alert tone="success">{autoRefreshNotice}</Alert>{/if}
    {#if autoRefreshError}<Alert>{autoRefreshError}</Alert>{/if}
    {#snippet footer()}
      <button class="btn btn-ghost" style="margin-right:auto;" onclick={triggerAutoRefreshTest} disabled={runningAutoRefreshNow}>{runningAutoRefreshNow ? 'Running…' : 'Run now'}</button>
      <button class="btn btn-secondary" onclick={() => (showAutoRefreshModal = false)}>Cancel</button>
      <button
        class="btn btn-primary"
        onclick={async () => {
          await saveAutoRefreshSchedule();
          if (!autoRefreshError) showAutoRefreshModal = false;
        }}
        disabled={savingAutoRefresh}
      >{savingAutoRefresh ? 'Saving…' : 'Save'}</button>
    {/snippet}
  </Modal>
{/if}

<style>
  .section-title { font-size: 14px; font-weight: 600; }
  .toolbar { display: flex; align-items: center; flex-wrap: wrap; gap: 12px; padding: 12px 20px; border-bottom: 1px solid var(--c-border); }
  .toolbar .grow { min-width: 200px; }
  .person { display: inline-flex; align-items: center; gap: 6px; padding-right: 8px; font-size: 13px; color: var(--c-text); }
  .plain { background: none; border: none; padding: 0; font: inherit; text-align: left; }
  .chevron { display: inline-flex; color: var(--c-text-3); transition: transform var(--t); }
  .chevron.open { transform: rotate(90deg); }

  .person-row + .person-row { border-top: 1px solid var(--c-border); }
  .person-head { display: flex; align-items: center; gap: 12px; padding-right: 20px; }
  .person-head:hover { background: var(--c-bg); }
  .person-toggle { flex: 1; min-width: 0; display: flex; align-items: center; gap: 14px; padding: 13px 0 13px 20px; background: none; border: none; font-size: 14px; text-align: left; }
  .person-toggle:focus-visible { outline-offset: -2px; }
  .pct { display: inline-block; min-width: 36px; text-align: right; font-size: 12px; color: var(--c-text-3); }
  .person-detail { padding: 12px 0; background: var(--c-bg); border-top: 1px solid var(--c-border); }

  .badge.toggle { cursor: pointer; }
  .badge.toggle:hover { box-shadow: inset 0 0 0 1px currentColor; }

  .history-layout { display: grid; grid-template-columns: minmax(0, 1fr) 320px; gap: 20px; align-items: start; }
  .chart { display: block; max-width: 100%; margin-top: 12px; font-size: 11px; font-variant-numeric: tabular-nums; }
  .hit, .pick { cursor: pointer; }
  .pick.selected td { background: var(--c-primary-lt); }
  .diff { display: inline-block; min-width: 34px; font-size: 12px; }
  .avatars { display: inline-flex; align-items: center; gap: 3px; }
  .detail { position: sticky; top: 76px; display: flex; flex-direction: column; gap: 20px; padding: 20px; }
  .detail h3 { font-size: 13px; font-weight: 600; margin-bottom: 8px; }
  .detail dl { display: grid; grid-template-columns: repeat(4, 1fr); gap: 8px; }
  .detail dt { font-size: 12px; color: var(--c-text-3); }
  .detail dd { font-size: 16px; font-weight: 600; }
  .change { display: flex; align-items: center; gap: 8px; padding: 5px 0; font-size: 13px; }
  .facts { display: grid; grid-template-columns: auto 1fr; gap: 4px 20px; font-size: 13px; }
  .facts dt { color: var(--c-text-2); }
  .bleed { margin: 0 -20px; border-top: 1px solid var(--c-border); }
  .sub td { background: var(--c-bg); font-size: 12px; }

  @media (max-width: 1024px) {
    .history-layout { grid-template-columns: minmax(0, 1fr); }
    .detail { position: static; }
  }
</style>
