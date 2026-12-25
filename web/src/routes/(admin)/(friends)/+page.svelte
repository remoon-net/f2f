<script lang="ts">
	import { onMount } from 'svelte';
	import { invalidate } from '$app/navigation';
	import { getFriendStatuses } from '#lib/api.js';
	import { t } from '#lib/i18n.svelte.js';
	import type { FriendRecord, FriendStatusItem } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import ButtonLink from '#lib/components/ButtonLink.svelte';
	import Card from '#lib/components/Card.svelte';
	import EmptyState from '#lib/components/EmptyState.svelte';
	import FriendDialog from '#lib/components/FriendDialog.svelte';
	import FriendStatusBadge from '#lib/components/FriendStatusBadge.svelte';
	import Input from '#lib/components/Input.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let selectedFriendID = $state<string | null>(null);
	let liveStatuses = $state<FriendStatusItem[] | null>(null);
	let query = $state('');

	const statusByID = $derived(
		new Map((liveStatuses ?? data.friendStatuses ?? []).map((item) => [item.id, item.state]))
	);

	onMount(() => {
		let active = true;
		async function refreshStatuses() {
			try {
				const result = await getFriendStatuses();
				if (active) {
					liveStatuses = result.items;
				}
			} catch {
				// 保留上一次状态展示
			}
		}
		void refreshStatuses();
		const timer = setInterval(() => void refreshStatuses(), 3000);
		return () => {
			active = false;
			clearInterval(timer);
		};
	});

	function isPendingPairingFriend(friend: FriendRecord): boolean {
		return !friend.has_psk && !friend.peer_public && Boolean(friend.pairing_code);
	}

	const realFriends = $derived(data.friends.filter((friend) => !isPendingPairingFriend(friend)));
	const visibleFriends = $derived(realFriends.filter((friend) => friend.enabled));
	const normalizedQuery = $derived(query.trim().toLowerCase());
	const filteredFriends = $derived(
		normalizedQuery ? visibleFriends.filter((friend) => matchesQuery(friend, normalizedQuery)) : visibleFriends
	);
	const selectedFriend = $derived(
		selectedFriendID
			? (visibleFriends.find((friend) => friend.id === selectedFriendID) ?? null)
			: null
	);

	function matchesQuery(friend: FriendRecord, keyword: string): boolean {
		return (
			friend.alias.toLowerCase().includes(keyword) ||
			(friend.display_name?.toLowerCase().includes(keyword) ?? false)
		);
	}

	function closeFriendDialog() {
		selectedFriendID = null;
	}
</script>

<svelte:head>
	<title>{t('home.pageTitle')}</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">we-local</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">{t('home.title')}</h1>
			<p class="text-sm text-slate-600 dark:text-slate-400">{t('home.description')}</p>
		</div>
		<div class="flex flex-wrap items-center gap-2">
			<ButtonLink href="/friends/">{t('friends.title')}</ButtonLink>
			<ButtonLink href="/friends/pair/invite/">{t('friends.pair')}</ButtonLink>
			<ButtonLink variant="primary" href="/friends/new/">{t('friends.add')}</ButtonLink>
		</div>
	</header>

	{#if data.friendsError}
		<Card>
			<div class="flex flex-col items-center gap-4 py-8 text-center">
				<p class="text-sm text-rose-600 dark:text-rose-300">{data.friendsError}</p>
				<Button onclick={() => void invalidate('app:friends')}>{t('common.retry')}</Button>
			</div>
		</Card>
	{:else}
		<Card
			title={t('friends.listTitle')}
			description={normalizedQuery
				? t('friends.matchCount', {
						matched: filteredFriends.length,
						total: visibleFriends.length
					})
				: t('friends.totalCount', { total: visibleFriends.length })}
		>
			{#snippet actions()}
				{#if visibleFriends.length > 0}
					<div class="w-full sm:w-64">
						<label class="sr-only" for="friends-search">{t('friends.search')}</label>
						<Input id="friends-search" type="search" placeholder={t('friends.search')} bind:value={query} />
					</div>
				{/if}
			{/snippet}
			{#if visibleFriends.length === 0}
				{#if realFriends.length === 0}
					<EmptyState title={t('friends.emptyTitle')} description={t('friends.emptyDescription')}>
						{#snippet action()}
							<div class="flex flex-wrap justify-center gap-2">
								<ButtonLink variant="primary" href="/friends/new/">{t('friends.addFirst')}</ButtonLink>
								<ButtonLink href="/friends/pair/join/">{t('friends.pairAdd')}</ButtonLink>
							</div>
						{/snippet}
					</EmptyState>
				{:else}
					<EmptyState title={t('home.noEnabledTitle')} description={t('home.noEnabledDescription')}>
						{#snippet action()}
							<ButtonLink variant="primary" href="/friends/">{t('home.goManage')}</ButtonLink>
						{/snippet}
					</EmptyState>
				{/if}
			{:else if filteredFriends.length === 0}
				<EmptyState
					title={t('friends.noMatchTitle')}
					description={t('friends.noMatchDescription', { query: query.trim() })}
				>
					{#snippet action()}
						<Button onclick={() => (query = '')}>{t('friends.clearSearch')}</Button>
					{/snippet}
				</EmptyState>
			{:else}
				<ul class="space-y-2">
					{#each filteredFriends as friend (friend.id)}
						<li
							class="flex flex-wrap items-center gap-3 rounded-lg border border-slate-200 bg-slate-50 px-4 py-3 transition hover:border-brand-400 hover:bg-brand-500/5 dark:border-slate-800 dark:bg-slate-950/40"
						>
							<button
								type="button"
								onclick={() => (selectedFriendID = friend.id)}
								class="flex min-w-0 flex-1 items-center gap-3 rounded-lg text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400"
							>
								<span class="min-w-0">
									<span class="flex items-center gap-2">
										<span class="truncate font-mono text-sm font-semibold text-slate-900 dark:text-slate-100">
											{friend.alias}
										</span>
										<FriendStatusBadge state={statusByID.get(friend.id)} />
									</span>
									{#if friend.display_name}
										<span class="block truncate text-xs text-slate-500">
											{friend.display_name}
										</span>
									{/if}
								</span>
							</button>
							<span class="flex shrink-0 items-center gap-2">
								<ButtonLink
									size="sm"
									href={`/friends/?q=${encodeURIComponent(friend.alias)}`}
									ariaLabel={t('home.manageAria', { alias: friend.alias })}
								>
									{t('friends.title')}
								</ButtonLink>
								<button
									type="button"
									onclick={() => (selectedFriendID = friend.id)}
									class="rounded-lg px-2 py-1 text-xs font-medium text-brand-600 transition hover:bg-brand-500/10 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 dark:text-brand-300"
								>
									{t('home.viewServices')}
								</button>
							</span>
						</li>
					{/each}
				</ul>
			{/if}
		</Card>
	{/if}
</div>

{#if selectedFriend}
	<FriendDialog friend={selectedFriend} onclose={closeFriendDialog} />
{/if}
