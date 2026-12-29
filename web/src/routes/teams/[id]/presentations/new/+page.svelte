<script lang="ts">
  import Alert from '$lib/components/Alert.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { page } from '$app/stores';
  import { goto } from '$app/navigation';
  import { api, type IntroContent, type RetroContent, type PreviousData, type Epic, type Contributor } from '$lib/api';
  import SnapshotContributors from '$lib/components/SnapshotContributors.svelte';
  import SnapshotData from '$lib/components/SnapshotData.svelte';

  const teamID = $derived($page.params.id);
  const type = $derived(($page.url.searchParams.get('type') ?? 'intro') as 'intro' | 'retro');

  let title = $state('');
  let templateID = $state('default');
  let sprintName = $state('');
  let saving = $state(false);
  let error = $state('');

  // Intro content
  interface Learning { title: string; content: string; tags: string[] }
  interface Change { title: string; content: string; tags: string[] }
  let learnings = $state<Learning[]>([{ title: '', content: '', tags: [] }, { title: '', content: '', tags: [] }]);
  let changes = $state<Change[]>([{ title: '', content: '', tags: [] }]);
  let prevData = $state<PreviousData>({
    total_sp_delivered: 0, total_hours_logged: 0,
    avg_hours_per_sp: 0, planned_sp: 0, executed_sp: 0, spillovers: 0, total_epics_delivered: 0
  });
  let epics = $state<Epic[]>([{
    id: '', title: '', summary: '', why_needed: '', when_doing: '', audience: '', total_sp: 0
  }]);

  // Shared state
  let contributors = $state<Contributor[]>([{ name: '', contribution: '' }]);

  // Retro content
  let retroFeedback = $state<string[]>(['', '']);

  function addLearning() { learnings = [...learnings, { title: '', content: '', tags: [] }]; }
  function removeLearning(i: number) { learnings = learnings.filter((_, idx) => idx !== i); }
  function addChange() { changes = [...changes, { title: '', content: '', tags: [] }]; }
  function removeChange(i: number) { changes = changes.filter((_, idx) => idx !== i); }
  function addEpic() {
    epics = [...epics, { id: '', title: '', summary: '', why_needed: '', when_doing: '', audience: '', total_sp: 0 }];
  }
  function removeEpic(i: number) { epics = epics.filter((_, idx) => idx !== i); }
  function addFeedback() { retroFeedback = [...retroFeedback, '']; }
  function removeFeedback(i: number) { retroFeedback = retroFeedback.filter((_, idx) => idx !== i); }
  function addContributor() { contributors = [...contributors, { name: '', contribution: '' }]; }
  function removeContributor(i: number) { contributors = contributors.filter((_, idx) => idx !== i); }

  async function saveDraft() {
    if (!title.trim()) { error = 'Title is required'; return; }
    saving = true;
    try {
      const pres = await api.presentations.create(teamID, {
        type, 
        template_id: templateID,
        title: title.trim(), 
        sprint_name: sprintName.trim()
      });
      const content = type === 'intro'
        ? { 
            learnings: learnings.filter(l => l.content.trim() || l.title.trim()), 
            changes: changes.filter(c => c.content.trim() || c.title.trim()), 
            previous_data: prevData, 
            epics,
            contributors: contributors.filter(c => c.name.trim()),
            closing_text: ""
          } as IntroContent
        : { 
            previous_data: prevData, 
            feedback: retroFeedback.filter(Boolean),
            contributors: contributors.filter(c => c.name.trim()),
            closing_text: ""
          } as RetroContent;
      
      await api.presentations.update(teamID, pres.id, { 
        title: title.trim(), 
        template_id: templateID,
        sprint_name: sprintName.trim(), 
        content 
      });
      goto(`/teams/${teamID}/presentations/${pres.id}/edit`);
    } catch (e: any) {
      error = e.message;
    } finally { saving = false; }
  }
</script>

<svelte:head>
  <title>New {type === 'intro' ? 'Sprint Intro' : 'Sprint Retro'} – Scrumy</title>
</svelte:head>

<!-- Top bar -->
<div class="editor-bar">
  <div class="flex items-center gap-3">
    <a href="/teams/{teamID}" class="btn-icon" aria-label="Back to team" title="Back"><Icon name="arrow-left" /></a>
    <div>
      <h1>{type === 'intro' ? 'New sprint intro' : 'New sprint retro'}</h1>
    </div>
  </div>
  <div class="flex gap-2">
    <a href="/teams/{teamID}" class="btn btn-secondary">Cancel</a>
    <button class="btn btn-primary" onclick={saveDraft} disabled={saving}>
      {saving ? 'Saving…' : 'Save draft'}
    </button>
  </div>
</div>

{#if error}
  <div class="editor-error"><Alert>{error}</Alert></div>
{/if}

<div class="editor-page fade-in">

  <p class="text-muted">Fill in the facts. The template handles slide layout and styling.</p>

  <!-- Title + Template + Sprint -->
  <div class="card">
    <div class="card-body grid-3">
      <div class="form-group">
        <label class="label" for="pres-title">Presentation Title</label>
        <input id="pres-title" class="input" bind:value={title} placeholder="e.g. Sprint 24 Intro" />
      </div>
      <div class="form-group">
        <label class="label" for="pres-template">Template</label>
        <select id="pres-template" class="input" bind:value={templateID}>
          <option value="default">Default (Dark/Modern)</option>
          <option value="minimalist">Minimalist (Light/Simple)</option>
          <option value="fire">Fire (Dark)</option>
        </select>
      </div>
      <div class="form-group">
        <label class="label" for="sprint-name">Sprint Name</label>
        <input id="sprint-name" class="input" bind:value={sprintName} placeholder="e.g. Sprint 24 – 25" />
      </div>
    </div>
  </div>

  <div class="card">
    <div class="card-header">
      <h2>Folks that contributed</h2>
      <div class="flex gap-2">
        <SnapshotContributors teamID={teamID!} bind:contributors />
        <button class="btn btn-ghost btn-sm" onclick={addContributor}><Icon name="plus" size={14} /> Add person</button>
      </div>
    </div>
    <div class="card-body stack" style="gap:12px;">
      {#each contributors as c, i (i)}
        <div class="flex gap-2 items-center">
          <div class="grow grid-2" style="gap:10px;">
            <input class="input" bind:value={contributors[i].name} placeholder="Name" />
            <input class="input" bind:value={contributors[i].contribution} placeholder="Contribution (e.g. Developed API)" />
          </div>
          {#if contributors.length > 1}
            <button type="button" class="btn-icon danger" onclick={() => removeContributor(i)} aria-label="Remove" title="Remove"><Icon name="x" /></button>
          {/if}
        </div>
      {/each}
      {#if contributors.length === 0 || (contributors.length === 1 && !contributors[0].name)}
        <p class="text-muted" style="font-size:13px;text-align:center;padding:12px;">This slide is skipped if you leave it empty.</p>
      {/if}
    </div>
  </div>

  <!-- Data from previous sprint -->
  <div class="card">
    <div class="card-header">
      <h2>Data from previous sprint</h2>
      <SnapshotData teamID={teamID!} bind:data={prevData} />
    </div>
    <div class="card-body stack" style="gap:16px;">
      <div class="grid-3">
        <div class="form-group">
          <label class="label">Total Story Points Delivered</label>
          <input type="number" class="input" bind:value={prevData.total_sp_delivered} min="0" />
        </div>
        {#if type === 'intro'}
          <div class="form-group">
            <label class="label">Total Epics Delivered</label>
            <input type="number" class="input" bind:value={prevData.total_epics_delivered} min="0" />
          </div>
        {/if}
        <div class="form-group">
          <label class="label">Total Work Logged (hrs)</label>
          <input type="number" class="input" bind:value={prevData.total_hours_logged} min="0" />
        </div>
      </div>
      <div class="grid-2">
        <div class="form-group">
          <label class="label">Hours per Story Point</label>
          <input type="number" class="input" bind:value={prevData.avg_hours_per_sp} min="0" step="0.1" />
        </div>
        <div class="form-group">
          <label class="label">Spillovers (if any)</label>
          <input type="number" class="input" bind:value={prevData.spillovers} min="0" />
        </div>
      </div>
      <div class="grid-2">
        <div class="form-group">
          <label class="label">Planned Capacity (pts)</label>
          <input type="number" class="input" bind:value={prevData.planned_sp} min="0" />
        </div>
        <div class="form-group">
          <label class="label">Executed Capacity (pts)</label>
          <input type="number" class="input" bind:value={prevData.executed_sp} min="0" />
        </div>
      </div>
    </div>
  </div>

  {#if type === 'intro'}
    <!-- Learnings + Changes -->
    <div class="grid-2" style="align-items:start;">
      <div class="card">
        <div class="card-header">
          <h2>Learnings</h2>
          <button class="btn btn-ghost btn-sm" onclick={addLearning}><Icon name="plus" size={14} /> Add Learning</button>
        </div>
        <div class="card-body stack" style="gap:16px;">
          {#each learnings as l, i (i)}
            <div class="item-block">
              <div class="flex items-center gap-2">
                <input class="input grow" bind:value={learnings[i].title} placeholder="Heading (e.g. Deployment Velocity)" style="font-weight:600;" />
                {#if learnings.length > 1}
                  <button type="button" class="btn-icon danger" onclick={() => removeLearning(i)} aria-label="Remove" title="Remove"><Icon name="x" /></button>
                {/if}
              </div>
              <textarea class="input" bind:value={learnings[i].content} placeholder="What did we learn? (Content)" rows="2"></textarea>
            </div>
          {/each}
        </div>
      </div>

      <div class="card">
        <div class="card-header">
          <h2>Changes to this sprint</h2>
          <button class="btn btn-ghost btn-sm" onclick={addChange}><Icon name="plus" size={14} /> Add Change</button>
        </div>
        <div class="card-body stack" style="gap:16px;">
          {#each changes as c, i (i)}
            <div class="item-block">
              <div class="flex items-center gap-2">
                <input class="input grow" bind:value={changes[i].title} placeholder="Heading (e.g. CI/CD Pipeline)" style="font-weight:600;" />
                {#if changes.length > 1}
                  <button type="button" class="btn-icon danger" onclick={() => removeChange(i)} aria-label="Remove" title="Remove"><Icon name="x" /></button>
                {/if}
              </div>
              <textarea class="input" bind:value={changes[i].content} placeholder="Describe the change…" rows="2"></textarea>
            </div>
          {/each}
        </div>
      </div>
    </div>

    <!-- Epics -->
    <div class="card">
      <div class="card-header">
        <h2>Current epics</h2>
        <span class="badge">{epics.length} {epics.length === 1 ? 'entry' : 'entries'}</span>
      </div>
      <div class="card-body stack" style="gap:20px;">
        {#each epics as epic, i (i)}
          <div class="item-block">
            <div class="flex gap-3" style="align-items:flex-end;">
              <div class="flex gap-2 grow">
                <div class="form-group" style="width:120px;">
                  <label class="label">Epic ID</label>
                  <input class="input" bind:value={epics[i].id} placeholder="EPIC-123" style="text-transform:uppercase;" />
                </div>
                <div class="form-group grow">
                  <label class="label">Epic Title</label>
                  <input class="input" bind:value={epics[i].title} placeholder="Epic Title" style="font-weight:500;" />
                </div>
              </div>
              {#if epics.length > 1}
                <button type="button" class="btn-icon danger" onclick={() => removeEpic(i)} aria-label="Remove" title="Remove"><Icon name="trash" /></button>
              {/if}
            </div>
            <div class="form-group">
              <label class="label">Summary</label>
              <textarea class="input" bind:value={epics[i].summary} placeholder="Brief overview of the Epic…" rows="2"></textarea>
            </div>
            <div class="grid-2">
              <div class="form-group">
                <label class="label">Why we need it?</label>
                <textarea class="input" bind:value={epics[i].why_needed} placeholder="Business value or problem solved" rows="2"></textarea>
              </div>
              <div class="form-group">
                <label class="label">Who is going to consume it?</label>
                <textarea class="input" bind:value={epics[i].audience} placeholder="Target audience / stakeholder" rows="2"></textarea>
              </div>
            </div>
            <div class="grid-2">
              <div class="form-group">
                <label class="label">When are we doing it?</label>
                <input class="input" bind:value={epics[i].when_doing} placeholder="e.g., Sprint 25 – 26" />
              </div>
              <div class="form-group">
                <label class="label">Total Story Points Planned</label>
                <input type="number" class="input" bind:value={epics[i].total_sp} min="0" />
              </div>
            </div>
          </div>
        {/each}
        <button type="button" class="btn-add" onclick={addEpic}><Icon name="plus" size={14} /> Add epic</button>
      </div>
    </div>
  {:else}
    <!-- Retro: Feedback & learnings -->
    <div class="card">
      <div class="card-header">
        <h2>Feedback & learnings</h2>
        <button class="btn btn-ghost btn-sm" onclick={addFeedback}><Icon name="plus" size={14} /> Add item</button>
      </div>
      <div class="card-body stack" style="gap:8px;">
        {#each retroFeedback as f, i (i)}
          <div class="flex gap-2 items-start">
            <span class="text-xs font-semibold text-muted" style="width:18px;text-align:right;padding-top:9px;">{i+1}</span>
            <textarea class="input grow" bind:value={retroFeedback[i]} placeholder="What went well, what can be improved, action items…" rows="2"></textarea>
            {#if retroFeedback.length > 1}
              <button type="button" class="btn-icon danger" onclick={() => removeFeedback(i)} aria-label="Remove" title="Remove"><Icon name="x" /></button>
            {/if}
          </div>
        {/each}
      </div>
    </div>
  {/if}

</div>
