<script lang="ts">
	import { goto } from '$app/navigation';
	import { t } from '#lib/i18n.svelte.js';
	import ButtonLink from '#lib/components/ButtonLink.svelte';
	import Card from '#lib/components/Card.svelte';
	import ServiceForm from '#lib/components/ServiceForm.svelte';
</script>

<svelte:head>
	<title>{t('servicesNew.pageTitle')}</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">we-local</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">{t('servicesNew.title')}</h1>
			<p class="text-sm text-slate-600 dark:text-slate-400">
				{t('servicesNew.description')}
			</p>
		</div>
		<ButtonLink href="/services/">{t('servicesNew.back')}</ButtonLink>
	</header>

	<Card title={t('servicesNew.cardTitle')} description={t('servicesNew.cardDescription')}>
		<ServiceForm
			onSaved={() => void goto('/services/')}
			onCancel={() => void goto('/services/')}
		/>
	</Card>
</div>
