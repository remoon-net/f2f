<script lang="ts">
	import { goto, invalidate } from '$app/navigation';
	import { t } from '#lib/i18n.svelte.js';
	import { HOME_SERVICE_NAME } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import ButtonLink from '#lib/components/ButtonLink.svelte';
	import Card from '#lib/components/Card.svelte';
	import ServiceForm from '#lib/components/ServiceForm.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<svelte:head>
	<title>{t('servicesEdit.pageTitle')}</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">we-local</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">{t('servicesEdit.title')}</h1>
			<p class="text-sm text-slate-600 dark:text-slate-400">
				{t('servicesEdit.description')}
			</p>
		</div>
		<ButtonLink href="/services/">{t('servicesNew.back')}</ButtonLink>
	</header>

	{#if data.loadError}
		<Card>
			<div class="flex flex-col items-center gap-4 py-8 text-center">
				<p class="text-sm text-rose-600 dark:text-rose-300">{data.loadError}</p>
				<Button onclick={() => void invalidate('app:services')}>{t('common.retry')}</Button>
			</div>
		</Card>
	{:else if data.service}
		{#key data.service.id}
			<Card
				title={t('servicesEdit.cardTitle', {
					name: data.service.name === HOME_SERVICE_NAME ? '@' : data.service.name
				})}
				description={t('servicesEdit.cardDescription')}
			>
				<ServiceForm
					service={data.service}
					onSaved={() => void goto('/services/')}
					onCancel={() => void goto('/services/')}
				/>
			</Card>
		{/key}
	{:else}
		<Card>
			<div class="flex flex-col items-center gap-4 py-8 text-center">
				<p class="text-sm text-slate-600 dark:text-slate-400">
					{t('servicesEdit.notFound', { name: data.name === HOME_SERVICE_NAME ? '@' : data.name })}
				</p>
				<ButtonLink href="/services/">{t('servicesNew.back')}</ButtonLink>
			</div>
		</Card>
	{/if}
</div>
