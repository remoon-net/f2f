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
	class="rounded-xl border border-slate-800/80 bg-slate-900/50 shadow-sm shadow-black/20 {className}"
>
	{#if title || description || actions}
		<header
			class="flex flex-wrap items-start justify-between gap-3 border-b border-slate-800/70 px-5 py-4"
		>
			<div class="space-y-1">
				{#if title}
					<h2 class="text-base font-semibold text-slate-100">{title}</h2>
				{/if}
				{#if description}
					<p class="text-sm text-slate-400">{description}</p>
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
