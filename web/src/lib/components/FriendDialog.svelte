<script lang="ts">
	import { onMount } from 'svelte';
	import { errorMessage, getFriendServices } from '#lib/api.js';
	import { t } from '#lib/i18n.svelte.js';
	import { HOME_SERVICE_NAME, type FriendRecord, type FriendServiceInfo } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import LoadingState from '#lib/components/LoadingState.svelte';

	let {
		friend,
		onclose
	}: {
		friend: FriendRecord;
		onclose?: () => void;
	} = $props();

	let dialog = $state<HTMLDialogElement | null>(null);
	let requestSeq = 0;

	let loadingServices = $state(true);
	let services = $state<FriendServiceInfo[] | null>(null);
	let servicesError = $state<string | null>(null);
	let port = $state(0);

	onMount(() => {
		dialog?.showModal();
		void loadServices(friend);
		return () => {
			requestSeq += 1;
		};
	});

	function friendServiceURL(friendAlias: string, name: string, servicePort: number): string {
		const suffix = servicePort > 0 ? `:${servicePort}` : '';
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

	async function loadServices(target: FriendRecord) {
		const seq = ++requestSeq;
		loadingServices = true;
		services = null;
		servicesError = null;
		port = 0;
		try {
			const result = await getFriendServices(target.id);
			if (seq !== requestSeq) {
				return;
			}
			services = result.services;
			port = result.port;
		} catch (error) {
			if (seq !== requestSeq) {
				return;
			}
			servicesError = errorMessage(error);
		} finally {
			if (seq === requestSeq) {
				loadingServices = false;
			}
		}
	}

	function close() {
		onclose?.();
	}
</script>

<dialog
	bind:this={dialog}
	onclose={() => {
		close();
	}}
	oncancel={(event) => {
		event.preventDefault();
		close();
	}}
	class="m-auto max-h-[calc(100dvh-2rem)] w-[min(32rem,calc(100vw-2rem))] overflow-y-auto overscroll-contain rounded-xl border border-slate-200 bg-white p-0 text-slate-900 shadow-2xl backdrop:bg-slate-900/40 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100 dark:backdrop:bg-slate-950/70"
>
	<div class="space-y-5 p-5">
			<header class="flex items-start justify-between gap-3">
				<div class="min-w-0 space-y-1">
					<h2 class="truncate text-base font-semibold text-slate-900 dark:text-slate-100">
						{friend.display_name || friend.alias}
					</h2>
					<p class="text-xs text-slate-500">
						{t('friendDialog.alias')} <span class="font-mono">{friend.alias}</span>
					</p>
				</div>
				<button
					type="button"
					aria-label={t('common.close')}
					onclick={close}
					class="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-md text-slate-500 transition hover:bg-slate-100 hover:text-slate-900 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-100"
				>
					✕
				</button>
			</header>

			<section class="space-y-2">
				<div class="flex items-center justify-between gap-2">
					<h3 class="text-sm font-medium text-slate-800 dark:text-slate-200">{t('friendDialog.services')}</h3>
					<Button
						size="sm"
						variant="ghost"
						loading={loadingServices}
						onclick={() => void loadServices(friend)}
					>
						{t('common.refresh')}
					</Button>
				</div>

				{#if loadingServices}
					<LoadingState label={t('friendDialog.loading')} />
				{:else if servicesError}
					<div class="flex flex-wrap items-center justify-between gap-2">
						<p class="text-sm text-rose-600 dark:text-rose-300" role="alert">{servicesError}</p>
						<Button size="sm" onclick={() => void loadServices(friend)}>{t('common.retry')}</Button>
					</div>
				{:else if !services || services.length === 0}
					<p class="text-sm text-slate-500">{t('friendDialog.empty')}</p>
				{:else}
					<ul class="space-y-2">
						{#each services as service (service.name)}
							<li>
								<a
									href={friendServiceURL(friend.alias, service.name, port)}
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
			</section>
	</div>
</dialog>
