<script lang="ts">
	import { invalidate } from '$app/navigation';
	import { errorMessage } from '#lib/api.js';
	import { t } from '#lib/i18n.svelte.js';
	import Button from '#lib/components/Button.svelte';
	import ButtonLink from '#lib/components/ButtonLink.svelte';
	import Card from '#lib/components/Card.svelte';
	import LoadingState from '#lib/components/LoadingState.svelte';
	import { HOME_SERVICE_NAME, type FriendServiceInfo } from '#lib/types.js';
import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	async function refresh() {
		await invalidate('app:friend-services');
	}

	async function retry() {
		await invalidate(data.friend ? 'app:friend-services' : 'app:friends');
	}

	function friendServiceURL(friendAlias: string, name: string, port: number): string {
		const suffix = port > 0 ? `:${port}` : '';
		if (name === HOME_SERVICE_NAME) {
			return `http://${friendAlias}.we.localhost${suffix}`;
		}
		return `http://${name}.${friendAlias}.we.localhost${suffix}`;
	}

	function friendServiceTitle(service: FriendServiceInfo): string {
		if (service.title) {
			return service.title;
		}
		return service.name === HOME_SERVICE_NAME ? t('friendDialog.home') : service.name;
	}
</script>

<svelte:head>
	<title>{t('friendServices.pageTitle', { alias: data.alias })}</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">we-local</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">{t('friendServices.title')}</h1>
			<p class="text-sm text-slate-600 dark:text-slate-400">
				{t('friendServices.descriptionBefore')}<span class="font-mono">{data.alias}</span>{t('friendServices.descriptionAfter')}
			</p>
		</div>
		<ButtonLink href="/">{t('friendNew.back')}</ButtonLink>
	</header>

	{#if data.loadError}
		<Card>
			<div class="flex flex-col items-center gap-4 py-8 text-center">
				<p class="text-sm text-rose-600 dark:text-rose-300">{data.loadError}</p>
				<Button onclick={() => void retry()}>{t('common.retry')}</Button>
			</div>
		</Card>
	{:else if data.friend}
		{@const friend = data.friend}
		<Card
			title={t('friendServices.cardTitle', { name: friend.display_name || friend.alias })}
			description={t('friendServices.cardDescription', { alias: friend.alias })}
		>
			{#snippet actions()}
				<Button size="sm" variant="ghost" onclick={() => void refresh()}>{t('common.refresh')}</Button>
			{/snippet}

			{#await data.services}
				<LoadingState label={t('friendDialog.loading')} />
			{:then result}
				{#if result.error}
					<div class="flex flex-wrap items-center justify-between gap-2">
						<p class="text-sm text-rose-600 dark:text-rose-300" role="alert">{result.error}</p>
						<Button size="sm" onclick={() => void refresh()}>{t('common.retry')}</Button>
					</div>
				{:else if !result.services || result.services.length === 0}
					<p class="text-sm text-slate-500">{t('friendDialog.empty')}</p>
				{:else}
					<ul class="space-y-2">
						{#each result.services as service (service.name)}
							<li>
								<a
									href={friendServiceURL(friend.alias, service.name, result.port)}
									target="_blank"
									rel="noreferrer"
									class="flex flex-wrap items-center justify-between gap-2 rounded-md border border-slate-200 px-3 py-2 text-sm transition hover:border-brand-400 hover:bg-brand-500/5 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 dark:border-slate-800"
								>
									<span class="min-w-0">
										<span class="block font-medium text-slate-900 dark:text-slate-100">
											{friendServiceTitle(service)}
										</span>
										<span class="block text-xs text-slate-500">
											<span class="font-mono">{service.name}</span>{#if service.description}<span>
													· {service.description}</span
												>{/if}
										</span>
									</span>
									<span class="text-xs text-brand-600 dark:text-brand-300">{t('friendDialog.visit')}</span>
								</a>
							</li>
						{/each}
					</ul>
				{/if}
			{:catch error}
				<div class="flex flex-wrap items-center justify-between gap-2">
					<p class="text-sm text-rose-600 dark:text-rose-300" role="alert">
						{errorMessage(error)}
					</p>
					<Button size="sm" onclick={() => void refresh()}>{t('common.retry')}</Button>
				</div>
			{/await}
		</Card>
	{:else}
		<Card>
			<div class="flex flex-col items-center gap-4 py-8 text-center">
				<p class="text-sm text-slate-600 dark:text-slate-400">
					{t('friendServices.notFound', { alias: data.alias })}
				</p>
				<ButtonLink href="/">{t('friendNew.back')}</ButtonLink>
			</div>
		</Card>
	{/if}
</div>
