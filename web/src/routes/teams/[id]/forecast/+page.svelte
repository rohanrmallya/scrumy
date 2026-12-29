<script lang="ts">
  import Alert from '$lib/components/Alert.svelte';
  import ForecastAdvice from '$lib/components/ForecastAdvice.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import VelocityChart from '$lib/components/VelocityChart.svelte';
  import { page } from '$app/stores';
  import { onMount } from 'svelte';
  import { api, type Forecast } from '$lib/api';
  import { trend } from '$lib/forecast';
  import { formatDay } from '$lib/format';

  const teamID = $derived($page.params.id as string);

  let forecast = $state<Forecast | null>(null);
  let error = $state('');

  const points = $derived(forecast ? trend(forecast) : []);
  const next = $derived(forecast?.sprints.find((s) => s.state === 'upcoming'));
  const latest = $derived(points.findLast((p) => p.sprint.state === 'finished' && p.snapshot.data_state === 'complete'));
  const stale = $derived(points.filter((p) => p.sprint.state === 'finished' && p.snapshot.data_state === 'partial'));

  onMount(async () => {
    try {
      forecast = await api.capacity.forecast(teamID);
    } catch (e: any) {
      error = e.message;
    }
  });
</script>

<svelte:head>
  <title>Planning forecast – Scrumy</title>
</svelte:head>

<div class="page-content fade-in">
  <a href="/teams/{teamID}" class="back-link"><Icon name="arrow-left" size={14} /> Team</a>
  <div class="page-header">
    <div>
      <h1 class="text-2xl font-semibold">Planning forecast</h1>
      <p>Capacity plan targets against what the linked snapshots show was delivered.</p>
    </div>
  </div>

  {#if error}
    <Alert>{error}</Alert>
  {:else if !forecast}
    <div class="loading"><span class="spinner"></span> Loading…</div>
  {:else if points.length === 0}
    {#if next}<ForecastAdvice {forecast} sprint={next} />{/if}
    <div class="card empty-state">
      Nothing to compare yet. Open a capacity plan and give a sprint a snapshot. Figures appear once the sprint has started and been refreshed.
    </div>
  {:else}
    <div class="stack" style="gap:20px;">
      {#if next}<ForecastAdvice {forecast} sprint={next} />{/if}
      {#if stale.length > 0}
        <Alert tone="info">
          Left out of the average because the data was last fetched before the sprint ended. Refresh:
          {#each stale as p, i (p.sprint.sprint_id)}{i ? ', ' : ' '}<a class="link" href="/teams/{teamID}/snapshots/{p.snapshot.id}">{p.snapshot.name}</a>{/each}
        </Alert>
      {/if}

      <div class="stats">
        <div class="stat"><p class="stat-label">Velocity{forecast.velocity.sprints ? `, average of ${forecast.velocity.sprints}` : ''}</p><p class="stat-value">{forecast.velocity.sprints ? forecast.velocity.average : '—'}</p></div>
        <div class="stat"><p class="stat-label">Next target</p><p class="stat-value">{next?.target_sp ?? '—'}</p></div>
        <div class="stat"><p class="stat-label">Last spillover, points</p><p class="stat-value">{latest?.snapshot.stats.spillover_sp ?? '—'}</p></div>
        <div class="stat"><p class="stat-label">Last unplanned, hours</p><p class="stat-value">{latest?.snapshot.stats.unplanned_hours ?? '—'}</p></div>
      </div>

      <section class="card card-body">
        <h2 class="section-title" style="margin-bottom:12px;">Velocity trend</h2>
        <VelocityChart {points} />
      </section>

      <section class="card clip">
        <div class="card-header"><h2>Sprint by sprint</h2></div>
        <div class="table-wrap">
          <table class="table">
            <thead>
              <tr>
                <th>Sprint</th>
                <th>Snapshot</th>
                <th class="right">Planned SP</th>
                <th class="right">Delivered SP</th>
                <th class="right">Unplanned SP</th>
                <th class="right">Unplanned hours</th>
                <th class="right">Spillover</th>
              </tr>
            </thead>
            <tbody>
              {#each [...points].reverse() as { sprint, snapshot } (sprint.sprint_id)}
                <tr>
                  <td>
                    <a class="link" href="/teams/{teamID}/capacity/{sprint.plan_id}">{sprint.sprint_name}</a>
                    <div class="text-xs text-faint nowrap">{formatDay(sprint.start_date)} – {formatDay(sprint.end_date)}</div>
                  </td>
                  <td>
                    <a class="link" href="/teams/{teamID}/snapshots/{snapshot.id}">{snapshot.name}</a>
                    {#if sprint.state === 'active'}<span class="badge badge-success">Running</span>
                    {:else if snapshot.data_state === 'partial'}<span class="badge badge-warning">Incomplete</span>{/if}
                  </td>
                  <td class="right">{sprint.target_sp}</td>
                  <td class="right font-semibold">{snapshot.stats.delivered_sp}</td>
                  <td class="right">{snapshot.stats.delivered_unplanned_sp}</td>
                  <td class="right">{snapshot.stats.unplanned_hours}</td>
                  <td class="right nowrap">
                    {#if sprint.state === 'active'}<span class="text-faint">{snapshot.stats.spillover_sp} SP open</span>
                    {:else}{snapshot.stats.spillover_sp} SP · {snapshot.stats.spillover_count} issue{snapshot.stats.spillover_count === 1 ? '' : 's'}{/if}
                  </td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      </section>

      <p class="help">
        Delivered counts issues that reached Done between the sprint's dates. Spillover counts issues in the snapshot that did not.
        A snapshot only holds issues that changed status category or had time logged, so committed work nobody touched is not in it.
        Unplanned is whatever you label unplanned on a snapshot's Issues tab.
      </p>
    </div>
  {/if}
</div>

<style>
  .section-title { font-size: 14px; font-weight: 600; }
</style>
