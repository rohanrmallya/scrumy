<script lang="ts">
  import Icon from './Icon.svelte';

  let { value = $bindable(''), placeholder, small = false }: {
    value: string;
    placeholder: string;
    small?: boolean;
  } = $props();
</script>

<div class="search">
  <Icon name="search" size={14} />
  <input type="text" class="input" class:input-sm={small} aria-label={placeholder} {placeholder} bind:value />
  {#if value}
    <button type="button" class="btn-icon" aria-label="Clear search" onclick={() => (value = '')}><Icon name="x" size={13} /></button>
  {/if}
</div>
