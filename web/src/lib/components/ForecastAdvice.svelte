<script lang="ts">
  import Alert from '$lib/components/Alert.svelte';
  import type { Forecast, ForecastSprint } from '$lib/api';
  import { carriedInto, targetAdvice } from '$lib/forecast';

  // What recent delivery says about the next sprint.
  let { forecast, sprint }: { forecast: Forecast; sprint: ForecastSprint } = $props();

  const advice = $derived(targetAdvice(sprint.target_sp, forecast.velocity));
  const carried = $derived(carriedInto(forecast, sprint));
</script>

<Alert tone={advice.tone}>
  <strong class="font-medium">{sprint.sprint_name}:</strong> {advice.text}
  {#if carried}
    {carried.sprint} left {carried.spillover_count} issue{carried.spillover_count === 1 ? '' : 's'}
    ({carried.spillover_sp} points) unfinished.
  {/if}
</Alert>
