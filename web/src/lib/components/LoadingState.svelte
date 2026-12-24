<script lang="ts">
	import { t } from '#lib/i18n.svelte.js';

	let { label }: { label?: string } = $props();

	const text = $derived(label ?? t('common.loading'));
</script>

<div
	class="flex items-center justify-center gap-3 py-12 text-sm text-slate-600 dark:text-slate-400"
	role="status"
>
	<span
		class="h-4 w-4 animate-spin rounded-full border-2 border-slate-300 border-t-brand-500 dark:border-slate-600 dark:border-t-brand-400"
		aria-hidden="true"
	></span>
	{text}
</div>
