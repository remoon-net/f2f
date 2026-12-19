<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		title,
		description,
		actions,
		children,
		class: className = ''
	}: {
		title?: string;
		description?: string;
		actions?: Snippet;
		children?: Snippet;
		class?: string;
	} = $props();
</script>

<section
	class="rounded-xl border border-slate-200 bg-white shadow-sm shadow-slate-900/5 dark:border-slate-800/80 dark:bg-slate-900/50 dark:shadow-black/20 {className}"
>
	{#if title || description || actions}
		<header
			class="flex flex-wrap items-start justify-between gap-3 border-b border-slate-200 px-5 py-4 dark:border-slate-800/70"
		>
			<div class="space-y-1">
				{#if title}
					<h2 class="text-base font-semibold text-slate-900 dark:text-slate-100">{title}</h2>
				{/if}
				{#if description}
					<p class="text-sm text-slate-600 dark:text-slate-400">{description}</p>
				{/if}
			</div>
			{#if actions}
				{@render actions()}
			{/if}
		</header>
	{/if}
	<div class="p-5">
		{#if children}
			{@render children()}
		{/if}
	</div>
</section>
