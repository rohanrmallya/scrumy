<script lang="ts">
  import Alert from '$lib/components/Alert.svelte';
  import type { Forecast, ForecastSprint } from '$lib/api';
  import { targetAdvice } from '$lib/forecast';

  // What recent delivery says about the next sprint.
  let { forecast, sprint }: { forecast: Forecast; sprint: ForecastSprint } = $props();

  const advice = $derived(targetAdvice(sprint.target_sp, forecast.velocity));
</script>

<Alert tone={advice.tone}>
  <strong class="font-medium">{sprint.sprint_name}:</strong> {advice.text}
</Alert>
