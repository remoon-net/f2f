<script lang="ts">
	let { message }: { message?: string | null } = $props();
</script>

{#if message}
	<p class="text-sm text-rose-400" role="alert">{message}</p>
{/if}
