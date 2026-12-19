<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		title,
		description = '',
		action
	}: {
		title: string;
		description?: string;
		action?: Snippet;
	} = $props();
</script>

<div
	class="flex flex-col items-center justify-center gap-3 rounded-lg border border-dashed border-slate-300 px-6 py-12 text-center dark:border-slate-800"
>
	<div
		class="h-10 w-10 rounded-full border border-slate-300 bg-slate-100 dark:border-slate-700 dark:bg-slate-800/70"
		aria-hidden="true"
	></div>
	<div class="space-y-1">
		<h3 class="text-sm font-medium text-slate-800 dark:text-slate-200">{title}</h3>
		{#if description}
			<p class="text-sm text-slate-600 dark:text-slate-400">{description}</p>
		{/if}
	</div>
	{#if action}
		{@render action()}
	{/if}
</div>
