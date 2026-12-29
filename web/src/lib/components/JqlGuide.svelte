<script lang="ts">
  import Modal from './Modal.svelte';

  let { jql, canApply, onapply, onclose }: {
    jql: string;
    canApply: boolean;
    onapply: (jql: string) => void;
    onclose: () => void;
  } = $props();

  const examples = [
    ['One project', 'project = "PROJ" AND issuetype in (Story, Bug, Task)'],
    ['One component of a shared project', 'project = "PROJ" AND component = "Backend" AND issuetype in (Story, Bug, Task)'],
    ['Several projects, without epics', 'project in ("ALPHA", "BETA") AND issuetype != Epic']
  ];

  let copied = $state('');

  function copy(text: string) {
    navigator.clipboard?.writeText(text);
    copied = text;
    setTimeout(() => { if (copied === text) copied = ''; }, 2000);
  }
</script>

<Modal title="Base JQL guide" hint="How your filter is used to build snapshots." width={640} {onclose}>
  <p class="text-sm text-muted">
    Base JQL defines your team's scope. For each snapshot, Scrumy wraps it with that snapshot's dates, so it finds issues that
    <strong>changed status</strong> or had <strong>time logged</strong> in the period:
  </p>
  <pre>(<span class="text-primary">{jql.trim() || 'YOUR_BASE_JQL'}</span>)
AND (
  (statusCategoryChangedDate &gt;= "start" AND statusCategoryChangedDate &lt;= "end 23:59")
  OR
  (worklogDate &gt;= "start" AND worklogDate &lt;= "end")
)</pre>

  <div class="grid-2">
    <div>
      <h4 class="text-success">Do</h4>
      <ul>
        <li>Scope to your project: <code>project = "PROJ"</code></li>
        <li>Name the issue types: <code>issuetype in (Story, Bug, Task)</code></li>
        <li>Add a component or label if squads share a project: <code>component = "Backend"</code></li>
        <li>Leave status open, so hours on in-flight work are counted.</li>
      </ul>
    </div>
    <div>
      <h4 class="text-danger">Avoid</h4>
      <ul>
        <li>Fixed dates such as <code>created &gt;= …</code> or <code>resolved &gt;= …</code>. Scrumy adds the dates.</li>
        <li><code>ORDER BY</code>. Jira rejects it inside a compound clause.</li>
        <li><code>status = Done</code>. It hides hours logged on unfinished work.</li>
        <li>Unquoted names that contain spaces or symbols.</li>
      </ul>
    </div>
  </div>

  <div>
    <h4>Examples</h4>
    {#each examples as [label, text]}
      <div class="example">
        <div class="grow">
          <p class="help">{label}</p>
          <span class="font-mono text-xs">{text}</span>
        </div>
        <button type="button" class="btn btn-secondary btn-xs" onclick={() => copy(text)}>{copied === text ? 'Copied' : 'Copy'}</button>
        {#if canApply}
          <button type="button" class="btn btn-primary btn-xs" onclick={() => onapply(text)}>Use</button>
        {/if}
      </div>
    {/each}
  </div>
</Modal>

<style>
  pre {
    padding: 12px 14px;
    border-radius: var(--r);
    background: var(--c-surface-2);
    font-family: var(--mono);
    font-size: 12px;
    line-height: 1.6;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
  h4 { font-size: 13px; font-weight: 600; margin-bottom: 6px; }
  ul { padding-left: 16px; display: flex; flex-direction: column; gap: 6px; font-size: 13px; color: var(--c-text-2); }
  .example { display: flex; align-items: center; gap: 6px; padding: 10px 0; border-top: 1px solid var(--c-border); }
</style>
