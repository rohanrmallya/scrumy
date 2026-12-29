<script lang="ts">
  import type { Snippet } from 'svelte';
  import Icon from './Icon.svelte';

  let { tone = 'danger', ondismiss, children }: {
    tone?: 'danger' | 'success' | 'warning' | 'info';
    ondismiss?: () => void;
    children: Snippet;
  } = $props();
</script>

<div class="alert alert-{tone}" role={tone === 'danger' ? 'alert' : 'status'}>
  <Icon name={tone === 'success' ? 'check' : tone === 'info' ? 'info' : 'alert'} />
  <div>{@render children()}</div>
  {#if ondismiss}
    <button type="button" class="dismiss" aria-label="Dismiss" onclick={ondismiss}><Icon name="x" size={14} /></button>
  {/if}
</div>

<style>
  .dismiss { background: none; border: none; display: inline-flex; padding: 3px; }
</style>
