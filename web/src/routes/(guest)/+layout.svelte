<script lang="ts">
	import appIcon from '#lib/assets/icon.png';
	import { t } from '#lib/i18n.svelte.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
</script>

<div class="flex min-h-screen flex-col bg-slate-50 text-slate-900 dark:bg-slate-950 dark:text-slate-100">
	<main class="flex flex-1 flex-col items-center justify-center gap-6 px-4 py-10">
		<div class="flex flex-col items-center gap-2.5 text-center">
			<img src={appIcon} alt="" class="h-11 w-11 rounded-xl shadow-sm shadow-slate-900/10 dark:shadow-black/30" />
			<span class="leading-tight">
				<span class="block text-base font-semibold tracking-wide text-slate-900 dark:text-slate-100">we-local</span>
				<span class="block text-xs text-slate-500">{t('layout.subtitle')}</span>
			</span>
		</div>
		<div class="w-full max-w-sm">
			{@render children()}
		</div>
	</main>
</div>
