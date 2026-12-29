<script lang="ts">
  import Alert from '$lib/components/Alert.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { page } from '$app/stores';
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { api, type Presentation, type IntroContent, type RetroContent, type PreviousData, type Epic, type Learning, type Change, type Contributor } from '$lib/api';
  import SnapshotContributors from '$lib/components/SnapshotContributors.svelte';
  import SnapshotData from '$lib/components/SnapshotData.svelte';

  const teamID = $derived($page.params.id);
  const presID = $derived($page.params.presid);

  let pres = $state<Presentation | null>(null);
  let loading = $state(true);
  let saving = $state(false);
  let publishing = $state(false);
  let error = $state('');

  // Intro state
  let learnings = $state<Learning[]>([{ title: '', content: '', tags: [] }]);
  let changes = $state<Change[]>([{ title: '', content: '', tags: [] }]);
  let prevData = $state<PreviousData>({ total_sp_delivered:0, total_hours_logged:0, avg_hours_per_sp:0, planned_sp:0, executed_sp:0, spillovers:0, total_epics_delivered:0 });
  let epics = $state<Epic[]>([{ id:'', title:'', summary:'', why_needed:'', when_doing:'', audience:'', total_sp:0 }]);

  // Shared state
  let contributors = $state<Contributor[]>([{ name: '', contribution: '' }]);
  let closingText = $state('');

  // Retro state
  let retroFeedback = $state<string[]>(['']);

  let title = $state('');
  let templateID = $state('default');
  let sprintName = $state('');

  onMount(async () => {
    try {
      pres = await api.presentations.get(teamID, presID);

      title = pres.title;
      templateID = pres.template_id || 'default';
      sprintName = pres.sprint_name;
      if (pres.type === 'intro') {
        const c = pres.content as IntroContent;
        if (c) {
          // Migrate old string data to new Learning/Change objects
          learnings = (c.learnings ?? []).map((l: any) => typeof l === 'string' ? { title: '', content: l, tags: [] } : l);
          if (learnings.length === 0) learnings = [{ title: '', content: '', tags: [] }];
          
          changes = (c.changes ?? []).map((ch: any) => typeof ch === 'string' ? { title: '', content: ch, tags: [] } : ch);
          if (changes.length === 0) changes = [{ title: '', content: '', tags: [] }];
          
          prevData = c.previous_data ?? prevData;
          epics = c.epics?.length ? c.epics : [{ id:'', title:'', summary:'', why_needed:'', when_doing:'', audience:'', total_sp:0 }];
          contributors = c.contributors?.length ? c.contributors : [{ name: '', contribution: '' }];
          closingText = c.closing_text ?? '';
        }
      } else {
        const c = pres.content as RetroContent;
        if (c) {
          retroFeedback = c.feedback?.length ? c.feedback : [''];
          prevData = c.previous_data ?? prevData;
          contributors = c.contributors?.length ? c.contributors : [{ name: '', contribution: '' }];
          closingText = c.closing_text ?? '';
        }
      }
    } catch (e: any) { error = e.message; }
    finally { loading = false; }
  });

  async function save() {
    saving = true;
    try {
      const content = pres?.type === 'intro'
        ? { learnings: learnings.filter(l => l.content.trim()), changes: changes.filter(ch => ch.content.trim()), previous_data: prevData, epics, contributors: contributors.filter(c => c.name.trim()), closing_text: closingText } as IntroContent
        : { previous_data: prevData, feedback: retroFeedback.filter(Boolean), contributors: contributors.filter(c => c.name.trim()), closing_text: closingText } as RetroContent;
      pres = await api.presentations.update(teamID, presID, { 
        title, 
        template_id: templateID,
        sprint_name: sprintName, 
        content 
      });
    } catch (e: any) { error = e.message; }
    finally { saving = false; }
  }

  async function publishPres() {
    publishing = true;
    await save();
    pres = await api.presentations.publish(teamID, presID);
    publishing = false;
  }

  async function unpublishPres() {
    pres = await api.presentations.unpublish(teamID, presID);
  }

  function addLearning() { learnings = [...learnings, { title: '', content: '', tags: [] }]; }
  function removeLearning(i: number) { learnings = learnings.filter((_,j) => j !== i); }
  function addChange() { changes = [...changes, { title: '', content: '', tags: [] }]; }
  function removeChange(i: number) { changes = changes.filter((_,j) => j !== i); }
  function addEpic() { epics = [...epics, { id:'', title:'', summary:'', why_needed:'', when_doing:'', audience:'', total_sp:0 }]; }
  function removeEpic(i: number) { epics = epics.filter((_,j) => j !== i); }
  function addFeedback() { retroFeedback = [...retroFeedback, '']; }
  function removeFeedback(i: number) { retroFeedback = retroFeedback.filter((_,j) => j !== i); }
  function addContributor() { contributors = [...contributors, { name: '', contribution: '' }]; }
  function removeContributor(i: number) { contributors = contributors.filter((_,j) => j !== i); }
</script>

<svelte:head>
  <title>{title || 'Edit Presentation'} – Scrumy</title>
</svelte:head>

<div class="editor-bar">
  <div class="flex items-center gap-3">
    <a href="/teams/{teamID}" class="btn-icon" aria-label="Back to team" title="Back"><Icon name="arrow-left" /></a>
    <div class="flex items-center gap-2">
      <h1>{title || 'Edit Presentation'}</h1>
      {#if pres}<span class="badge cap {pres.status === 'published' ? 'badge-success' : ''}">{pres.status}</span>{/if}
    </div>
  </div>
  <div class="flex gap-2">
    {#if pres?.status === 'published'}
      <a href="/teams/{teamID}/presentations/{presID}/view" class="btn btn-secondary"><Icon name="play" size={13} /> Present</a>
      <button class="btn btn-ghost btn-sm" onclick={unpublishPres}>Unpublish</button>
    {:else}
      <button class="btn btn-secondary" onclick={save} disabled={saving}>{saving ? 'Saving…' : 'Save draft'}</button>
      <button class="btn btn-primary" onclick={publishPres} disabled={publishing}>
        {publishing ? 'Publishing…' : 'Publish'}
      </button>
    {/if}
  </div>
</div>

{#if error}
  <div class="editor-error"><Alert>{error}</Alert></div>
{/if}

{#if loading}
  <div class="loading editor-page"><span class="spinner"></span> Loading…</div>
{:else if pres}
<div class="editor-page fade-in">

  <div class="card">
    <div class="card-body grid-3">
      <div class="form-group">
        <label class="label">Presentation Title</label>
        <input class="input" bind:value={title} placeholder="e.g. Sprint 24 Intro" />
      </div>
      <div class="form-group">
        <label class="label">Template</label>
        <select class="input" bind:value={templateID}>
          <option value="default">Default (Dark/Modern)</option>
          <option value="minimalist">Minimalist (Light/Simple)</option>
          <option value="fire">Fire (Dark)</option>
        </select>
      </div>
      <div class="form-group">
        <label class="label">Sprint Name</label>
        <input class="input" bind:value={sprintName} placeholder="e.g. Sprint 24 – 25" />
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
    <div class="card-header" style="display:flex; justify-content:space-between; align-items:center;">
      <h2>Data from previous sprint</h2>
      <SnapshotData teamID={teamID!} bind:data={prevData} />
    </div>
    <div class="card-body stack" style="gap:16px;">
      <div class="grid-3">
        <div class="form-group">
          <label class="label">Total Story Points Delivered</label>
          <input type="number" class="input" bind:value={prevData.total_sp_delivered} min="0" />
        </div>
        {#if pres.type === 'intro'}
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
          <label class="label">Spillovers</label>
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

  {#if pres.type === 'intro'}
    <div class="grid-2" style="align-items:start;">
      <div class="card">
        <div class="card-header">
          <h2>Learnings</h2>
          <button class="btn btn-ghost btn-sm" onclick={addLearning}><Icon name="plus" size={14} /> Add</button>
        </div>
        <div class="card-body stack" style="gap:20px;">
          {#each learnings as l, i (i)}
            <div class="item-block">
              <div class="flex items-center gap-2">
                <input class="input grow" bind:value={learnings[i].title} placeholder="Heading (e.g. Deployment Velocity)" style="font-weight:600;" />
                {#if learnings.length > 1}<button type="button" class="btn-icon danger" onclick={() => removeLearning(i)} aria-label="Remove" title="Remove"><Icon name="trash" /></button>{/if}
              </div>
              <textarea class="input" bind:value={learnings[i].content} placeholder="What did we learn? (Content)" rows="2"></textarea>
              <div class="flex items-center gap-2">
                <span class="label">Tags</span>
                <input class="input" 
                  value={learnings[i].tags.join(', ')} 
                  oninput={e => learnings[i].tags = e.currentTarget.value.split(',').map(t => t.trim()).filter(Boolean)} 
                  placeholder="e.g. DEVOPS, PROCESS" 
                   
                />
              </div>
            </div>
          {/each}
        </div>

      </div>
      <div class="card">
        <div class="card-header">
          <h2>Changes</h2>
          <button class="btn btn-ghost btn-sm" onclick={addChange}><Icon name="plus" size={14} /> Add</button>
        </div>
        <div class="card-body stack" style="gap:20px;">
          {#each changes as ch, i (i)}
            <div class="item-block">
              <div class="flex items-center gap-2">
                <input class="input grow" bind:value={changes[i].title} placeholder="Heading (e.g. CI/CD Pipeline)" style="font-weight:600;" />
                {#if changes.length > 1}<button type="button" class="btn-icon danger" onclick={() => removeChange(i)} aria-label="Remove" title="Remove"><Icon name="trash" /></button>{/if}
              </div>
              <textarea class="input" bind:value={changes[i].content} placeholder="Describe the change…" rows="2"></textarea>
              <div class="flex items-center gap-2">
                <span class="label">Tags</span>
                <input class="input" 
                  value={changes[i].tags.join(', ')} 
                  oninput={e => changes[i].tags = e.currentTarget.value.split(',').map(t => t.trim()).filter(Boolean)} 
                  placeholder="e.g. AUTOMATION, INFRA" 
                   
                />
              </div>
            </div>
          {/each}
        </div>

      </div>
    </div>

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
                  <input class="input grow" bind:value={epics[i].title} placeholder="Epic Title" style="font-weight:500;" />
                </div>
              </div>
              {#if epics.length > 1}<button type="button" class="btn-icon danger" onclick={() => removeEpic(i)} aria-label="Remove" title="Remove"><Icon name="trash" /></button>{/if}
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
            {#if retroFeedback.length > 1}<button type="button" class="btn-icon danger" onclick={() => removeFeedback(i)} aria-label="Remove" title="Remove"><Icon name="x" /></button>{/if}
          </div>
        {/each}
      </div>
    </div>
  {/if}

  <!-- Closing Slide Customization -->
  <div class="card">
    <div class="card-header">
      <h2>Closing Slide</h2>
    </div>
    <div class="card-body">
      <div class="form-group">
        <label class="label">Custom Closing Text</label>
        <input class="input" bind:value={closingText} placeholder={pres.type === 'intro' ? "Let's Ship It!" : "Thank You!"} />
        <p class="text-muted" style="font-size:12px;margin-top:6px;">Leave empty to use the default text and emoji.</p>
      </div>
    </div>
  </div>

</div>
{/if}
