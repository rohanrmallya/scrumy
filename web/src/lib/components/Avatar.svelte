<script lang="ts">
  import { avatarStyle, initials } from '$lib/avatar';

  let { name, small = false }: { name: string; small?: boolean } = $props();
</script>

<span class="avatar" class:sm={small} style={avatarStyle(name)} title={name} aria-hidden="true">{initials(name)}</span>
