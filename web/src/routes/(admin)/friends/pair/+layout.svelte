<script lang="ts">
	import type { Snippet } from 'svelte';
	import { page } from '$app/state';
	import { t } from '#lib/i18n.svelte.js';
	import ButtonLink from '#lib/components/ButtonLink.svelte';
	import Card from '#lib/components/Card.svelte';

	let { children }: { children: Snippet } = $props();

	const tabs = $derived([
		{ href: '/friends/pair/invite/', label: t('pair.tabInvite') },
		{ href: '/friends/pair/join/', label: t('pair.tabJoin') }
	]);
</script>

<svelte:head>
	<title>{t('pair.pageTitle')}</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">we-local</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">{t('pair.title')}</h1>
			<p class="text-sm text-slate-600 dark:text-slate-400">
				{t('pair.description')}
			</p>
		</div>
		<ButtonLink href="/">{t('pair.back')}</ButtonLink>
	</header>

	<Card title={t('pair.cardTitle')} description={t('pair.cardDescription')}>
		<div class="space-y-5">
			<nav class="flex flex-wrap gap-6 border-b border-slate-200 dark:border-slate-800" aria-label={t('pair.navAria')}>
				{#each tabs as tab (tab.href)}
					{@const active = page.url.pathname === tab.href}
					<a
						href={tab.href}
						aria-current={active ? 'page' : undefined}
						class="-mb-px inline-flex items-center border-b-2 px-1 pb-2 text-sm font-medium transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 {active
							? 'border-brand-500 text-brand-700 dark:border-brand-400 dark:text-brand-300'
							: 'border-transparent text-slate-600 hover:border-slate-300 hover:text-slate-900 dark:text-slate-400 dark:hover:border-slate-600 dark:hover:text-slate-200'}"
					>
						{tab.label}
					</a>
				{/each}
			</nav>
			{@render children()}
		</div>
	</Card>
</div>
