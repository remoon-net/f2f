<script lang="ts">
	import { page } from '$app/state';
	import { errorMessage, getFriendServices, listFriends } from '#lib/api.js';
	import type { FriendRecord, FriendServicesResponse } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import ButtonLink from '#lib/components/ButtonLink.svelte';
	import Card from '#lib/components/Card.svelte';
	import LoadingState from '#lib/components/LoadingState.svelte';

	const alias = $derived(page.params.alias ?? '');

	let friend = $state<FriendRecord | null>(null);
	let loading = $state(true);
	let loadError = $state<string | null>(null);
	let data = $state<FriendServicesResponse | null>(null);
	let servicesLoading = $state(false);
	let servicesError = $state<string | null>(null);
	let loadedAlias = '';

	$effect(() => {
		const next = alias;
		if (next && next !== loadedAlias) {
			loadedAlias = next;
			void load(next);
		}
	});

	async function load(name: string) {
		loading = true;
		loadError = null;
		servicesError = null;
		data = null;
		try {
			const friends = await listFriends();
			const found = friends.find((item) => item.alias === name) ?? null;
			friend = found;
			if (!found) {
				loadError = `好友 ${name} 不存在`;
				return;
			}
			await loadServices(found.id);
		} catch (error) {
			loadError = errorMessage(error);
		} finally {
			loading = false;
		}
	}

	async function loadServices(id: string) {
		servicesLoading = true;
		servicesError = null;
		try {
			data = await getFriendServices(id);
		} catch (error) {
			servicesError = errorMessage(error);
		} finally {
			servicesLoading = false;
		}
	}

	function friendServiceURL(friendAlias: string, name: string, port: number): string {
		const suffix = port > 0 ? `:${port}` : '';
		return `http://${name}.${friendAlias}.we.localhost${suffix}`;
	}
</script>

<svelte:head>
	<title>{alias} 的服务 · we-local</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">we-local</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">好友提供的服务</h1>
			<p class="text-sm text-slate-600 dark:text-slate-400">
				通过隧道读取 <span class="font-mono">{alias}</span> 的服务发现信息。
			</p>
		</div>
		<ButtonLink href="/">返回好友列表</ButtonLink>
	</header>

	{#if loading}
		<Card>
			<LoadingState label="正在读取好友信息…" />
		</Card>
	{:else if loadError}
		<Card>
			<div class="flex flex-col items-center gap-4 py-8 text-center">
				<p class="text-sm text-rose-600 dark:text-rose-300">{loadError}</p>
				<Button onclick={() => void load(alias)}>重试</Button>
			</div>
		</Card>
	{:else if friend}
		<Card
			title={`${friend.display_name || friend.alias} 提供的服务`}
			description={`好友别名 ${friend.alias}`}
		>
			{#snippet actions()}
				<Button
					size="sm"
					variant="ghost"
					loading={servicesLoading}
					onclick={() => void loadServices(friend!.id)}
				>
					刷新
				</Button>
			{/snippet}

			{#if servicesLoading && !data}
				<div
					class="flex items-center gap-2 py-2 text-sm text-slate-600 dark:text-slate-400"
					role="status"
				>
					<span
						class="h-3.5 w-3.5 animate-spin rounded-full border-2 border-slate-300 border-t-brand-500 dark:border-slate-600 dark:border-t-brand-400"
						aria-hidden="true"
					></span>
					正在读取好友服务…
				</div>
			{:else if servicesError}
				<div class="flex flex-wrap items-center justify-between gap-2">
					<p class="text-sm text-rose-600 dark:text-rose-300" role="alert">{servicesError}</p>
					<Button size="sm" onclick={() => void loadServices(friend!.id)}>重试</Button>
				</div>
			{:else if !data || data.services.length === 0}
				<p class="text-sm text-slate-500">该好友暂未提供任何服务</p>
			{:else}
				<ul class="space-y-2">
					{#each data.services as service (service.name)}
						<li>
							<a
								href={friendServiceURL(friend.alias, service.name, data.port)}
								target="_blank"
								rel="noreferrer"
								class="flex flex-wrap items-center justify-between gap-2 rounded-md border border-slate-200 px-3 py-2 text-sm transition hover:border-brand-400 hover:bg-brand-500/5 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 dark:border-slate-800"
							>
								<span class="min-w-0">
									<span class="block font-medium text-slate-900 dark:text-slate-100">
										{service.title || service.name}
									</span>
									<span class="block text-xs text-slate-500">
										<span class="font-mono">{service.name}</span>{#if service.description}<span>
												· {service.description}</span
											>{/if}
									</span>
								</span>
								<span class="text-xs text-brand-600 dark:text-brand-300">访问 ↗</span>
							</a>
						</li>
					{/each}
				</ul>
			{/if}
		</Card>
	{/if}
</div>
