<script lang="ts">
  import { onMount, type Snippet } from 'svelte';
  import Icon from './Icon.svelte';

  let { title, hint, width = 520, onclose, children, footer }: {
    title: string;
    hint?: string;
    width?: number;
    onclose: () => void;
    children: Snippet;
    footer?: Snippet;
  } = $props();

  let dialog: HTMLDialogElement;

  // A native modal dialog gives us focus trapping, Escape and an inert page for free.
  // Start in the first field rather than on the close button.
  onMount(() => {
    dialog.showModal();
    dialog.querySelector<HTMLElement>('.dialog-body :is(input, select, textarea):not(:disabled)')?.focus();
  });
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<dialog
  bind:this={dialog}
  aria-label={title}
  style="width:{width}px;"
  oncancel={(e) => { e.preventDefault(); onclose(); }}
  onmousedown={(e) => { if (e.target === e.currentTarget) onclose(); }}
>
  <div class="dialog">
    <div class="dialog-header">
      <div>
        <h3>{title}</h3>
        {#if hint}<p>{hint}</p>{/if}
      </div>
      <button type="button" class="btn-icon" aria-label="Close" onclick={onclose}><Icon name="x" /></button>
    </div>
    <div class="dialog-body">{@render children()}</div>
    {#if footer}<div class="dialog-footer">{@render footer()}</div>{/if}
  </div>
</dialog>

<style>
  dialog {
    margin: auto;
    max-width: calc(100vw - 32px);
    max-height: 88vh;
    padding: 0;
    color: var(--c-text);
    background: var(--c-surface);
    border: 1px solid var(--c-border);
    border-radius: 12px;
    font-size: 14px;
    font-weight: 400;
    overflow: hidden;
  }
  dialog::backdrop { background: var(--c-overlay); }
  .dialog { display: flex; flex-direction: column; max-height: calc(88vh - 2px); }
  .dialog-header { display: flex; justify-content: space-between; gap: 12px; padding: 18px 14px 0 20px; }
  .dialog-header h3 { font-size: 16px; font-weight: 600; }
  .dialog-header p { font-size: 13px; color: var(--c-text-2); }
  .dialog-body { display: flex; flex-direction: column; gap: 14px; padding: 18px 20px 20px; overflow-y: auto; }
  .dialog-footer {
    display: flex;
    justify-content: flex-end;
    align-items: center;
    gap: 8px;
    padding: 12px 20px;
    border-top: 1px solid var(--c-border);
  }
</style>
