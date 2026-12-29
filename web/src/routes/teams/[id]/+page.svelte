<script lang="ts">
  import Alert from '$lib/components/Alert.svelte';
  import Avatar from '$lib/components/Avatar.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import JqlGuide from '$lib/components/JqlGuide.svelte';
  import Modal from '$lib/components/Modal.svelte';
  import SearchInput from '$lib/components/SearchInput.svelte';
  import SnapshotFields from '$lib/components/SnapshotFields.svelte';
  import { localScheduleTime, scheduleFields, timezoneLabel } from '$lib/schedule';
  import { page } from '$app/stores';
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { api, type Team, type TeamMate, type CapacityPlan, type Presentation, type JiraSnapshot, type JiraSettings, type Sprint } from '$lib/api';
  import { user } from '$lib/auth';
  import { formatDay } from '$lib/format';
  import UserJourney from '$lib/components/UserJourney.svelte';

  const teamID = $derived($page.params.id);

  let team = $state<Team | null>(null);
  let capacityPlans = $state<CapacityPlan[]>([]);
  let presentations = $state<Presentation[]>([]);
  let snapshots = $state<JiraSnapshot[]>([]);
  let mates = $state<TeamMate[]>([]);
  let loading = $state(true);
  let error = $state('');

  let newAdminUsername = $state('');
  let addingAdmin = $state(false);
  let addingUsername = $state<string | null>(null);
  let removingUsername = $state<string | null>(null);
  let adminError = $state('');
  let adminNotice = $state('');

  // Admin user search (add flow) + client-side filter for current admins
  let adminSearchQuery = $state('');
  let adminSearchResults = $state<{ id: string; username: string }[]>([]);
  let searchingUsers = $state(false);
  let showUserDropdown = $state(false);
  let searchTimer: ReturnType<typeof setTimeout> | null = null;
  let adminFilter = $state('');

  const currentAdmins = $derived(team?.admins ?? []);
  const adminSet = $derived(new Set(currentAdmins));
  const filteredAdmins = $derived(
    adminFilter.trim()
      ? currentAdmins.filter(a => a.toLowerCase().includes(adminFilter.trim().toLowerCase()))
      : currentAdmins
  );

  // Tab switcher
  let activeTab = $state<'overview' | 'mates' | 'settings'>('overview');

  // Team Mates state
  let mateFilter = $state('');
  let showAddMateModal = $state(false);
  let editingMate = $state<TeamMate | null>(null);
  let mateName = $state('');
  let mateEmail = $state('');
  let mateRole = $state('');
  let mateJiraID = $state('');
  let savingMate = $state(false);
  let mateFormError = $state('');
  let bulkAddingMates = $state(false);

  const filteredMates = $derived(
    mateFilter.trim()
      ? mates.filter(m =>
          m.name.toLowerCase().includes(mateFilter.trim().toLowerCase()) ||
          m.email.toLowerCase().includes(mateFilter.trim().toLowerCase()) ||
          (m.role && m.role.toLowerCase().includes(mateFilter.trim().toLowerCase())) ||
          (m.username && m.username.toLowerCase().includes(mateFilter.trim().toLowerCase()))
        )
      : mates
  );

  const snapshotContributors = $derived.by(() => {
    const map = new Map<string, { name: string; email: string; jira_account_id: string }>();
    for (const s of snapshots) {
      const list = [...(s.data?.leaderboard || []), ...(s.data?.leaderboard_all || [])];
      for (const item of list) {
        if (!item.author_name) continue;
        const key = (item.author_email || item.author_name).toLowerCase().trim();
        if (!map.has(key)) {
          map.set(key, {
            name: item.author_name,
            email: item.author_email || '',
            jira_account_id: item.author_account_id || '',
          });
        }
      }
    }
    return Array.from(map.values());
  });

  const unaddedContributors = $derived.by(() => {
    const mateEmails = new Set(mates.map(m => m.email.toLowerCase().trim()).filter(Boolean));
    const mateNames = new Set(mates.map(m => m.name.toLowerCase().trim()));
    return snapshotContributors.filter(c => {
      if (c.email && mateEmails.has(c.email.toLowerCase().trim())) return false;
      if (mateNames.has(c.name.toLowerCase().trim())) return false;
      return true;
    });
  });

  function openAddMateModal(prefill?: { name: string; email: string; jira_account_id: string }) {
    editingMate = null;
    mateName = prefill?.name || '';
    mateEmail = prefill?.email || '';
    mateRole = '';
    mateJiraID = prefill?.jira_account_id || '';
    mateFormError = '';
    showAddMateModal = true;
  }

  function openEditMateModal(m: TeamMate) {
    editingMate = m;
    mateName = m.name;
    mateEmail = m.email || '';
    mateRole = m.role || '';
    mateJiraID = m.jira_account_id || '';
    mateFormError = '';
    showAddMateModal = true;
  }

  async function saveMate() {
    if (!mateName.trim()) {
      mateFormError = 'Name is required';
      return;
    }
    savingMate = true;
    mateFormError = '';
    try {
      if (editingMate) {
        const updated = await api.teams.mates.update(teamID, editingMate.id, {
          name: mateName.trim(),
          email: mateEmail.trim(),
          role: mateRole.trim(),
          jira_account_id: mateJiraID.trim(),
        });
        mates = mates.map(m => m.id === updated.id ? updated : m);
      } else {
        const created = await api.teams.mates.add(teamID, {
          name: mateName.trim(),
          email: mateEmail.trim(),
          role: mateRole.trim(),
          jira_account_id: mateJiraID.trim(),
        });
        mates = [...mates, created];
      }
      showAddMateModal = false;
    } catch (e: any) {
      mateFormError = e.message;
    } finally {
      savingMate = false;
    }
  }

  async function deleteMate(m: TeamMate) {
    if (!confirm(`Are you sure you want to remove ${m.name} from this team?`)) return;
    try {
      await api.teams.mates.delete(teamID, m.id);
      mates = mates.filter(x => x.id !== m.id);
    } catch (e: any) {
      alert(`Failed to remove team mate: ${e.message}`);
    }
  }

  async function addAllSnapshotContributors() {
    if (unaddedContributors.length === 0) return;
    bulkAddingMates = true;
    try {
      await api.teams.mates.bulkAdd(teamID, unaddedContributors.map(c => ({
        name: c.name,
        email: c.email,
        jira_account_id: c.jira_account_id,
      })));
      mates = await api.teams.mates.list(teamID);
    } catch (e: any) {
      alert(`Failed to add contributors: ${e.message}`);
    } finally {
      bulkAddingMates = false;
    }
  }

  // Jira Config Form
  let jiraURL = $state('');
  let jiraUser = $state('');
  let jiraToken = $state('');
  let jiraJQL = $state('');
  let jiraSPField = $state('');
  let jiraInsecure = $state(false);
  let jiraTokenSet = $state(false);
  let testingConnection = $state(false);
  let testResult = $state<{ ok: boolean; message: string } | null>(null);
  let savingSettings = $state(false);

  // Base JQL Info Modal state
  let showJqlInfoModal = $state(false);
  function applyJqlExample(text: string) {
    jiraJQL = text;
    showJqlInfoModal = false;
  }

  // Snapshots Form
  let showCreateSnapshotForm = $state(false);
  let newSnapshotName = $state('');
  let newSnapshotStart = $state('');
  let newSnapshotEnd = $state('');
  let newSnapshotAutoRefresh = $state(false);
  let newSnapshotAutoRefreshTime = $state('09:00');
  let creatingSnapshot = $state(false);

  onMount(async () => {
    try {
      const [p, c, pr, sn, tm] = await Promise.all([
        api.teams.get(teamID),
        api.capacity.list(teamID),
        api.presentations.list(teamID),
        api.jira.listSnapshots(teamID),
        api.teams.mates.list(teamID),
      ]);
      team = p;
      teamNameDraft = p.name ?? '';
      capacityPlans = c;
      presentations = pr;
      snapshots = sn;
      mates = tm;

      jiraURL = p.jira_url || '';
      jiraUser = p.jira_user || '';
      jiraJQL = p.jira_jql || '';
      jiraSPField = p.jira_sp_field || '';
      jiraTokenSet = !!p.jira_token_set;
      jiraInsecure = !!p.jira_insecure;

      // Linked from the snapshots page. Without a Jira URL there is nothing to snapshot yet.
      if (p.is_admin && $page.url.searchParams.has('create_snapshot')) {
        if (p.jira_url) showCreateSnapshotForm = true;
        else activeTab = 'settings';
      }
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  });

  const allSprints = $derived(capacityPlans.flatMap(cp => cp.sprints || []));

  function prefillSnapshotFromSprint(sprintID: string) {
    const s = allSprints.find(sp => sp.id === sprintID);
    if (s) {
      newSnapshotName = `${s.name}`;
      newSnapshotStart = s.start_date;
      newSnapshotEnd = s.end_date;
    }
  }

  async function testJiraConnection() {
    testingConnection = true;
    testResult = null;
    try {
      await api.jira.testConnection(teamID, {
        jira_url: jiraURL,
        jira_user: jiraUser,
        jira_token: jiraToken || undefined,
        jira_insecure: jiraInsecure,
      });
      testResult = { ok: true, message: 'Connection successful!' };
    } catch (e: any) {
      testResult = { ok: false, message: e.message };
    } finally {
      testingConnection = false;
    }
  }

  async function saveJiraSettings() {
    savingSettings = true;
    try {
      await api.jira.saveSettings(teamID, {
        jira_url: jiraURL.trim(),
        jira_user: jiraUser.trim(),
        jira_token: jiraToken ? jiraToken.trim() : undefined,
        jira_jql: jiraJQL.trim(),
        jira_sp_field: jiraSPField.trim(),
        jira_insecure: jiraInsecure,
      });
      team = await api.teams.get(teamID);
      jiraTokenSet = !!team.jira_token_set;
      jiraInsecure = !!team.jira_insecure;
      jiraToken = ''; // Reset input after saving
      alert('Jira settings saved successfully!');
    } catch (e: any) {
      alert(`Failed to save settings: ${e.message}`);
    } finally {
      savingSettings = false;
    }
  }

  async function createSnapshot() {
    if (!newSnapshotName.trim() || !newSnapshotStart || !newSnapshotEnd) {
      alert('Please fill out Name, Start Date, and End Date');
      return;
    }
    creatingSnapshot = true;
    try {
      const snap = await api.jira.createSnapshot(teamID, {
        name: newSnapshotName.trim(),
        start_date: newSnapshotStart,
        end_date: newSnapshotEnd,
        all_worklogs: false,
        auto_refresh_enabled: newSnapshotAutoRefresh,
        ...scheduleFields(newSnapshotAutoRefreshTime),
      });
      snapshots = [snap, ...snapshots];
      showCreateSnapshotForm = false;
      newSnapshotName = '';
      newSnapshotStart = '';
      newSnapshotEnd = '';
      newSnapshotAutoRefresh = false;
      newSnapshotAutoRefreshTime = '09:00';
      
      // Navigate to the dedicated snapshot page!
      goto(`/teams/${teamID}/snapshots/${snap.id}`);
    } catch (e: any) {
      alert(`Failed to create snapshot: ${e.message}`);
    } finally {
      creatingSnapshot = false;
    }
  }

  async function deleteSnapshot(id: string) {
    if (!confirm('Are you sure you want to delete this snapshot?')) return;
    try {
      await api.jira.deleteSnapshot(teamID, id);
      snapshots = snapshots.filter(s => s.id !== id);
    } catch (e: any) {
      alert(`Failed to delete: ${e.message}`);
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
    } catch (e: any) {
      editSnapshotError = e.message;
    } finally {
      updatingSnapshot = false;
    }
  }


  function statusBadge(s: string) {
    if (s === 'active') return 'badge-success';
    if (s === 'archived') return '';
    return 'badge-warning';
  }

  async function deleteCapacity(cpID: string) {
    if (!confirm('Delete this capacity plan?')) return;
    await api.capacity.delete(teamID, cpID);
    capacityPlans = await api.capacity.list(teamID);
    team = await api.teams.get(teamID);
  }

  async function deletePres(presID: string) {
    if (!confirm('Delete this presentation?')) return;
    await api.presentations.delete(teamID, presID);
    presentations = await api.presentations.list(teamID);
    team = await api.teams.get(teamID);
  }

  async function addAdminByUsername(username: string, allProjects: boolean = false) {
    const name = username.trim();
    if (!name || addingUsername) return;
    addingUsername = name;
    addingAdmin = true;
    adminError = '';
    adminNotice = '';
    try {
      if (allProjects) {
        const res = await api.admin.addAdminToAllTeams(name);
        adminNotice = `"${name}" added as admin to all ${res.total_teams} projects (${res.added} newly added)`;
      } else {
        await api.teams.addAdmin(teamID, name);
        adminNotice = `"${name}" added as admin`;
      }
      team = await api.teams.get(teamID);
      newAdminUsername = '';
      adminSearchQuery = '';
      adminSearchResults = [];
      showUserDropdown = false;
    } catch (e: any) {
      adminError = e.message;
    } finally {
      addingUsername = null;
      addingAdmin = false;
    }
  }

  async function addAdmin(allProjects: boolean = false) {
    const name = (adminSearchQuery.trim() || newAdminUsername.trim());
    if (!name) return;
    await addAdminByUsername(name, allProjects);
  }

  function onAdminSearchInput(value: string) {
    adminSearchQuery = value;
    adminError = '';
    if (searchTimer) clearTimeout(searchTimer);
    const q = value.trim();
    if (q.length < 1) {
      adminSearchResults = [];
      searchingUsers = false;
      showUserDropdown = false;
      return;
    }
    showUserDropdown = true;
    searchingUsers = true;
    searchTimer = setTimeout(async () => {
      try {
        adminSearchResults = await api.users.search(q);
      } catch (e: any) {
        adminSearchResults = [];
      } finally {
        searchingUsers = false;
      }
    }, 250);
  }

  async function removeAdmin(username: string) {
    if (!confirm(`Remove ${username} as admin?`)) return;
    removingUsername = username;
    adminError = '';
    adminNotice = '';
    try {
      await api.teams.removeAdmin(teamID, username);
      team = await api.teams.get(teamID);
      adminNotice = `"${username}" removed`;
    } catch (e: any) {
      adminError = e.message;
    } finally {
      removingUsername = null;
    }
  }

  async function deleteTeam() {
    if (!confirm('PERMANENTLY DELETE THIS ENTIRE TEAM AND ALL ITS DATA?')) return;
    try {
      await api.teams.delete(teamID);
      goto('/');
    } catch (e: any) {
      alert(e.message);
    }
  }

  let teamNameDraft = $state('');
  let renamingTeam = $state(false);
  let renameError = $state('');
  let renameSaved = $state(false);

  async function saveTeamName() {
    const name = teamNameDraft.trim();
    if (!name) {
      renameError = 'Name is required';
      return;
    }
    renamingTeam = true;
    renameError = '';
    renameSaved = false;
    try {
      team = await api.teams.update(teamID, name);
      renameSaved = true;
    } catch (e: any) {
      renameError = e.message;
    } finally {
      renamingTeam = false;
    }
  }

  function formatRelDate(iso: string) {
    try {
      const d = new Date(iso);
      const now = new Date();
      const diff = Math.floor((now.getTime() - d.getTime()) / 86400000);
      if (diff === 0) return 'today';
      if (diff === 1) return 'yesterday';
      if (diff < 7) return `${diff} days ago`;
      return d.toLocaleDateString('en-US', { month: 'short', day: 'numeric' });
    } catch { return ''; }
  }
</script>

<svelte:head>
  <title>{team?.name ?? 'Team'} – Scrumy</title>
</svelte:head>

<div class="page-content fade-in">
  {#if loading}
    <div class="loading"><span class="spinner"></span> Loading team…</div>
  {:else if error}
    <Alert>{error}</Alert>
  {:else}
    <a href="/" class="back-link"><Icon name="arrow-left" size={14} /> Teams</a>
    <h1 class="text-2xl font-semibold">{team?.name}</h1>

    <div class="tabs" style="margin-top:12px;">
      <button class="tab-btn" class:active={activeTab === 'overview'} onclick={() => (activeTab = 'overview')}>Sprint Overview</button>
      <button class="tab-btn" class:active={activeTab === 'mates'} onclick={() => (activeTab = 'mates')}>
        Team Mates<span class="count">{mates.length}</span>
      </button>
      <button
        class="tab-btn"
        class:active={activeTab === 'settings'}
        onclick={() => { activeTab = 'settings'; teamNameDraft = team?.name ?? ''; renameError = ''; renameSaved = false; }}
      >Settings</button>
    </div>

    {#if activeTab === 'overview'}
      <p style="margin:4px 0 12px;">
        <a class="link" href="/teams/{teamID}/forecast">Planning forecast: planned vs delivered <Icon name="arrow-right" size={13} /></a>
      </p>
      <div class="overview">
        <!-- Capacity plans -->
        <section class="card clip">
          <div class="card-header">
            <h2>Capacity plans</h2>
            {#if team?.is_admin}
              <a href="/teams/{teamID}/capacity/new" class="btn btn-secondary btn-sm"><Icon name="plus" size={14} /> New</a>
            {/if}
          </div>
          {#each capacityPlans.slice(0, 4) as cp (cp.id)}
            <div class="row">
              <div class="row-main">
                <a class="row-title truncate" href="/teams/{teamID}/capacity/{cp.id}">{cp.name}</a>
                <div class="row-meta">
                  <span class="badge cap {statusBadge(cp.status)}">{cp.status}</span>
                  <span>Updated {formatRelDate(cp.updated_at)}</span>
                </div>
              </div>
              {#if team?.is_admin}
                <button class="btn-icon danger" onclick={() => deleteCapacity(cp.id)} aria-label="Delete {cp.name}" title="Delete"><Icon name="trash" /></button>
              {/if}
            </div>
          {:else}
            <div class="empty-state">No capacity plans yet.</div>
          {/each}
          {#if capacityPlans.length > 0}
            <a class="view-all" href="/teams/{teamID}/capacity">View all {capacityPlans.length} <Icon name="arrow-right" size={13} /></a>
          {/if}
        </section>

        <!-- Presentations -->
        <section class="card clip">
          <div class="card-header">
            <h2>Presentations</h2>
            {#if team?.is_admin}
              <div class="flex gap-2">
                <a href="/teams/{teamID}/presentations/new?type=intro" class="btn btn-secondary btn-sm"><Icon name="plus" size={14} /> Intro</a>
                <a href="/teams/{teamID}/presentations/new?type=retro" class="btn btn-secondary btn-sm"><Icon name="plus" size={14} /> Retro</a>
              </div>
            {/if}
          </div>
          {#each presentations.slice(0, 4) as pres (pres.id)}
            {@const published = pres.status === 'published'}
            <div class="row">
              <div class="row-main">
                {#if published}
                  <a class="row-title truncate" href="/teams/{teamID}/presentations/{pres.id}/view">{pres.title}</a>
                {:else if team?.is_admin}
                  <a class="row-title truncate" href="/teams/{teamID}/presentations/{pres.id}/edit">{pres.title}</a>
                {:else}
                  <span class="row-title truncate">{pres.title}</span>
                {/if}
                <div class="row-meta">
                  <span class="badge {pres.type === 'intro' ? 'badge-primary' : 'badge-purple'}">{pres.type === 'intro' ? 'Intro' : 'Retro'}</span>
                  <span>{published ? 'Published' : 'Draft'} · {formatRelDate(pres.updated_at)}</span>
                </div>
              </div>
              <div class="row-actions">
                {#if published}
                  <a class="btn-icon" href="/teams/{teamID}/presentations/{pres.id}/view" aria-label="Play {pres.title}" title="Play"><Icon name="play" /></a>
                {/if}
                {#if team?.is_admin}
                  <a class="btn-icon" href="/teams/{teamID}/presentations/{pres.id}/edit" aria-label="Edit {pres.title}" title="Edit"><Icon name="pencil" /></a>
                  <button class="btn-icon danger" onclick={() => deletePres(pres.id)} aria-label="Delete {pres.title}" title="Delete"><Icon name="trash" /></button>
                {/if}
              </div>
            </div>
          {:else}
            <div class="empty-state">No presentations yet.</div>
          {/each}
          {#if presentations.length > 0}
            <a class="view-all" href="/teams/{teamID}/presentations">View all {presentations.length} <Icon name="arrow-right" size={13} /></a>
          {/if}
        </section>

        <!-- Jira snapshots -->
        <section class="card clip">
          <div class="card-header">
            <h2>Jira snapshots</h2>
            {#if team?.is_admin && team?.jira_url}
              <button class="btn btn-secondary btn-sm" onclick={() => (showCreateSnapshotForm = true)}><Icon name="plus" size={14} /> New</button>
            {/if}
          </div>
          {#each snapshots.slice(0, 4) as s (s.id)}
            <div class="row">
              <div class="row-main">
                <a class="row-title truncate" href="/teams/{teamID}/snapshots/{s.id}">{s.name}</a>
                <div class="row-meta">
                  <span>{formatDay(s.start_date)} – {formatDay(s.end_date)}</span>
                  {#if s.auto_refresh_enabled}
                    <span class="flex items-center gap-1" title="Refreshes daily, {timezoneLabel()}"><Icon name="clock" size={12} /> {localScheduleTime(s)}</span>
                  {/if}
                </div>
              </div>
              {#if team?.is_admin}
                <div class="row-actions">
                  <button class="btn-icon" onclick={() => openEditSnapshot(s)} aria-label="Edit {s.name}" title="Edit"><Icon name="pencil" /></button>
                  <button class="btn-icon danger" onclick={() => deleteSnapshot(s.id)} aria-label="Delete {s.name}" title="Delete"><Icon name="trash" /></button>
                </div>
              {/if}
            </div>
          {:else}
            <div class="empty-state">
              <p>No snapshots yet.</p>
              {#if team?.is_admin && !team?.jira_url}
                <button class="btn btn-secondary btn-sm" onclick={() => (activeTab = 'settings')}>Connect Jira</button>
              {/if}
            </div>
          {/each}
          {#if snapshots.length > 0}
            <a class="view-all" href="/teams/{teamID}/snapshots">View all {snapshots.length} <Icon name="arrow-right" size={13} /></a>
          {/if}
        </section>
      </div>

      {#if $user}
        {#key teamID}
          <UserJourney teamID={teamID!} jiraURL={team?.jira_url} isAdmin={team?.is_admin} {mates} />
        {/key}
      {/if}
    {:else if activeTab === 'mates'}
      <div class="stack">
        <div class="flex items-center justify-between wrap gap-3">
          <p class="text-sm text-muted" style="max-width:58ch;">Jira worklogs are credited to these people. A matching email links them to their Scrumy account.</p>
          <div class="flex items-center gap-2">
            <SearchInput bind:value={mateFilter} placeholder="Filter team mates" />
            {#if team?.is_admin}
              <button class="btn btn-primary" onclick={() => openAddMateModal()}><Icon name="plus" /> Add</button>
            {/if}
          </div>
        </div>

        {#if team?.is_admin && unaddedContributors.length > 0}
          <div class="alert alert-info" style="align-items:center;">
            <div>
              <strong class="font-medium">{unaddedContributors.length} contributor{unaddedContributors.length > 1 ? 's' : ''} in your snapshots {unaddedContributors.length > 1 ? "aren't" : "isn't"} on this team:</strong>
              {unaddedContributors.slice(0, 5).map(c => c.name).join(', ')}{unaddedContributors.length > 5 ? ` and ${unaddedContributors.length - 5} more` : ''}
            </div>
            <button class="btn btn-primary btn-sm" onclick={addAllSnapshotContributors} disabled={bulkAddingMates}>
              {bulkAddingMates ? 'Adding…' : 'Add all'}
            </button>
          </div>
        {/if}

        <div class="card clip">
          {#if filteredMates.length === 0}
            <div class="empty-state">{mateFilter ? 'Nobody matches that filter.' : 'No team mates yet.'}</div>
          {:else}
            <div class="table-wrap">
              <table class="table">
                <thead>
                  <tr>
                    <th>Member</th>
                    <th>Email</th>
                    <th>Role</th>
                    <th>Scrumy user</th>
                    <th>Jira ID</th>
                    {#if team?.is_admin}<th><span class="sr">Actions</span></th>{/if}
                  </tr>
                </thead>
                <tbody>
                  {#each filteredMates as m (m.id)}
                    <tr>
                      <td class="nowrap"><span class="flex items-center gap-3 font-medium"><Avatar name={m.name} /> {m.name}</span></td>
                      <td class="nowrap">
                        {#if m.email}<a class="text-muted" href="mailto:{m.email}">{m.email}</a>{:else}<span class="text-faint">—</span>{/if}
                      </td>
                      <td class="nowrap">{m.role || 'Member'}</td>
                      <td class="nowrap">
                        {#if m.username}
                          <span class="badge badge-success">@{m.username}</span>
                        {:else}
                          <span class="text-faint" title="No Scrumy user has this email yet">Not linked</span>
                        {/if}
                      </td>
                      <td class="nowrap font-mono text-xs text-faint" title={m.jira_account_id}>
                        {m.jira_account_id ? m.jira_account_id.slice(0, 16) + (m.jira_account_id.length > 16 ? '…' : '') : '—'}
                      </td>
                      {#if team?.is_admin}
                        <td>
                          <div class="row-actions" style="justify-content:flex-end;">
                            <button class="btn-icon" onclick={() => openEditMateModal(m)} aria-label="Edit {m.name}" title="Edit"><Icon name="pencil" /></button>
                            <button class="btn-icon danger" onclick={() => deleteMate(m)} aria-label="Remove {m.name}" title="Remove"><Icon name="trash" /></button>
                          </div>
                        </td>
                      {/if}
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {/if}
        </div>
      </div>
    {:else if activeTab === 'settings'}
      <div class="settings-col">
        <section class="card">
          <div class="card-header"><h2>General</h2></div>
          <div class="card-body form-group">
            <label class="label" for="team-name">Team name</label>
            <div class="flex gap-2">
              <input
                id="team-name"
                class="input"
                bind:value={teamNameDraft}
                placeholder="e.g. Phoenix"
                disabled={!team?.is_admin || renamingTeam}
                onkeydown={(e) => { if (e.key === 'Enter') saveTeamName(); }}
              />
              {#if team?.is_admin}
                <button class="btn btn-primary" style="height:36px;" onclick={saveTeamName} disabled={renamingTeam || !teamNameDraft.trim()}>
                  {renamingTeam ? 'Saving…' : 'Save'}
                </button>
              {/if}
            </div>
            {#if renameError}<p class="text-xs text-danger" role="alert">{renameError}</p>{/if}
            {#if renameSaved}<p class="text-xs text-success" role="status">Team name saved</p>{/if}
            {#if !team?.is_admin}<p class="help">Only team admins can rename this team.</p>{/if}
          </div>
        </section>

        <section class="card">
          <div class="card-header"><h2>Jira connection</h2></div>
          <div class="card-body stack">
            <div class="form-group">
              <label class="label" for="jira-url">Jira URL</label>
              <input id="jira-url" class="input" bind:value={jiraURL} placeholder="https://your-domain.atlassian.net" disabled={!team?.is_admin} />
            </div>
            <div class="grid-2">
              <div class="form-group">
                <label class="label" for="jira-user">Email or username</label>
                <input id="jira-user" class="input" bind:value={jiraUser} placeholder="email@company.com" disabled={!team?.is_admin} />
              </div>
              <div class="form-group">
                <label class="label" for="jira-token">API token</label>
                <input id="jira-token" type="password" class="input" autocomplete="off" bind:value={jiraToken} placeholder={jiraTokenSet ? '•••••••• (saved)' : 'Enter API token'} disabled={!team?.is_admin} />
              </div>
            </div>
            <div class="form-group">
              <div class="flex items-center justify-between">
                <label class="label" for="jira-jql">Base JQL filter</label>
                <button type="button" class="link text-xs" style="background:none; border:none;" onclick={() => (showJqlInfoModal = true)}>How to write this</button>
              </div>
              <input id="jira-jql" class="input font-mono text-sm" bind:value={jiraJQL} placeholder="project = PROJ AND issuetype in (Story, Bug, Task)" disabled={!team?.is_admin} />
              <p class="help">Sets the team's scope. Each snapshot adds its own dates.</p>
            </div>
            <div class="form-group">
              <label class="label" for="jira-sp">Story points field (optional)</label>
              <input id="jira-sp" class="input" bind:value={jiraSPField} placeholder="e.g. customfield_10016" disabled={!team?.is_admin} />
              <p class="help">Leave blank to detect "Story Points" automatically.</p>
            </div>
            <label class="check">
              <input type="checkbox" bind:checked={jiraInsecure} disabled={!team?.is_admin} />
              Skip TLS verification (insecure)
            </label>

            {#if testResult}<Alert tone={testResult.ok ? 'success' : 'danger'}>{testResult.message}</Alert>{/if}

            {#if team?.is_admin}
              <div class="flex gap-2">
                <button class="btn btn-primary" onclick={saveJiraSettings} disabled={savingSettings}>{savingSettings ? 'Saving…' : 'Save connection'}</button>
                <button class="btn btn-secondary" onclick={testJiraConnection} disabled={testingConnection}>{testingConnection ? 'Testing…' : 'Test connection'}</button>
              </div>
            {/if}
          </div>
        </section>

        {#if team?.is_admin}
          <section class="card">
            <div class="card-header">
              <h2>Admins<span class="count">{currentAdmins.length}</span></h2>
              {#if currentAdmins.length > 5}<SearchInput bind:value={adminFilter} placeholder="Filter admins" small />{/if}
            </div>
            <div class="card-body stack">
              {#if adminError}<Alert>{adminError}</Alert>{/if}
              {#if adminNotice}<Alert tone="success">{adminNotice}</Alert>{/if}

              <div class="form-group" style="position:relative;">
                <label class="label" for="admin-search">Add an admin</label>
                <div class="flex gap-2 wrap">
                  <input
                    id="admin-search"
                    class="input grow"
                    style="min-width:180px;"
                    placeholder="Search by username"
                    value={adminSearchQuery}
                    oninput={(e) => onAdminSearchInput(e.currentTarget.value)}
                    onfocus={() => { if (adminSearchQuery.trim()) showUserDropdown = true; }}
                    onkeydown={(e) => { if (e.key === 'Enter') addAdmin(); if (e.key === 'Escape') showUserDropdown = false; }}
                    autocomplete="off"
                  />
                  <button class="btn btn-primary" style="height:36px;" onclick={() => addAdmin(false)} disabled={addingAdmin || !adminSearchQuery.trim()}>
                    {addingAdmin ? 'Adding…' : 'Add'}
                  </button>
                  {#if $user?.role === 'admin'}
                    <button class="btn btn-secondary" style="height:36px;" onclick={() => addAdmin(true)} disabled={addingAdmin || !adminSearchQuery.trim()} title="Make this person an admin of every team">
                      Add to all teams
                    </button>
                  {/if}
                </div>
                {#if showUserDropdown && adminSearchQuery.trim()}
                  <div class="dropdown">
                    {#if searchingUsers}
                      <div class="row text-muted"><span class="spinner"></span> Searching…</div>
                    {:else}
                      {#each adminSearchResults as u (u.id)}
                        <div class="row">
                          <span class="row-main">{u.username}</span>
                          {#if adminSet.has(u.username)}
                            <span class="badge badge-success">Admin</span>
                          {:else}
                            <button class="btn btn-secondary btn-xs" onclick={() => addAdminByUsername(u.username)} disabled={addingUsername === u.username}>
                              {addingUsername === u.username ? 'Adding…' : 'Add'}
                            </button>
                          {/if}
                        </div>
                      {:else}
                        <div class="row text-muted">No users match “{adminSearchQuery.trim()}”. Add still tries the exact username.</div>
                      {/each}
                    {/if}
                  </div>
                {/if}
              </div>
            </div>
            <div style="border-top:1px solid var(--c-border);">
              {#each filteredAdmins as admin (admin)}
                <div class="row">
                  <Avatar name={admin} small />
                  <span class="row-main font-medium">{admin}</span>
                  {#if $user?.role === 'admin'}
                    <button class="btn btn-ghost btn-xs" onclick={() => addAdminByUsername(admin, true)} disabled={addingUsername === admin} title="Make {admin} an admin of every team">
                      Add to all teams
                    </button>
                  {/if}
                  <button
                    class="btn btn-ghost btn-xs"
                    onclick={() => removeAdmin(admin)}
                    disabled={removingUsername === admin || currentAdmins.length <= 1}
                    title={currentAdmins.length <= 1 ? 'A team needs at least one admin' : `Remove ${admin}`}
                  >
                    {removingUsername === admin ? 'Removing…' : 'Remove'}
                  </button>
                </div>
              {:else}
                <div class="empty-state">{currentAdmins.length === 0 ? 'No admins yet.' : `No admins match “${adminFilter}”.`}</div>
              {/each}
            </div>
          </section>

          <section class="card">
            <div class="card-body flex items-center justify-between wrap gap-3">
              <div>
                <p class="font-semibold">Delete this team</p>
                <p class="text-sm text-muted">Removes its capacity plans, snapshots and presentations for good.</p>
              </div>
              <button class="btn btn-danger" onclick={deleteTeam}>Delete team</button>
            </div>
          </section>
        {/if}
      </div>
    {/if}
  {/if}
</div>

{#if showCreateSnapshotForm}
  <Modal title="New Jira snapshot" hint="Captures issues and worklogs between two dates." onclose={() => (showCreateSnapshotForm = false)}>
    {#if allSprints.length > 0}
      <div class="form-group">
        <label class="label" for="prefill-sprint">Copy dates from a sprint</label>
        <select id="prefill-sprint" class="input" onchange={e => prefillSnapshotFromSprint(e.currentTarget.value)}>
          <option value="">Choose a sprint</option>
          {#each allSprints as s}
            <option value={s.id}>{s.name} ({s.start_date} to {s.end_date})</option>
          {/each}
        </select>
      </div>
    {/if}
    <SnapshotFields
      bind:name={newSnapshotName}
      bind:start={newSnapshotStart}
      bind:end={newSnapshotEnd}
      bind:autoRefresh={newSnapshotAutoRefresh}
      bind:time={newSnapshotAutoRefreshTime}
    />
    {#snippet footer()}
      <button class="btn btn-secondary" onclick={() => (showCreateSnapshotForm = false)}>Cancel</button>
      <button class="btn btn-primary" onclick={createSnapshot} disabled={creatingSnapshot || !newSnapshotName.trim() || !newSnapshotStart || !newSnapshotEnd}>
        {creatingSnapshot ? 'Fetching from Jira…' : 'Create snapshot'}
      </button>
    {/snippet}
  </Modal>
{/if}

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

{#if showAddMateModal}
  <Modal title={editingMate ? 'Edit team mate' : 'Add team mate'} onclose={() => (showAddMateModal = false)}>
    {#if !editingMate && unaddedContributors.length > 0}
      <div class="form-group">
        <label class="label" for="quick-pick-contrib">Fill in from a snapshot contributor</label>
        <select
          id="quick-pick-contrib"
          class="input"
          onchange={(e) => {
            const selected = unaddedContributors.find(c => c.name === e.currentTarget.value);
            if (selected) {
              mateName = selected.name;
              mateEmail = selected.email;
              mateJiraID = selected.jira_account_id;
            }
          }}
        >
          <option value="">Choose a contributor</option>
          {#each unaddedContributors as c}
            <option value={c.name}>{c.name}{c.email ? ` (${c.email})` : ''}</option>
          {/each}
        </select>
      </div>
    {/if}
    <div class="form-group">
      <label class="label" for="mate-name">Name</label>
      <input id="mate-name" class="input" bind:value={mateName} placeholder="e.g. Alice Cooper" required />
    </div>
    <div class="form-group">
      <label class="label" for="mate-email">Work email (optional)</label>
      <input id="mate-email" type="email" class="input" bind:value={mateEmail} placeholder="alice@company.com" />
      <p class="help">Links this person to their Scrumy account.</p>
    </div>
    <div class="form-group">
      <label class="label" for="mate-role">Role (optional)</label>
      <input id="mate-role" class="input" bind:value={mateRole} placeholder="e.g. Frontend Engineer" />
    </div>
    <div class="form-group">
      <label class="label" for="mate-jira-id">Jira account ID (optional)</label>
      <input id="mate-jira-id" class="input font-mono text-sm" bind:value={mateJiraID} />
      <p class="help">Leave blank to look it up by email when you save.</p>
    </div>
    {#if mateFormError}<Alert>{mateFormError}</Alert>{/if}
    {#snippet footer()}
      <button class="btn btn-secondary" onclick={() => (showAddMateModal = false)} disabled={savingMate}>Cancel</button>
      <button class="btn btn-primary" onclick={saveMate} disabled={savingMate}>
        {savingMate ? 'Saving…' : editingMate ? 'Save changes' : 'Add team mate'}
      </button>
    {/snippet}
  </Modal>
{/if}

{#if showJqlInfoModal}
  <JqlGuide jql={jiraJQL} canApply={!!team?.is_admin} onapply={applyJqlExample} onclose={() => (showJqlInfoModal = false)} />
{/if}

<style>
  .overview {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(320px, 100%), 1fr));
    gap: var(--sp-5);
  }
  .overview > section { display: flex; flex-direction: column; }
  .view-all {
    display: flex;
    align-items: center;
    gap: 6px;
    margin-top: auto;
    padding: var(--sp-3) var(--sp-5);
    border-top: 1px solid var(--c-border);
    font-size: 13px;
    color: var(--c-text-2);
  }
  .view-all:hover { color: var(--c-text); }
  .dropdown {
    position: absolute;
    top: 100%;
    left: 0;
    right: 0;
    z-index: 30;
    margin-top: 4px;
    max-height: 260px;
    overflow-y: auto;
    background: var(--c-surface);
    border: 1px solid var(--c-border);
    border-radius: var(--r);
    box-shadow: var(--shadow-pop);
  }
</style>
