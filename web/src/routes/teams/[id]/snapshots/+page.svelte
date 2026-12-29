<script lang="ts">
  import Alert from '$lib/components/Alert.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import Modal from '$lib/components/Modal.svelte';
  import SearchInput from '$lib/components/SearchInput.svelte';
  import SnapshotFields from '$lib/components/SnapshotFields.svelte';
  import { localScheduleTime, scheduleFields, timezoneLabel } from '$lib/schedule';
  import { page } from '$app/stores';
  import { onMount } from 'svelte';
  import { api, type JiraSnapshot, type Team, type AutoRefreshJobInfo, type JiraAutoRefreshAudit } from '$lib/api';

  const teamID = $derived($page.params.id as string);

  let team = $state<Team | null>(null);
  let snapshots = $state<JiraSnapshot[]>([]);
  let autoRefreshJobs = $state<AutoRefreshJobInfo[]>([]);
  let audits = $state<JiraAutoRefreshAudit[]>([]);
  let loading = $state(true);
  let error = $state('');
  let notice = $state('');

  // Active Tab: 'snapshots' | 'jobs' | 'audits'
  let activeTab = $state<'snapshots' | 'jobs' | 'audits'>('snapshots');

  // Filters State for Snapshots
  let searchQuery = $state('');
  let startDateFilter = $state('');
  let endDateFilter = $state('');

  // Filters State for Audits
  let auditSnapshotFilter = $state('');
  let auditStatusFilter = $state('all');

  // Action states
  let runningJobId = $state<string | null>(null);
  let togglingJobId = $state<string | null>(null);

  async function loadData() {
    loading = true;
    error = '';
    try {
      const [p, sn] = await Promise.all([
        api.teams.get(teamID),
        api.jira.listSnapshots(teamID)
      ]);
      team = p;
      snapshots = sn;

      // If user is admin, load jobs and audits
      if (p.is_admin) {
        await refreshJobsAndAudits();
      }
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  }

  async function refreshJobsAndAudits() {
    try {
      const [jobsData, auditsData] = await Promise.all([
        api.jira.getAutoRefreshJobs(teamID),
        api.jira.getAutoRefreshAudits(teamID)
      ]);
      autoRefreshJobs = jobsData;
      audits = auditsData;
    } catch (e: any) {
      console.error('Failed to load auto-refresh data:', e);
    }
  }

  onMount(loadData);

  // Derived filtered snapshots list
  const filteredSnapshots = $derived.by(() => {
    return snapshots.filter(s => {
      if (searchQuery.trim()) {
        const query = searchQuery.trim().toLowerCase();
        if (!s.name.toLowerCase().includes(query)) return false;
      }
      if (startDateFilter) {
        if (s.start_date < startDateFilter) return false;
      }
      if (endDateFilter) {
        if (s.end_date > endDateFilter) return false;
      }
      return true;
    });
  });

  // Derived filtered audits list
  const filteredAudits = $derived.by(() => {
    return audits.filter(a => {
      if (auditSnapshotFilter && a.snapshot_id !== auditSnapshotFilter) return false;
      if (auditStatusFilter !== 'all' && a.status !== auditStatusFilter) return false;
      return true;
    });
  });

  const enabledJobsCount = $derived(autoRefreshJobs.filter(j => j.auto_refresh_enabled).length);
  const activeJobsCount = $derived(autoRefreshJobs.filter(j => j.auto_refresh_enabled && j.date_status === 'active').length);

  async function deleteSnapshot(id: string) {
    if (!confirm('Are you sure you want to delete this snapshot?')) return;
    try {
      await api.jira.deleteSnapshot(teamID, id);
      snapshots = snapshots.filter(s => s.id !== id);
      autoRefreshJobs = autoRefreshJobs.filter(j => j.snapshot_id !== id);
      notice = 'Snapshot deleted successfully.';
    } catch (e: any) {
      alert(`Failed to delete snapshot: ${e.message}`);
    }
  }

  // Edit Snapshot Modal state
  let activeEditSnapshot = $state<JiraSnapshot | null>(null);
  let editSnapshotName = $state('');
  let editSnapshotStart = $state('');
  let editSnapshotEnd = $state('');
  let editSnapshotAutoRefresh = $state(false);
  let editSnapshotAutoRefreshTime = $state('09:00');
  let updatingSnapshot = $state(false);
  let editSnapshotError = $state('');

  function openEditSnapshot(s: JiraSnapshot) {
    activeEditSnapshot = s;
    editSnapshotName = s.name;
    editSnapshotStart = s.start_date;
    editSnapshotEnd = s.end_date;
    editSnapshotAutoRefresh = !!s.auto_refresh_enabled;
    editSnapshotAutoRefreshTime = localScheduleTime(s);
    editSnapshotError = '';
  }

  async function saveEditedSnapshot() {
    if (!activeEditSnapshot) return;
    if (!editSnapshotName.trim() || !editSnapshotStart || !editSnapshotEnd) {
      editSnapshotError = 'Name, start date, and end date are required';
      return;
    }
    updatingSnapshot = true;
    editSnapshotError = '';
    try {
      const updated = await api.jira.updateSnapshot(teamID, activeEditSnapshot.id, {
        name: editSnapshotName.trim(),
        start_date: editSnapshotStart,
        end_date: editSnapshotEnd,
        auto_refresh_enabled: editSnapshotAutoRefresh,
        ...scheduleFields(editSnapshotAutoRefreshTime, activeEditSnapshot),
      });
      snapshots = snapshots.map(s => s.id === updated.id ? updated : s);
      activeEditSnapshot = null;
      await refreshJobsAndAudits();
      notice = 'Snapshot and auto-refresh settings saved.';
    } catch (e: any) {
      editSnapshotError = e.message;
    } finally {
      updatingSnapshot = false;
    }
  }

  // Quick toggle/disable auto-refresh from Jobs view
  async function toggleAutoRefreshJob(job: AutoRefreshJobInfo) {
    togglingJobId = job.snapshot_id;
    error = '';
    notice = '';
    try {
      if (job.auto_refresh_enabled) {
        await api.jira.disableAutoRefresh(teamID, job.snapshot_id);
        notice = `Auto-refresh disabled for "${job.snapshot_name}".`;
      } else {
        await api.jira.updateAutoRefresh(teamID, job.snapshot_id, {
          auto_refresh_enabled: true,
          ...scheduleFields(localScheduleTime(job), job),
        });
        notice = `Auto-refresh enabled for "${job.snapshot_name}" (daily at ${localScheduleTime(job)} ${timezoneLabel()}).`;
      }
      await refreshJobsAndAudits();
      const sn = await api.jira.listSnapshots(teamID);
      snapshots = sn;
    } catch (e: any) {
      error = e.message;
    } finally {
      togglingJobId = null;
    }
  }

  // Trigger immediate run for an auto-refresh job
  async function runJobNow(job: AutoRefreshJobInfo) {
    runningJobId = job.snapshot_id;
    error = '';
    notice = '';
    try {
      const res = await api.jira.runAutoRefresh(teamID, job.snapshot_id);
      notice = `Refreshed "${job.snapshot_name}": ${res.audit.message}`;
      await refreshJobsAndAudits();
      const sn = await api.jira.listSnapshots(teamID);
      snapshots = sn;
    } catch (e: any) {
      error = `Run failed for "${job.snapshot_name}": ${e.message}`;
    } finally {
      runningJobId = null;
    }
  }

  function viewSnapshotAudits(snapshotId: string) {
    auditSnapshotFilter = snapshotId;
    auditStatusFilter = 'all';
    activeTab = 'audits';
  }

  function clearFilters() {
    searchQuery = '';
    startDateFilter = '';
    endDateFilter = '';
  }

  function formatDate(iso?: string) {
    try {
      if (!iso) return '—';
      const datePart = iso.includes('T') ? iso.split('T')[0] : iso.split(' ')[0];
      const parts = datePart.split('-');
      if (parts.length !== 3) return iso;
      const [year, month, day] = parts;
      const date = new Date(Number(year), Number(month) - 1, Number(day));
      return date.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
    } catch { return iso || '—'; }
  }

  function formatDateTime(iso?: string) {
    try {
      if (!iso) return '—';
      const date = new Date(iso);
      if (isNaN(date.getTime())) return iso;
      return date.toLocaleString('en-US', {
        month: 'short',
        day: 'numeric',
        year: 'numeric',
        hour: 'numeric',
        minute: '2-digit',
        hour12: true
      });
    } catch { return iso || '—'; }
  }
</script>

<svelte:head>
  <title>Jira Snapshots – Scrumy</title>
</svelte:head>

{#snippet windowBadge(status: string)}
  {#if status === 'active'}
    <span class="badge badge-success">Active</span>
  {:else if status === 'upcoming'}
    <span class="badge badge-warning">Upcoming</span>
  {:else}
    <span class="badge">Ended</span>
  {/if}
{/snippet}

{#snippet resultBadge(status?: string, message?: string)}
  <span class="badge cap {status === 'success' ? 'badge-success' : status === 'failed' ? 'badge-danger' : ''}" title={message}>{status || 'skipped'}</span>
{/snippet}

<div class="page-content fade-in">
  {#if loading}
    <div class="loading"><span class="spinner"></span> Loading snapshots…</div>
  {/if}

  {#if team}
    <a href="/teams/{teamID}" class="back-link"><Icon name="arrow-left" size={14} /> {team.name}</a>
    <div class="page-header">
      <div>
        <h1 class="text-2xl font-semibold">Jira snapshots</h1>
        <p>Issues and worklogs captured for each sprint.</p>
      </div>
      {#if team.is_admin}
        <a href="/teams/{teamID}?create_snapshot=true" class="btn btn-primary"><Icon name="plus" /> New snapshot</a>
      {/if}
    </div>

    {#if team.is_admin}
      <div class="tabs">
        <button class="tab-btn" class:active={activeTab === 'snapshots'} onclick={() => (activeTab = 'snapshots')}>All Snapshots<span class="count">{snapshots.length}</span></button>
        <button class="tab-btn" class:active={activeTab === 'jobs'} onclick={() => (activeTab = 'jobs')}>Auto-Refresh Jobs<span class="count">{enabledJobsCount}</span></button>
        <button class="tab-btn" class:active={activeTab === 'audits'} onclick={() => (activeTab = 'audits')}>Refresh Log<span class="count">{audits.length}</span></button>
      </div>
    {/if}
  {/if}

  {#if error || notice}
    <div class="stack" style="margin-bottom:16px;">
      {#if error}<Alert ondismiss={() => (error = '')}>{error}</Alert>{/if}
      {#if notice}<Alert tone="success" ondismiss={() => (notice = '')}>{notice}</Alert>{/if}
    </div>
  {/if}

  {#if team}
    {#if activeTab === 'snapshots'}
      <div class="filters">
        <SearchInput bind:value={searchQuery} placeholder="Search snapshots" />
        <label class="check text-muted">From <input class="input" type="date" bind:value={startDateFilter} /></label>
        <label class="check text-muted">To <input class="input" type="date" bind:value={endDateFilter} /></label>
        {#if searchQuery || startDateFilter || endDateFilter}
          <button class="btn btn-ghost" onclick={clearFilters}>Clear</button>
        {/if}
      </div>

      <div class="card clip">
        {#each filteredSnapshots as s (s.id)}
          <div class="row">
            <div class="row-main">
              <a class="row-title" href="/teams/{teamID}/snapshots/{s.id}">{s.name}</a>
              <div class="row-meta">
                <span>{formatDate(s.start_date)} – {formatDate(s.end_date)}</span>
                <span>{s.all_worklogs ? 'All worklogs' : 'Worklogs in range'}</span>
                {#if s.last_auto_refreshed_at}<span>Refreshed {formatDateTime(s.last_auto_refreshed_at)}</span>{/if}
              </div>
            </div>
            {#if s.auto_refresh_enabled}
              <span class="flex items-center gap-1 text-xs text-muted nowrap"><Icon name="clock" size={13} /> Daily, {localScheduleTime(s)} {timezoneLabel()}</span>
            {/if}
            {#if team.is_admin}
              <div class="row-actions">
                <button class="btn-icon" onclick={() => openEditSnapshot(s)} aria-label="Edit {s.name}" title="Edit"><Icon name="pencil" /></button>
                <button class="btn-icon danger" onclick={() => deleteSnapshot(s.id)} aria-label="Delete {s.name}" title="Delete"><Icon name="trash" /></button>
              </div>
            {/if}
          </div>
        {:else}
          <div class="empty-state">
            {#if searchQuery || startDateFilter || endDateFilter}
              <p>No snapshots match these filters.</p>
              <button class="btn btn-secondary btn-sm" onclick={clearFilters}>Clear filters</button>
            {:else}
              <p>No snapshots yet.</p>
            {/if}
          </div>
        {/each}
      </div>
    {:else if activeTab === 'jobs'}
      <div class="stack">
        <div class="flex items-center justify-between wrap gap-3">
          <p class="text-sm text-muted">
            {enabledJobsCount} of {autoRefreshJobs.length} snapshots refresh daily; {activeJobsCount} {activeJobsCount === 1 ? 'is' : 'are'} running now.
            Refreshes stop when a snapshot's end date passes.
          </p>
          <button class="btn btn-secondary btn-sm" onclick={refreshJobsAndAudits}><Icon name="refresh" size={13} /> Reload</button>
        </div>
        <div class="card clip">
          {#if autoRefreshJobs.length === 0}
            <div class="empty-state">No snapshots yet.</div>
          {:else}
            <div class="table-wrap">
              <table class="table">
                <thead>
                  <tr><th>Snapshot</th><th>Dates</th><th>Schedule</th><th>Next run</th><th>Last run</th><th><span class="sr">Actions</span></th></tr>
                </thead>
                <tbody>
                  {#each autoRefreshJobs as job (job.snapshot_id)}
                    <tr>
                      <td><a href="/teams/{teamID}/snapshots/{job.snapshot_id}" class="font-medium">{job.snapshot_name}</a></td>
                      <td class="nowrap">{formatDate(job.start_date)} – {formatDate(job.end_date)} {@render windowBadge(job.date_status)}</td>
                      <td class="nowrap">
                        {#if job.auto_refresh_enabled}Daily, {localScheduleTime(job)} {timezoneLabel()}{:else}<span class="text-faint">Off</span>{/if}
                      </td>
                      <td class="nowrap">
                        {#if !job.auto_refresh_enabled || (job.date_status !== 'expired' && !job.next_run_at)}
                          <span class="text-faint">—</span>
                        {:else if job.date_status === 'expired'}
                          <span class="text-faint">Stopped</span>
                        {:else}
                          {formatDateTime(job.next_run_at?.toString())}
                        {/if}
                      </td>
                      <td class="nowrap">
                        {#if job.last_auto_refreshed_at}
                          {formatDateTime(job.last_auto_refreshed_at?.toString())}
                          {@render resultBadge(job.last_auto_refresh_status, job.last_auto_refresh_msg)}
                        {:else}
                          <span class="text-faint">Never</span>
                        {/if}
                      </td>
                      <td>
                        <div class="flex gap-2 justify-end">
                          <button class="btn btn-ghost btn-xs" onclick={() => viewSnapshotAudits(job.snapshot_id)}>Log</button>
                          <button class="btn btn-secondary btn-xs" onclick={() => runJobNow(job)} disabled={runningJobId === job.snapshot_id}>
                            {runningJobId === job.snapshot_id ? 'Running…' : 'Run now'}
                          </button>
                          <button class="btn btn-secondary btn-xs" onclick={() => toggleAutoRefreshJob(job)} disabled={togglingJobId === job.snapshot_id}>
                            {job.auto_refresh_enabled ? 'Turn off' : 'Turn on'}
                          </button>
                        </div>
                      </td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {/if}
        </div>
      </div>
    {:else if activeTab === 'audits'}
      <div class="filters">
        <select class="input" aria-label="Snapshot" bind:value={auditSnapshotFilter}>
          <option value="">All snapshots</option>
          {#each snapshots as s}
            <option value={s.id}>{s.name}</option>
          {/each}
        </select>
        <select class="input" aria-label="Status" bind:value={auditStatusFilter}>
          <option value="all">Any result</option>
          <option value="success">Success</option>
          <option value="failed">Failed</option>
          <option value="skipped">Skipped</option>
        </select>
        {#if auditSnapshotFilter || auditStatusFilter !== 'all'}
          <button class="btn btn-ghost" onclick={() => { auditSnapshotFilter = ''; auditStatusFilter = 'all'; }}>Clear</button>
        {/if}
        <button class="btn btn-secondary" style="margin-left:auto;" onclick={refreshJobsAndAudits}><Icon name="refresh" size={13} /> Reload</button>
      </div>

      <div class="card clip">
        {#if filteredAudits.length === 0}
          <div class="empty-state">{audits.length === 0 ? 'No refreshes logged yet.' : 'No log entries match these filters.'}</div>
        {:else}
          <div class="table-wrap">
            <table class="table">
              <thead>
                <tr><th>When</th><th>Snapshot</th><th>Trigger</th><th>Result</th><th>Details</th><th class="right">Duration</th></tr>
              </thead>
              <tbody>
                {#each filteredAudits as audit (audit.id)}
                  <tr>
                    <td class="nowrap">{formatDateTime(audit.triggered_at)}</td>
                    <td><a href="/teams/{teamID}/snapshots/{audit.snapshot_id}" class="font-medium">{audit.snapshot_name || 'Snapshot'}</a></td>
                    <td><span class="cap" style="display:block;">{audit.trigger_type}</span></td>
                    <td>{@render resultBadge(audit.status)}</td>
                    <td>
                      {audit.message}
                      {#if audit.status === 'success'}
                        <div class="text-xs text-faint">
                          {audit.prev_story_points} → {audit.new_story_points} SP · {audit.prev_hours_logged.toFixed(1)} → {audit.new_hours_logged.toFixed(1)} h
                        </div>
                      {/if}
                    </td>
                    <td class="right text-faint">{audit.duration_ms ? `${audit.duration_ms} ms` : '—'}</td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
        {/if}
      </div>
    {/if}
  {/if}
</div>

{#if activeEditSnapshot}
  <Modal title="Edit snapshot" onclose={() => (activeEditSnapshot = null)}>
    <SnapshotFields
      bind:name={editSnapshotName}
      bind:start={editSnapshotStart}
      bind:end={editSnapshotEnd}
      bind:autoRefresh={editSnapshotAutoRefresh}
      bind:time={editSnapshotAutoRefreshTime}
    />
    {#if editSnapshotError}<Alert>{editSnapshotError}</Alert>{/if}
    {#snippet footer()}
      <button class="btn btn-secondary" onclick={() => (activeEditSnapshot = null)} disabled={updatingSnapshot}>Cancel</button>
      <button class="btn btn-primary" onclick={saveEditedSnapshot} disabled={updatingSnapshot}>{updatingSnapshot ? 'Saving…' : 'Save changes'}</button>
    {/snippet}
  </Modal>
{/if}
