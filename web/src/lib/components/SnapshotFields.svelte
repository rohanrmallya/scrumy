<script lang="ts">
  import { timezoneLabel } from '$lib/schedule';

  let {
    name = $bindable(),
    start = $bindable(),
    end = $bindable(),
    autoRefresh = $bindable(),
    time = $bindable()
  }: { name: string; start: string; end: string; autoRefresh: boolean; time: string } = $props();

  const uid = $props.id();
</script>

<div class="form-group">
  <label class="label" for="{uid}-name">Name</label>
  <input id="{uid}-name" class="input" bind:value={name} placeholder="e.g. Sprint 24 Retro" />
</div>
<div class="grid-2">
  <div class="form-group">
    <label class="label" for="{uid}-start">Start date</label>
    <input id="{uid}-start" type="date" class="input" bind:value={start} />
  </div>
  <div class="form-group">
    <label class="label" for="{uid}-end">End date</label>
    <input id="{uid}-end" type="date" class="input" bind:value={end} />
  </div>
</div>
<label class="check">
  <input type="checkbox" bind:checked={autoRefresh} />
  Refresh from Jira every day
</label>
{#if autoRefresh}
  <div class="form-group">
    <label class="label" for="{uid}-time">Time ({timezoneLabel()})</label>
    <input id="{uid}-time" type="time" class="input" style="width:auto; align-self:flex-start;" bind:value={time} />
    <p class="help">Runs daily between {start || 'the start date'} and {end || 'the end date'}, then stops.</p>
  </div>
{/if}
