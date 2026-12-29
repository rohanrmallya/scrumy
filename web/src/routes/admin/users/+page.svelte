<script lang="ts">
  import Alert from '$lib/components/Alert.svelte';
  import Avatar from '$lib/components/Avatar.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import SearchInput from '$lib/components/SearchInput.svelte';
  import { localScheduleTime, timezoneLabel } from '$lib/schedule';
  import { onMount } from 'svelte';
  import {
    api,
    type ManagedUser,
    type BulkRefreshResponse,
    type SnapshotRefreshResult,
    type AutoRefreshJobInfo,
    type JiraAutoRefreshAudit,
  } from '$lib/api';
  import { user } from '$lib/auth';
  import { signed } from '$lib/format';

  let activeTab = $state<'users' | 'operations' | 'autorefresh'>('users');
  let users = $state<ManagedUser[]>([]);
  let loading = $state(true);
  let error = $state('');
  let notice = $state('');

  // Auto-Refresh state
  let autoRefreshJobs = $state<AutoRefreshJobInfo[]>([]);
  let autoRefreshAudits = $state<JiraAutoRefreshAudit[]>([]);
  let loadingAutoRefresh = $state(false);
  let autoRefreshFilterStatus = $state<string>('all');
  let autoRefreshSearch = $state<string>('');
  let disablingJobId = $state<string>('');
  let runningJobId = $state<string>('');

  function formatDateTime(utcString?: string) {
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

  async function loadAutoRefreshData() {
    loadingAutoRefresh = true;
    try {
      const [jobs, audits] = await Promise.all([
        api.admin.getAutoRefreshJobs(),
        api.admin.getAutoRefreshAudits()
      ]);
      autoRefreshJobs = jobs || [];
      autoRefreshAudits = audits || [];
    } catch (e: any) {
      error = `Failed to load auto-refresh data: ${e.message}`;
    } finally {
      loadingAutoRefresh = false;
    }
  }

  async function disableJob(job: AutoRefreshJobInfo) {
    if (!confirm(`Disable daily auto-refresh for "${job.snapshot_name}" in project "${job.team_name}"?`)) return;
    disablingJobId = job.snapshot_id;
    error = '';
    notice = '';
    try {
      await api.admin.disableAutoRefresh(job.snapshot_id);
      notice = `Auto-refresh disabled for "${job.snapshot_name}" (${job.team_name})`;
      await loadAutoRefreshData();
    } catch (e: any) {
      error = `Failed to disable auto-refresh: ${e.message}`;
    } finally {
      disablingJobId = '';
    }
  }

  async function runJobNow(job: AutoRefreshJobInfo) {
    if (!confirm(`Trigger immediate auto-refresh for "${job.snapshot_name}" (${job.team_name})?`)) return;
    runningJobId = job.snapshot_id;
    error = '';
    notice = '';
    try {
      const { audit } = await api.admin.runAutoRefresh(job.snapshot_id);
      if (audit.status === 'success') {
        notice = `Auto-refresh executed successfully for "${job.snapshot_name}" (${audit.duration_ms} ms).`;
      } else if (audit.status === 'skipped') {
        notice = `Auto-refresh skipped for "${job.snapshot_name}": ${audit.message}`;
      } else {
        error = `Auto-refresh ${audit.status} for "${job.snapshot_name}": ${audit.message || 'Error occurred'}`;
      }
      await loadAutoRefreshData();
    } catch (e: any) {
      error = `Failed to run auto-refresh: ${e.message}`;
    } finally {
      runningJobId = '';
    }
  }

  const filteredJobs = $derived.by(() => {
    let list = autoRefreshJobs;
    if (autoRefreshSearch.trim()) {
      const q = autoRefreshSearch.trim().toLowerCase();
      list = list.filter(j =>
        (j.snapshot_name || '').toLowerCase().includes(q) ||
        (j.team_name || '').toLowerCase().includes(q)
      );
    }
    return list;
  });

  const filteredAudits = $derived.by(() => {
    let list = autoRefreshAudits;
    if (autoRefreshFilterStatus !== 'all') {
      list = list.filter(a => a.status === autoRefreshFilterStatus);
    }
    if (autoRefreshSearch.trim()) {
      const q = autoRefreshSearch.trim().toLowerCase();
      list = list.filter(a =>
        (a.snapshot_name || '').toLowerCase().includes(q) ||
        (a.team_name || '').toLowerCase().includes(q) ||
        (a.message || '').toLowerCase().includes(q)
      );
    }
    return list;
  });

  const activeJobsCount = $derived(autoRefreshJobs.filter(j => j.date_status === 'active').length);
  const upcomingJobsCount = $derived(autoRefreshJobs.filter(j => j.date_status === 'upcoming').length);
  const expiredJobsCount = $derived(autoRefreshJobs.filter(j => j.date_status === 'expired').length);

  // Create form
  let newUsername = $state('');
  let newPassword = $state('');
  let newRole = $state('user');
  let creating = $state(false);

  // Reset-password inline state: userID -> new password
  let resetPasswords: Record<string, string> = $state({});
  let resetting: Record<string, boolean> = $state({});

  // Adding user to all teams state
  let addingToAll: Record<string, boolean> = $state({});

  // Bulk operations tab state
  let bulkSelectedUsername = $state('');
  let bulkAddingAdmin = $state(false);

  let bulkRefreshing = $state(false);
  let bulkRefreshResult = $state<BulkRefreshResponse | null>(null);

  async function load() {
    loading = true;
    error = '';
    try {
      users = await api.users.list();
      if (users.length > 0 && !bulkSelectedUsername) {
        bulkSelectedUsername = users[0].username;
      }
      api.admin.getAutoRefreshJobs().then(jobs => { autoRefreshJobs = jobs || []; }).catch(() => {});
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  }

  onMount(load);

  async function createUser(e: Event) {
    e.preventDefault();
    error = '';
    notice = '';
    if (!newUsername.trim() || !newPassword) return;
    creating = true;
    try {
      const u = await api.users.create({ username: newUsername.trim(), password: newPassword, role: newRole });
      users = [...users, u].sort((a, b) => a.username.localeCompare(b.username));
      newUsername = '';
      newPassword = '';
      newRole = 'user';
      notice = `User "${u.username}" created`;
    } catch (e: any) {
      error = e.message;
    } finally {
      creating = false;
    }
  }

  async function resetPassword(id: string) {
    const pw = (resetPasswords[id] || '').trim();
    error = '';
    notice = '';
    if (!pw) {
      error = 'Enter a new password first';
      return;
    }
    resetting[id] = true;
    try {
      await api.users.resetPassword(id, pw);
      resetPasswords[id] = '';
      notice = 'Password updated — user sessions were signed out';
    } catch (e: any) {
      error = e.message;
    } finally {
      resetting[id] = false;
    }
  }

  async function changeRole(u: ManagedUser, role: string) {
    if (u.role === role) return;
    error = '';
    notice = '';
    try {
      const updated = await api.users.updateRole(u.id, role);
      users = users.map(x => x.id === u.id ? updated : x);
      notice = `Role for "${u.username}" set to ${role}`;
    } catch (e: any) {
      error = e.message;
    }
  }

  async function deleteUser(u: ManagedUser) {
    if (!confirm(`Delete user "${u.username}"?`)) return;
    error = '';
    notice = '';
    try {
      await api.users.delete(u.id);
      users = users.filter(x => x.id !== u.id);
      notice = `User "${u.username}" deleted`;
    } catch (e: any) {
      error = e.message;
    }
  }

  async function addAdminToAllProjects(username: string, userId?: string) {
    error = '';
    notice = '';
    if (userId) addingToAll[userId] = true;
    bulkAddingAdmin = true;
    try {
      const res = await api.admin.addAdminToAllTeams(username);
      notice = `Added "${username}" as admin to all ${res.total_teams} project(s) (${res.added} newly added).`;
    } catch (e: any) {
      error = `Failed to add admin: ${e.message}`;
    } finally {
      if (userId) addingToAll[userId] = false;
      bulkAddingAdmin = false;
    }
  }

  async function refreshAllSnapshots() {
    if (!confirm('Refresh snapshots across all projects now? This will query Jira for each configured project.')) return;
    error = '';
    notice = '';
    bulkRefreshing = true;
    try {
      const res = await api.admin.refreshAllSnapshots();
      bulkRefreshResult = res;
      notice = `Snapshot refresh completed: ${res.refreshed} refreshed, ${res.skipped} skipped, ${res.failed} failed out of ${res.total} total snapshot(s).`;
    } catch (e: any) {
      error = `Failed to refresh snapshots: ${e.message}`;
    } finally {
      bulkRefreshing = false;
    }
  }
</script>

<svelte:head>
  <title>Admin console – Scrumy</title>
</svelte:head>

{#snippet resultBadge(status?: string, message?: string)}
  <span class="badge cap {status === 'success' || status === 'refreshed' ? 'badge-success' : status === 'skipped' ? '' : 'badge-danger'}" title={message}>{status}</span>
{/snippet}

<div class="page-content fade-in">
  <a href="/" class="back-link"><Icon name="arrow-left" size={14} /> Teams</a>
  <h1 class="text-2xl font-semibold">Admin console</h1>

  {#if $user && $user.role !== 'admin'}
    <div style="margin-top:16px;"><Alert>You need super admin access to open this page.</Alert></div>
  {:else}
    <div class="tabs" style="margin-top:12px;">
      <button class="tab-btn" class:active={activeTab === 'users'} onclick={() => (activeTab = 'users')}>Users<span class="count">{users.length}</span></button>
      <button class="tab-btn" class:active={activeTab === 'operations'} onclick={() => (activeTab = 'operations')}>Bulk Operations</button>
      <button class="tab-btn" class:active={activeTab === 'autorefresh'} onclick={() => { activeTab = 'autorefresh'; loadAutoRefreshData(); }}>Auto-Refresh</button>
    </div>

    <div class="stack" style="gap:20px;">
      {#if error}<Alert ondismiss={() => (error = '')}>{error}</Alert>{/if}
      {#if notice}<Alert tone="success" ondismiss={() => (notice = '')}>{notice}</Alert>{/if}

      {#if activeTab === 'users'}
        <section class="card">
          <div class="card-header"><h2>Add a user</h2></div>
          <form onsubmit={createUser} class="card-body flex wrap gap-3" style="align-items:flex-end;">
            <div class="form-group grow" style="min-width:180px;">
              <label class="label" for="nu">Username</label>
              <input id="nu" class="input" bind:value={newUsername} placeholder="e.g. jane" required autocomplete="off" />
            </div>
            <div class="form-group grow" style="min-width:180px;">
              <label class="label" for="np">Password</label>
              <input id="np" type="password" class="input" bind:value={newPassword} placeholder="At least 4 characters" required autocomplete="new-password" />
            </div>
            <div class="form-group">
              <label class="label" for="nr">Role</label>
              <select id="nr" class="input" bind:value={newRole}>
                <option value="user">User</option>
                <option value="admin">Admin</option>
              </select>
            </div>
            <button type="submit" class="btn btn-primary" style="height:36px;" disabled={creating}>{creating ? 'Adding…' : 'Add user'}</button>
          </form>
        </section>

        <section class="card clip">
          {#if loading}
            <div class="loading" style="padding:24px;"><span class="spinner"></span> Loading users…</div>
          {:else if users.length === 0}
            <div class="empty-state">No users found.</div>
          {:else}
            <div class="table-wrap">
              <table class="table">
                <thead>
                  <tr><th>User</th><th>Role</th><th>Created</th><th>Reset password</th><th><span class="sr">Actions</span></th></tr>
                </thead>
                <tbody>
                  {#each users as u (u.id)}
                    {@const isSelf = $user?.id === u.id}
                    <tr>
                      <td class="nowrap">
                        <span class="flex items-center gap-3">
                          <Avatar name={u.username} />
                          <span class="font-medium">{u.username}</span>
                          {#if u.is_super_admin}<span class="badge">Super admin</span>{/if}
                          {#if isSelf}<span class="badge badge-primary">You</span>{/if}
                        </span>
                      </td>
                      <td>
                        <select
                          class="input input-sm"
                          style="width:auto;"
                          aria-label="Role for {u.username}"
                          value={u.role}
                          disabled={u.is_super_admin || isSelf}
                          onchange={(e) => changeRole(u, e.currentTarget.value)}
                        >
                          <option value="user">User</option>
                          <option value="admin">Admin</option>
                        </select>
                      </td>
                      <td class="text-muted nowrap">{u.created_at ? new Date(u.created_at).toLocaleDateString() : '—'}</td>
                      <td>
                        <div class="flex gap-2">
                          <input
                            type="password"
                            class="input input-sm"
                            style="width:150px;"
                            aria-label="New password for {u.username}"
                            placeholder="New password"
                            value={resetPasswords[u.id] || ''}
                            oninput={(e) => resetPasswords[u.id] = e.currentTarget.value}
                            autocomplete="new-password"
                          />
                          <button class="btn btn-secondary btn-sm" onclick={() => resetPassword(u.id)} disabled={!!resetting[u.id] || !resetPasswords[u.id]}>
                            {resetting[u.id] ? 'Saving…' : 'Set'}
                          </button>
                        </div>
                      </td>
                      <td>
                        <div class="row-actions" style="justify-content:flex-end;">
                          <button class="btn btn-ghost btn-sm" onclick={() => addAdminToAllProjects(u.username, u.id)} disabled={addingToAll[u.id]} title="Make {u.username} an admin of every team">
                            {addingToAll[u.id] ? 'Adding…' : 'Add to all teams'}
                          </button>
                          <button
                            class="btn-icon danger"
                            onclick={() => deleteUser(u)}
                            disabled={u.is_super_admin || isSelf}
                            style={u.is_super_admin || isSelf ? 'visibility:hidden;' : ''}
                            aria-label="Delete {u.username}"
                            title="Delete"
                          ><Icon name="trash" /></button>
                        </div>
                      </td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {/if}
        </section>
      {:else if activeTab === 'operations'}
        <section class="card clip">
          <div class="card-body flex items-center justify-between wrap gap-3">
            <div>
              <h2 class="font-semibold">Refresh every snapshot</h2>
              <p class="text-sm text-muted">Fetches the latest issues and worklogs for every team connected to Jira.</p>
            </div>
            <button class="btn btn-primary" onclick={refreshAllSnapshots} disabled={bulkRefreshing}>
              {#if bulkRefreshing}<span class="spinner"></span> Refreshing…{:else}<Icon name="refresh" /> Refresh all{/if}
            </button>
          </div>
          {#if bulkRefreshResult}
            <p class="num text-sm" style="padding:0 20px 16px;">
              {bulkRefreshResult.total} snapshots:
              <span class="text-success">{bulkRefreshResult.refreshed} refreshed</span>,
              {bulkRefreshResult.skipped} skipped,
              <span class={bulkRefreshResult.failed > 0 ? 'text-danger' : ''}>{bulkRefreshResult.failed} failed</span>
            </p>
            <div class="table-wrap" style="border-top:1px solid var(--c-border);">
              <table class="table">
                <thead><tr><th>Team</th><th>Snapshot</th><th>Result</th><th>Details</th></tr></thead>
                <tbody>
                  {#each bulkRefreshResult.results as r}
                    <tr>
                      <td>{r.team_name}</td>
                      <td><a href="/teams/{r.team_id}/snapshots/{r.snapshot_id}" class="font-medium">{r.snapshot_name}</a></td>
                      <td>{@render resultBadge(r.status)}</td>
                      <td class={r.error ? 'text-danger' : 'text-muted'}>{r.error || 'Up to date'}</td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {/if}
        </section>

        <section class="card">
          <div class="card-body flex items-center justify-between wrap gap-3">
            <div>
              <h2 class="font-semibold">Add an admin to every team</h2>
              <p class="text-sm text-muted">Applies to teams that exist now, not ones created later.</p>
            </div>
            <div class="flex gap-2 wrap">
              <select class="input" style="width:auto;" aria-label="User" bind:value={bulkSelectedUsername}>
                {#each users as u}
                  <option value={u.username}>{u.username} ({u.is_super_admin ? 'super admin' : u.role})</option>
                {/each}
              </select>
              <button class="btn btn-secondary" style="height:36px;" onclick={() => addAdminToAllProjects(bulkSelectedUsername)} disabled={bulkAddingAdmin || !bulkSelectedUsername}>
                {bulkAddingAdmin ? 'Adding…' : 'Add to all teams'}
              </button>
            </div>
          </div>
        </section>
      {:else if activeTab === 'autorefresh'}
        <div class="stats">
          <div class="stat"><p class="stat-label">Daily refreshes on</p><p class="stat-value">{autoRefreshJobs.length}</p></div>
          <div class="stat"><p class="stat-label">Active today</p><p class="stat-value">{activeJobsCount}</p></div>
          <div class="stat"><p class="stat-label">Upcoming</p><p class="stat-value">{upcomingJobsCount}</p></div>
          <div class="stat"><p class="stat-label">Ended</p><p class="stat-value">{expiredJobsCount}</p></div>
        </div>

        <section class="card clip">
          <div class="card-header">
            <h2>Schedules<span class="count">{filteredJobs.length}</span></h2>
            <div class="flex gap-2">
              <SearchInput bind:value={autoRefreshSearch} placeholder="Search team or snapshot" small />
              <button class="btn btn-secondary btn-sm" onclick={loadAutoRefreshData} disabled={loadingAutoRefresh}><Icon name="refresh" size={13} /> Reload</button>
            </div>
          </div>
          {#if loadingAutoRefresh && autoRefreshJobs.length === 0}
            <div class="loading" style="padding:24px;"><span class="spinner"></span> Loading schedules…</div>
          {:else if filteredJobs.length === 0}
            <div class="empty-state">{autoRefreshSearch.trim() ? `Nothing matches “${autoRefreshSearch}”.` : 'No snapshot has daily refresh turned on.'}</div>
          {:else}
            <div class="table-wrap">
              <table class="table">
                <thead>
                  <tr><th>Snapshot</th><th>Dates</th><th>Time</th><th>Next run</th><th>Last run</th><th><span class="sr">Actions</span></th></tr>
                </thead>
                <tbody>
                  {#each filteredJobs as job (job.snapshot_id)}
                    <tr>
                      <td class="nowrap">
                        <a href="/teams/{job.team_id}/snapshots/{job.snapshot_id}" class="font-medium">{job.snapshot_name}</a>
                        <a href="/teams/{job.team_id}" class="text-xs text-faint" style="display:block;">{job.team_name}</a>
                      </td>
                      <td class="nowrap">
                        {job.start_date} – {job.end_date}
                        {#if job.date_status === 'active'}
                          <span class="badge badge-success">Active</span>
                        {:else if job.date_status === 'upcoming'}
                          <span class="badge badge-warning">Upcoming</span>
                        {:else}
                          <span class="badge">Ended</span>
                        {/if}
                      </td>
                      <td class="nowrap">{localScheduleTime(job)} {timezoneLabel()}</td>
                      <td class="nowrap">{formatDateTime(job.next_run_at)}</td>
                      <td class="nowrap">
                        {#if job.last_auto_refreshed_at}
                          {formatDateTime(job.last_auto_refreshed_at)}
                          {@render resultBadge(job.last_auto_refresh_status, job.last_auto_refresh_msg)}
                        {:else}
                          <span class="text-faint">Never</span>
                        {/if}
                      </td>
                      <td>
                        <div class="flex gap-2 justify-end">
                          <button class="btn btn-secondary btn-xs" onclick={() => runJobNow(job)} disabled={runningJobId === job.snapshot_id}>{runningJobId === job.snapshot_id ? 'Running…' : 'Run now'}</button>
                          <button class="btn btn-secondary btn-xs" onclick={() => disableJob(job)} disabled={disablingJobId === job.snapshot_id}>{disablingJobId === job.snapshot_id ? 'Turning off…' : 'Turn off'}</button>
                        </div>
                      </td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {/if}
        </section>

        <section class="card clip">
          <div class="card-header">
            <h2>Refresh log<span class="count">{filteredAudits.length}</span></h2>
            <div class="segmented">
              {#each [['all', 'All'], ['success', 'Success'], ['skipped', 'Skipped'], ['failed', 'Failed']] as [value, label]}
                <button class:active={autoRefreshFilterStatus === value} aria-pressed={autoRefreshFilterStatus === value} onclick={() => (autoRefreshFilterStatus = value)}>{label}</button>
              {/each}
            </div>
          </div>
          {#if loadingAutoRefresh && autoRefreshAudits.length === 0}
            <div class="loading" style="padding:24px;"><span class="spinner"></span> Loading log…</div>
          {:else if filteredAudits.length === 0}
            <div class="empty-state">No log entries.</div>
          {:else}
            <div class="table-wrap">
              <table class="table">
                <thead>
                  <tr><th>When</th><th>Snapshot</th><th>Trigger</th><th>Result</th><th class="right">Hours</th><th class="right">Points</th><th>Details</th><th class="right">Duration</th></tr>
                </thead>
                <tbody>
                  {#each filteredAudits as a (a.id)}
                    <tr>
                      <td class="nowrap">{formatDateTime(a.triggered_at)}</td>
                      <td class="nowrap">
                        <a href="/teams/{a.team_id}/snapshots/{a.snapshot_id}" class="font-medium">{a.snapshot_name || a.snapshot_id}</a>
                        <a href="/teams/{a.team_id}" class="text-xs text-faint" style="display:block;">{a.team_name || a.team_id}</a>
                      </td>
                      <td><span class="cap" style="display:block;">{a.trigger_type}</span></td>
                      <td>{@render resultBadge(a.status)}</td>
                      <td class="right">{a.status === 'success' ? signed(a.new_hours_logged - a.prev_hours_logged) : '—'}</td>
                      <td class="right">{a.status === 'success' ? signed(a.new_story_points - a.prev_story_points, 0) : '—'}</td>
                      <td class="text-muted truncate" style="max-width:280px;" title={a.message || ''}>{a.message || '—'}</td>
                      <td class="right text-faint nowrap">{a.duration_ms} ms</td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {/if}
        </section>
      {/if}
    </div>
  {/if}
</div>
