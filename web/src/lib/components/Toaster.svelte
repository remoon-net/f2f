<script lang="ts">
	import { t } from '#lib/i18n.svelte.js';
	import type { NotificationKind } from '#lib/notifications.svelte.js';
	import { notifications } from '#lib/notifications.svelte.js';

	const styles: Record<NotificationKind, string> = {
		success: 'border-emerald-500/40 bg-emerald-500/10 text-emerald-800 dark:text-emerald-100',
		error: 'border-rose-500/40 bg-rose-500/10 text-rose-800 dark:text-rose-100',
		info: 'border-brand-500/40 bg-brand-500/10 text-brand-800 dark:text-brand-100'
	};
</script>

<div
	class="pointer-events-none fixed inset-x-0 top-4 z-50 flex flex-col items-center gap-2 px-4 sm:items-end sm:px-6"
	aria-live="polite"
	aria-atomic="false"
>
	{#each notifications.items as item (item.id)}
		<div
			class="pointer-events-auto flex w-full max-w-sm items-start gap-3 rounded-lg border px-4 py-3 text-sm shadow-lg shadow-slate-900/10 backdrop-blur dark:shadow-black/30 {styles[
				item.kind
			]}"
			role={item.kind === 'error' ? 'alert' : 'status'}
		>
			<p class="flex-1">{item.message}</p>
			<button
				type="button"
				class="rounded p-0.5 opacity-70 transition hover:opacity-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-current"
				aria-label={t('toaster.dismiss')}
				onclick={() => notifications.dismiss(item.id)}
			>
				×
			</button>
		</div>
	{/each}
</div>
