<script lang="ts">
  import Alert from '$lib/components/Alert.svelte';
  import ForecastAdvice from '$lib/components/ForecastAdvice.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import SprintSnapshot from '$lib/components/SprintSnapshot.svelte';
  import { dailyRefresh } from '$lib/forecast';
  import { timezoneLabel } from '$lib/schedule';
  import { page } from '$app/stores';
  import { formatDay } from '$lib/format';
  import { untrack } from 'svelte';
  import { goto } from '$app/navigation';
  import { api, type CapacityPlan, type TeamMate, type TeamMember, type Sprint, type CapacitySummary, type Forecast } from '$lib/api';

  const teamID = $derived($page.params.id as string);
  const cpID = $derived($page.params.cpid);
  const isNew = $derived(cpID === 'new');

  let cp = $state<CapacityPlan>({
    id: '', team_id: teamID, name: '', status: 'draft',
    hours_per_sp: 8, productive_hours: 6, loading_factor: 0.75,
    created_at: '', updated_at: '', members: [], sprints: []
  });
  let summary = $state<CapacitySummary | null>(null);
  let loading = $state(!isNew);
  let saving = $state(false);
  let summaryLoading = $state(false);
  let error = $state('');
  let expandedSprints = $state<Set<string>>(new Set());

  // Snapshots and what was delivered
  let forecast = $state<Forecast | null>(null);
  let jiraConfigured = $state(false);
  let withSnapshot = $state(true); // create one along with a new sprint
  let creatingSnapshots = $state(false);
  const unlinkedSprints = $derived((cp.sprints || []).filter(s => !s.snapshot_id));
  // The first sprint of this plan that hasn't started is the one still being planned.
  const nextSprint = $derived(
    forecast?.sprints.find(s => s.plan_id === cp.id && s.state === 'upcoming')
      ?? forecast?.sprints.find(s => s.plan_id === cp.id && s.state === 'active')
  );

  // Add person form
  let newMemberName = $state('');
  let newMemberRole = $state('');
  let newMemberUtil = $state(100);

  // Add sprint form  
  let newSprintName = $state('');
  let newSprintStart = $state('');
  let newSprintEnd = $state('');
  let showAddSprint = $state(false);
  let showAddMember = $state(false);

  // Team mates not yet in this plan. Plan members only store a name, so match on that.
  let teamMates = $state<TeamMate[]>([]);
  let addingMates = $state(false);
  const nameKey = (name: string) => name.trim().toLowerCase();
  let missingMates = $derived.by(() => {
    const taken = new Set((cp.members || []).map(m => nameKey(m.name)));
    return teamMates.filter(m => !taken.has(nameKey(m.name)));
  });

  // Percentage display helper for loading factor (stored internally as decimal e.g. 0.75)
  let loadingFactorPct = $derived(Math.round((cp.loading_factor || 0.75) * 100));

  function updateLoadingFactorPct(val: number) {
    if (isNaN(val) || val <= 0) val = 75;
    if (val > 100) val = 100;
    cp.loading_factor = val / 100.0;
  }
  // Edit sprint state
  let editingSprintId = $state<string | null>(null);
  let editSprintName = $state('');
  let editSprintStart = $state('');
  let editSprintEnd = $state('');
  let savingSprint = $state(false);

  // SvelteKit reuses this component when going from /capacity/new to /capacity/<id>,
  // so load whenever the plan ID changes rather than only on mount.
  $effect(() => {
    const team = teamID!;
    const id = cpID!;
    if (id !== 'new') untrack(() => load(team, id));
  });

  async function load(team: string, id: string) {
    loading = true;
    error = '';
    summary = null;
    teamMates = [];
    forecast = null;
    try {
      cp = await api.capacity.get(team, id);
      // The plan is still usable if the team mate list can't be loaded
      teamMates = await api.teams.mates.list(team).catch(() => []);
      jiraConfigured = await api.teams.get(team).then(t => !!t.jira_url && !!t.jira_token_set, () => false);
      // Expand first sprint by default
      if (cp.sprints?.length) expandedSprints = new Set([cp.sprints[0].id]);
      await refreshSummary();
    } catch (e: any) { error = e.message; }
    finally { loading = false; }
  }

  async function refreshSummary() {
    if (isNew || !cp.id) return;
    summaryLoading = true;
    try {
      summary = await api.capacity.summary(teamID, cp.id);
      forecast = await api.capacity.forecast(teamID);
    } catch {}
    finally { summaryLoading = false; }
  }

  async function reloadLinks() {
    cp = await api.capacity.get(teamID, cp.id);
    await refreshSummary();
  }

  async function createMissingSnapshots() {
    creatingSnapshots = true;
    error = '';
    try {
      // One at a time: each one reads from Jira
      for (const s of unlinkedSprints) {
        await api.capacity.createSnapshot(teamID, cp.id, s.id, dailyRefresh());
      }
    } catch (e: any) {
      error = e.message;
    } finally {
      await reloadLinks();
      creatingSnapshots = false;
    }
  }

  async function saveVelocity() {
    if (!cp.id) return;
    await api.capacity.update(teamID, cp.id, {
      name: cp.name, status: cp.status,
      hours_per_sp: cp.hours_per_sp,
      productive_hours: cp.productive_hours,
      loading_factor: cp.loading_factor
    });
    await refreshSummary();
  }

  async function finalize() {
    saving = true;
    try {
      if (isNew) {
        const created = await api.capacity.create(teamID, {
          name: cp.name || 'New Capacity Plan',
          hours_per_sp: cp.hours_per_sp,
          productive_hours: cp.productive_hours,
          loading_factor: cp.loading_factor
        });
        goto(`/teams/${teamID}/capacity/${created.id}`);
      } else {
        await api.capacity.update(teamID, cp.id, { ...cp, status: 'active' });
        goto(`/teams/${teamID}`);
      }
    } catch (e: any) {
      error = e.message;
    } finally {
      saving = false;
    }
  }

  async function addMember() {
    console.log("Adding member: ", teamID, cp.id, newMemberName, newMemberRole, newMemberUtil);
    if (!newMemberName.trim() || !cp.id) return;
    let util = Number(newMemberUtil);
    if (isNaN(util) || util < 0) util = 0;
    if (util > 100) util = 100;
    cp = await api.capacity.addMember(teamID, cp.id, {
      name: newMemberName.trim(), role: newMemberRole.trim(), utilization_pct: util
    });
    newMemberName = ''; newMemberRole = ''; newMemberUtil = 100;
    showAddMember = false;
    await refreshSummary();
  }

  async function addAllTeamMates() {
    if (!cp.id) return;
    addingMates = true;
    error = '';
    try {
      // One at a time so members keep the team mate list's order
      for (const m of missingMates) {
        cp = await api.capacity.addMember(teamID!, cp.id, {
          name: m.name.trim(), role: m.role || '', utilization_pct: 100
        });
      }
    } catch (e: any) {
      error = e.message;
    } finally {
      addingMates = false;
      await refreshSummary();
    }
  }

  async function updateMemberUtil(m: TeamMember, val: number) {
    if (isNaN(val) || val < 0) val = 0;
    if (val > 100) val = 100;
    m.utilization_pct = val;
    await api.capacity.updateMember(teamID, cp.id, m.id, m);
    await refreshSummary();
  }

  async function deleteMember(mID: string) {
    cp = await api.capacity.deleteMember(teamID, cp.id, mID) as CapacityPlan;
    await refreshSummary();
  }

  async function addSprint() {
    console.log("Adding sprint: ", teamID, cp.id, newSprintName, newSprintStart, newSprintEnd);
    if (!newSprintStart || !newSprintEnd || !cp.id) return;
    if (newSprintEnd <= newSprintStart) {
      error = 'Sprint end date must be after start date';
      return;
    }
    error = '';
    cp = await api.capacity.addSprint(teamID, cp.id, {
      name: newSprintName || undefined,
      start_date: newSprintStart, end_date: newSprintEnd
    });
    // Ensure sorted in client as well
    if (cp.sprints) {
      cp.sprints.sort((a, b) => (a.start_date || '').localeCompare(b.start_date || ''));
    }
    const addedSprint = cp.sprints?.find(s => s.start_date === newSprintStart && (!newSprintName || s.name === newSprintName));
    if (addedSprint) {
      expandedSprints = new Set([...expandedSprints, addedSprint.id]);
    }
    newSprintName = ''; newSprintStart = ''; newSprintEnd = '';
    showAddSprint = false;
    if (addedSprint && jiraConfigured && withSnapshot) {
      try {
        await api.capacity.createSnapshot(teamID, cp.id, addedSprint.id, dailyRefresh());
      } catch (e: any) {
        error = `${addedSprint.name} was added, but its snapshot was not created: ${e.message}`;
      }
      await reloadLinks();
    } else {
      await refreshSummary();
    }
  }

  function startEditSprint(sprint: Sprint, e?: Event) {
    if (e) e.stopPropagation();
    editingSprintId = sprint.id;
    editSprintName = sprint.name;
    editSprintStart = sprint.start_date;
    editSprintEnd = sprint.end_date;
  }

  function cancelEditSprint(e?: Event) {
    if (e) e.stopPropagation();
    editingSprintId = null;
    editSprintName = '';
    editSprintStart = '';
    editSprintEnd = '';
  }

  async function saveSprint(sID: string, e?: Event) {
    if (e) e.stopPropagation();
    if (!editSprintStart || !editSprintEnd || !cp.id) return;
    if (editSprintEnd <= editSprintStart) {
      error = 'Sprint end date must be after start date';
      return;
    }
    error = '';
    savingSprint = true;
    try {
      cp = await api.capacity.updateSprint(teamID, cp.id, sID, {
        name: editSprintName.trim() || undefined,
        start_date: editSprintStart,
        end_date: editSprintEnd
      });
      if (cp.sprints) {
        cp.sprints.sort((a, b) => (a.start_date || '').localeCompare(b.start_date || ''));
      }
      editingSprintId = null;
      await refreshSummary();
    } catch (err: any) {
      error = err.message;
    } finally {
      savingSprint = false;
    }
  }

  async function deleteSprint(sID: string) {
    cp = await api.capacity.deleteSprint(teamID, cp.id, sID) as CapacityPlan;
    await refreshSummary();
  }

  async function upsertLeave(sID: string, mID: string, val: number) {
    await api.capacity.upsertLeave(teamID, cp.id, sID, mID, val);
    await refreshSummary();
  }

  function getLeave(sprint: Sprint, mID: string): number {
    return sprint.leaves?.find(l => l.member_id === mID)?.leaves ?? 0;
  }

  function toggleSprint(id: string) {
    const s = new Set(expandedSprints);
    s.has(id) ? s.delete(id) : s.add(id);
    expandedSprints = s;
  }

  async function createAndContinue() {
    if (!cp.name.trim()) { error = 'Plan name is required'; return; }
    saving = true;
    try {
      const created = await api.capacity.create(teamID, {
        name: cp.name, hours_per_sp: cp.hours_per_sp,
        productive_hours: cp.productive_hours, loading_factor: cp.loading_factor
      });
      goto(`/teams/${teamID}/capacity/${created.id}`);
    } catch (e: any) {
      error = e.message;
    } finally { saving = false; }
  }
</script>

<svelte:head>
  <title>{isNew ? 'New Capacity Plan' : cp.name} – Scrumy</title>
</svelte:head>

<!-- Top bar -->
<div class="editor-bar">
  <div class="flex items-center gap-3">
    <a href="/teams/{teamID}" class="btn-icon" aria-label="Back to team" title="Back"><Icon name="arrow-left" /></a>
    <h1>{isNew ? 'New Capacity Plan' : cp.name}</h1>
  </div>
  <div class="flex gap-2">
    <a href="/teams/{teamID}" class="btn btn-secondary">Cancel</a>
    {#if isNew}
      <button type="button" class="btn btn-primary" onclick={createAndContinue} disabled={saving || !cp.name.trim()}>
        {saving ? 'Creating…' : 'Continue'}
      </button>
    {:else}
      <button type="button" class="btn btn-primary" onclick={finalize} disabled={saving}>
        {saving ? 'Saving…' : 'Finalize plan'}
      </button>
    {/if}
  </div>
</div>

{#if error}
  <div class="editor-error"><Alert>{error}</Alert></div>
{/if}

<div class="editor-page wide fade-in">

  {#if isNew}
    <!-- Name + Velocity for new teams -->
    <div class="card clip">
      <div class="card-header"><h2>Plan details</h2></div>
      <div class="card-body stack" style="gap:16px;">
        <div class="form-group">
          <label class="label" for="team-name">Capacity Plan Name</label>
          <input id="team-name" class="input" bind:value={cp.name} placeholder="e.g. Mid-Quarter Revision" />
        </div>
        <div class="grid-3">
          <div class="form-group">
            <label class="label" for="hpsp">Hours Per Story Point</label>
            <input id="hpsp" type="number" class="input" bind:value={cp.hours_per_sp} min="0.5" step="0.5" />
          </div>
          <div class="form-group">
            <label class="label" for="proh">Avg. Productive Hours / Day</label>
            <input id="proh" type="number" class="input" bind:value={cp.productive_hours} min="1" step="0.5" />
          </div>
          <div class="form-group">
            <label class="label" for="lf">Loading Factor (%)</label>
            <input
              id="lf"
              type="number"
              class="input"
              value={loadingFactorPct}
              min="1"
              max="100"
              step="1"
              oninput={e => updateLoadingFactorPct(Number((e.target as HTMLInputElement).value))}
            />
            <span class="text-xs text-muted">e.g. 75 = 75%</span>
          </div>
        </div>
      </div>
    </div>
  {:else if loading}
    <div class="loading editor-page"><span class="spinner"></span> Loading…</div>
  {:else}
    <!-- LEFT/RIGHT layout for edit mode -->
    <div class="plan-layout">
      <div class="stack" style="gap:20px; min-width:0;">

        <!-- People Section -->
        <div class="card clip">
          <div class="card-header">
            <h2>People</h2>
            <div class="flex gap-2">
              {#if missingMates.length > 0}
                <button type="button" class="btn btn-ghost btn-sm" onclick={addAllTeamMates} disabled={addingMates}>
                  {addingMates ? 'Adding…' : `Add all team mates (${missingMates.length})`}
                </button>
              {/if}
              <button type="button" class="btn btn-ghost btn-sm" onclick={() => showAddMember = !showAddMember}><Icon name="plus" size={14} /> Add person</button>
            </div>
          </div>
          {#if showAddMember}
            <div class="inline-form">
              <div class="form-group" style="flex:2;min-width:150px;">
                <label class="label">Name</label>
                <input class="input" bind:value={newMemberName} placeholder="e.g. Sarah Connor" />
              </div>
              <div class="form-group" style="flex:1;min-width:100px;">
                <label class="label">Role</label>
                <input class="input" bind:value={newMemberRole} placeholder="Developer" />
              </div>
              <div class="form-group" style="width:100px;">
                <label class="label">Utilization %</label>
                <input type="number" class="input" bind:value={newMemberUtil} min="0" max="100" />
              </div>
              <div class="flex gap-2">
                <button type="button" class="btn btn-secondary btn-sm" onclick={() => { showAddMember=false; newMemberName=''; }}>Cancel</button>
                <button type="button" class="btn btn-primary btn-sm" onclick={addMember} disabled={!newMemberName.trim()}>Add</button>
              </div>
            </div>
          {/if}
          <table class="table">
            <thead>
              <tr>
                <th>Name</th>
                <th>Role</th>
                <th style="width:140px;">Utilization (%)</th>
                <th style="width:50px;"></th>
              </tr>
            </thead>
            <tbody>
              {#if !cp.members?.length}
                <tr><td colspan="4" style="text-align:center;color:var(--c-text-3);padding:20px;">No members yet. Add a person above.</td></tr>
              {:else}
                {#each cp.members as m (m.id)}
                  <tr>
                    <td class="font-medium">{m.name}</td>
                    <td class="text-muted">{m.role || '—'}</td>
                    <td>
                      <input
                        type="number"
                        class="input input-sm right num"
                        style="width:80px;"
                        value={m.utilization_pct}
                        min="0" max="100"
                        onchange={e => updateMemberUtil(m, Number((e.target as HTMLInputElement).value))}
                      />
                    </td>
                    <td>
                      <button type="button" class="btn-icon danger" onclick={() => deleteMember(m.id)} aria-label="Remove" title="Remove"><Icon name="x" /></button>
                    </td>
                  </tr>
                {/each}
              {/if}
            </tbody>
          </table>
        </div>

        <!-- Sprints & leaves -->
        <div class="card clip">
          <div class="card-header">
            <h2>Sprints & leaves</h2>
            <div class="flex gap-2 wrap">
              {#if jiraConfigured && unlinkedSprints.length > 0}
                <button type="button" class="btn btn-ghost btn-sm" onclick={createMissingSnapshots} disabled={creatingSnapshots}
                  title="Named after each sprint, refreshed daily at 23:00 {timezoneLabel()} while it runs">
                  {creatingSnapshots ? 'Creating…' : `Create missing snapshots (${unlinkedSprints.length})`}
                </button>
              {/if}
              <button type="button" class="btn btn-ghost btn-sm" onclick={() => showAddSprint = !showAddSprint}><Icon name="plus" size={14} /> Add sprint</button>
            </div>
          </div>

          {#if showAddSprint}
            <div class="inline-form">
              <div class="form-group" style="flex:1;min-width:140px;">
                <label class="label">Sprint Name (optional)</label>
                <input class="input" bind:value={newSprintName} placeholder="Sprint 24" />
              </div>
              <div class="form-group">
                <label class="label">Start Date</label>
                <input type="date" class="input" bind:value={newSprintStart} />
              </div>
              <div class="form-group">
                <label class="label">End Date</label>
                <input type="date" class="input" bind:value={newSprintEnd} />
              </div>
              <div class="flex gap-2">
                <button type="button" class="btn btn-secondary btn-sm" onclick={() => { showAddSprint=false; }}>Cancel</button>
                <button type="button" class="btn btn-primary btn-sm" onclick={addSprint} disabled={!newSprintStart || !newSprintEnd}>Add</button>
              </div>
              {#if jiraConfigured}
                <label class="check" style="flex-basis:100%;">
                  <input type="checkbox" bind:checked={withSnapshot} />
                  Create a Jira snapshot with this name, refreshed daily at 23:00 {timezoneLabel()}
                </label>
              {/if}
            </div>
          {/if}

          <div style="display:flex;flex-direction:column;gap:0;">
            {#if !cp.sprints?.length}
              <div class="empty-state"><p>No sprints yet. Add a sprint above.</p></div>
            {:else}
              {#each cp.sprints as sprint (sprint.id)}
                <div class="sprint">
                  {#if editingSprintId === sprint.id}
                    <!-- Edit sprint inline form -->
                    <div class="inline-form">
                      <div class="form-group" style="flex:1;min-width:140px;margin-bottom:0;">
                        <label class="label">Sprint Name</label>
                        <input class="input" bind:value={editSprintName} placeholder="e.g. Sprint 24" />
                      </div>
                      <div class="form-group" style="margin-bottom:0;">
                        <label class="label">Start Date</label>
                        <input type="date" class="input" bind:value={editSprintStart} />
                      </div>
                      <div class="form-group" style="margin-bottom:0;">
                        <label class="label">End Date</label>
                        <input type="date" class="input" bind:value={editSprintEnd} />
                      </div>
                      <div class="flex gap-2">
                        <button type="button" class="btn btn-secondary btn-sm" onclick={cancelEditSprint} disabled={savingSprint}>Cancel</button>
                        <button type="button" class="btn btn-primary btn-sm" onclick={(e) => saveSprint(sprint.id, e)} disabled={savingSprint || !editSprintStart || !editSprintEnd}>
                          {savingSprint ? 'Saving…' : 'Save'}
                        </button>
                      </div>
                    </div>
                  {:else}
                    <!-- Sprint header -->
                    <div
                      role="button"
                      tabindex="0"
                      class="sprint-head"
                      onclick={() => toggleSprint(sprint.id)}
                      onkeydown={(e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); toggleSprint(sprint.id); } }}
                    >
                      <div class="flex items-center gap-3">
                        <span class="chevron" class:open={expandedSprints.has(sprint.id)}><Icon name="chevron-right" /></span>
                        <span class="font-medium">{sprint.name}</span>
                      </div>
                      <div class="flex items-center gap-3">
                        <span class="text-sm text-muted">{formatDay(sprint.start_date)} – {formatDay(sprint.end_date)}</span>
                        <button type="button" class="btn-icon" onclick={(e) => startEditSprint(sprint, e)} aria-label="Edit {sprint.name}" title="Edit"><Icon name="pencil" /></button>
                      </div>
                    </div>
                  {/if}

                  {#if expandedSprints.has(sprint.id)}
                    <div style="padding:0 0 16px;">
                      {#if forecast}
                        <SprintSnapshot teamID={teamID!} cpID={cp.id} {sprint} {forecast} {jiraConfigured}
                          onchange={reloadLinks} onerror={(m) => (error = m)} />
                      {/if}
                      <table class="table" >
                        <thead>
                          <tr>
                            <th>Name</th>
                            <th style="width:140px;text-align:right;">Leaves (Days)</th>
                          </tr>
                        </thead>
                        <tbody>
                          {#if !cp.members?.length}
                            <tr><td colspan="2" style="color:var(--c-text-3);font-size:13px;">Add team members first.</td></tr>
                          {:else}
                            {#each cp.members as m (m.id)}
                              <tr>
                                <td>{m.name}</td>
                                <td style="text-align:right;">
                                  <input
                                    type="number"
                                    class="input input-sm right num"
                                    style="width:80px;"
                                    value={getLeave(sprint, m.id)}
                                    min="0" step="0.5"
                                    onchange={e => upsertLeave(sprint.id, m.id, Number((e.target as HTMLInputElement).value))}
                                  />
                                </td>
                              </tr>
                            {/each}
                          {/if}
                        </tbody>
                      </table>
                      <div class="flex justify-end gap-2" style="padding:12px 20px 0;">
                        <button type="button" class="btn btn-danger btn-sm" onclick={() => deleteSprint(sprint.id)}>Remove sprint</button>
                      </div>
                    </div>
                  {/if}
                </div>
              {/each}
            {/if}
          </div>
        </div>

        {#if forecast && nextSprint}
          <ForecastAdvice {forecast} sprint={nextSprint} />
        {/if}

        <!-- Summary -->
        {#if summary}
          <div class="card clip">
            <div class="card-header">
              <h2>Summary</h2>
              <span class="flex items-center gap-3">
                <span class="text-xs text-faint">Updates as you edit</span>
                <a class="btn btn-ghost btn-sm" href="/teams/{teamID}/forecast">Planned vs delivered <Icon name="arrow-right" size={13} /></a>
              </span>
            </div>
            <div style="overflow-x:auto;">
              <table class="table">
                <thead>
                  <tr>
                    <th>Sprint</th>
                    <th>Gross days</th>
                    <th>Leaves</th>
                    <th>Net days</th>
                    <th>Loaded days</th>
                    <th>Target SP</th>
                    <th>Thin</th>
                    <th>Stretch</th>
                  </tr>
                </thead>
                <tbody>
                  {#each summary.sprints as ss (ss.sprint_id)}
                    <tr>
                      <td class="font-medium">{ss.sprint_name}</td>
                      <td>{ss.gross_person_days}</td>
                      <td>{ss.leaves}</td>
                      <td>{ss.net_person_days}</td>
                      <td>{ss.loaded_person_days}</td>
                      <td class="text-primary font-semibold">{ss.target_sp}</td>
                      <td>{ss.thin_target}</td>
                      <td>{ss.stretch_target}</td>
                    </tr>
                  {/each}
                  {#if summary.totals}
                    <tr class="total-row">
                      <td>Total</td>
                      <td>{summary.totals.gross_person_days}</td>
                      <td>{summary.totals.leaves}</td>
                      <td>{summary.totals.net_person_days}</td>
                      <td>{summary.totals.loaded_person_days}</td>
                      <td class="text-primary">{summary.totals.target_sp}</td>
                      <td>{summary.totals.thin_target}</td>
                      <td>{summary.totals.stretch_target}</td>
                    </tr>
                  {/if}
                </tbody>
              </table>
            </div>
          </div>
        {/if}

      </div>

      <!-- Velocity Sidebar -->
      <div class="card velocity">
        <div class="card-header"><h2>Velocity</h2></div>
        <div class="card-body stack" style="gap:16px;">
          <div class="form-group">
            <label class="label" for="prhd">Avg. Productive Hours / Day</label>
            <input id="prhd" type="number" class="input" bind:value={cp.productive_hours} min="1" max="24" step="0.5" onchange={saveVelocity} />
          </div>
          <div class="form-group">
            <label class="label" for="hpsp2">Hours per Story Point</label>
            <input id="hpsp2" type="number" class="input" bind:value={cp.hours_per_sp} min="0.5" step="0.5" onchange={saveVelocity} />
          </div>
          <div class="form-group">
            <label class="label" for="lf2">Loading Factor (%)</label>
            <input
              id="lf2"
              type="number"
              class="input"
              value={loadingFactorPct}
              min="1"
              max="100"
              step="1"
              oninput={e => updateLoadingFactorPct(Number((e.target as HTMLInputElement).value))}
              onchange={saveVelocity}
            />
            <span class="text-xs text-muted">Accounts for meetings, ceremonies, and standard overhead (e.g. 75 = 75%).</span>
          </div>
        </div>
      </div>
    </div>
  {/if}
</div>

<style>
  .plan-layout { display: grid; grid-template-columns: minmax(0, 1fr) 280px; gap: 20px; align-items: start; }
  .velocity { position: sticky; top: 128px; }
  .inline-form { display: flex; flex-wrap: wrap; align-items: flex-end; gap: 10px; padding: 14px 20px; background: var(--c-bg); border-bottom: 1px solid var(--c-border); }
  .sprint-head { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 10px 20px; cursor: pointer; user-select: none; }
  .sprint-head:hover { background: var(--c-bg); }
  .sprint-head:focus-visible { outline-offset: -2px; }
  .sprint + .sprint { border-top: 1px solid var(--c-border); }
  .chevron { display: inline-flex; color: var(--c-text-3); transition: transform var(--t); }
  .chevron.open { transform: rotate(90deg); }
  @media (max-width: 960px) {
    .plan-layout { grid-template-columns: minmax(0, 1fr); }
    .velocity { position: static; }
  }
</style>
