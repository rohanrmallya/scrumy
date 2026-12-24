<script lang="ts">
  import type { Snippet } from 'svelte';

  let { title, hint, onclose, children, footer }: {
    title: string;
    hint: string;
    onclose: () => void;
    children: Snippet;
    footer: Snippet;
  } = $props();
</script>

<svelte:window onkeydown={(e) => { if (e.key === 'Escape') onclose(); }} />

<div
  class="overlay"
  role="dialog"
  aria-modal="true"
  aria-label={title}
  tabindex="-1"
  onclick={(e) => { if (e.target === e.currentTarget) onclose(); }}
  onkeydown={() => {}}
>
  <div class="dialog">
    <div class="dialog-header">
      <div>
        <h3 class="font-semibold">{title}</h3>
        <p class="text-muted" style="font-size:12px;">{hint}</p>
      </div>
      <button type="button" class="btn-icon" aria-label="Close" onclick={onclose}>✕</button>
    </div>
    <div class="dialog-body">{@render children()}</div>
    <div class="dialog-footer">{@render footer()}</div>
  </div>
</div>

<style>
  .overlay {
    position: fixed;
    inset: 0;
    z-index: 1000;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 16px;
    background: rgba(0, 0, 0, 0.55);
  }
  .dialog {
    display: flex;
    flex-direction: column;
    width: 640px;
    max-width: 100%;
    max-height: 85vh;
    background: var(--c-surface);
    border: 1px solid var(--c-border);
    border-radius: 12px;
    box-shadow: var(--shadow-xl);
    text-transform: none;
    letter-spacing: 0;
    font-weight: normal;
  }
  .dialog-header, .dialog-footer {
    display: flex;
    justify-content: space-between;
    gap: 8px;
    padding: 14px 20px;
  }
  .dialog-header { border-bottom: 1px solid var(--c-border); }
  .dialog-footer { justify-content: flex-end; border-top: 1px solid var(--c-border); }
  .dialog-body {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 16px 20px;
    overflow-y: auto;
  }
</style>
