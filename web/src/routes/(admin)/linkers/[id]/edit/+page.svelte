<script lang="ts">
	import { goto, invalidate } from '$app/navigation';
	import { t } from '#lib/i18n.svelte.js';
	import Button from '#lib/components/Button.svelte';
	import ButtonLink from '#lib/components/ButtonLink.svelte';
	import Card from '#lib/components/Card.svelte';
	import LinkerForm from '#lib/components/LinkerForm.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<svelte:head>
	<title>{t('linkersEdit.pageTitle')}</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">we-local</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">{t('linkersEdit.title')}</h1>
			<p class="text-sm text-slate-600 dark:text-slate-400">
				{t('linkersEdit.description')}
			</p>
		</div>
		<ButtonLink href="/linkers/">{t('linkersNew.back')}</ButtonLink>
	</header>

	{#if data.loadError}
		<Card>
			<div class="flex flex-col items-center gap-4 py-8 text-center">
				<p class="text-sm text-rose-600 dark:text-rose-300">{data.loadError}</p>
				<Button onclick={() => void invalidate('app:linkers')}>{t('common.retry')}</Button>
			</div>
		</Card>
	{:else if data.linker}
		{#key data.linker.id}
			<Card
				title={t('linkersEdit.cardTitle', { name: data.linker.name || data.linker.linker })}
				description={t('linkersEdit.cardDescription')}
			>
				<LinkerForm
					linker={data.linker}
					onSaved={() => void goto('/linkers/')}
					onCancel={() => void goto('/linkers/')}
				/>
			</Card>
		{/key}
	{:else}
		<Card>
			<div class="flex flex-col items-center gap-4 py-8 text-center">
				<p class="text-sm text-slate-600 dark:text-slate-400">{t('linkersEdit.notFound')}</p>
				<ButtonLink href="/linkers/">{t('linkersNew.back')}</ButtonLink>
			</div>
		</Card>
	{/if}
</div>
