<script lang="ts">
	import { onMount } from 'svelte';
	import { invalidate } from '$app/navigation';
	import { page } from '$app/state';
	import { errorMessage, getFriendStatuses, runFriendAction, updateFriend } from '#lib/api.js';
	import { t } from '#lib/i18n.svelte.js';
	import { notifications } from '#lib/notifications.svelte.js';
	import type { FriendRecord, FriendStatusItem } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import ButtonLink from '#lib/components/ButtonLink.svelte';
	import Card from '#lib/components/Card.svelte';
	import EmptyState from '#lib/components/EmptyState.svelte';
	import FriendDialog from '#lib/components/FriendDialog.svelte';
	import FriendManageDialog from '#lib/components/FriendManageDialog.svelte';
	import FriendStatusBadge from '#lib/components/FriendStatusBadge.svelte';
	import Input from '#lib/components/Input.svelte';
	import Switch from '#lib/components/Switch.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let selectedFriendID = $state<string | null>(null);
	let servicesFriendID = $state<string | null>(null);
	let busyFriendID = $state<string | null>(null);
	let liveStatuses = $state<FriendStatusItem[] | null>(null);
	let query = $state(page.url.searchParams.get('q') ?? '');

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

	const visibleFriends = $derived(data.friends.filter((friend) => !isPendingPairingFriend(friend)));
	const normalizedQuery = $derived(query.trim().toLowerCase());
	const filteredFriends = $derived(
		normalizedQuery ? visibleFriends.filter((friend) => matchesQuery(friend, normalizedQuery)) : visibleFriends
	);
	const selectedFriend = $derived(
		selectedFriendID
			? (visibleFriends.find((friend) => friend.id === selectedFriendID) ?? null)
			: null
	);
	const servicesFriend = $derived(
		servicesFriendID
			? (visibleFriends.find((friend) => friend.id === servicesFriendID) ?? null)
			: null
	);

	function closeFriendDialog() {
		selectedFriendID = null;
	}

	function matchesQuery(friend: FriendRecord, keyword: string): boolean {
		return (
			friend.alias.toLowerCase().includes(keyword) ||
			(friend.display_name?.toLowerCase().includes(keyword) ?? false)
		);
	}

	function closeServicesDialog() {
		servicesFriendID = null;
	}

	async function runFriendTask(friend: FriendRecord, task: () => Promise<void>) {
		if (busyFriendID) {
			return;
		}
		busyFriendID = friend.id;
		try {
			await task();
		} catch (error) {
			notifications.error(errorMessage(error));
		} finally {
			busyFriendID = null;
			await invalidate('app:friends');
		}
	}

	async function setFriendEnabled(friend: FriendRecord, enabled: boolean) {
		await runFriendTask(friend, async () => {
			await updateFriend(friend.id, { enabled });
			notifications.success(
				t(enabled ? 'friends.enabledToast' : 'friends.disabledToast', { alias: friend.alias })
			);
		});
	}

	async function triggerFriendAction(friend: FriendRecord, action: 'reconnect' | 'disconnect') {
		await runFriendTask(friend, async () => {
			await runFriendAction(friend.id, action);
			notifications.success(
				t(action === 'reconnect' ? 'friends.reconnectToast' : 'friends.disconnectToast', {
					alias: friend.alias
				})
			);
		});
	}
</script>

<svelte:head>
	<title>{t('friends.pageTitle')}</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">we-local</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">{t('friends.title')}</h1>
			<p class="text-sm text-slate-600 dark:text-slate-400">{t('friends.description')}</p>
		</div>
		<div class="flex flex-wrap items-center gap-2">
			<ButtonLink href="/">{t('friends.backHome')}</ButtonLink>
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
						<label class="sr-only" for="friend-manage-search">{t('friends.search')}</label>
						<Input
							id="friend-manage-search"
							type="search"
							placeholder={t('friends.search')}
							bind:value={query}
						/>
					</div>
				{/if}
			{/snippet}
			{#if visibleFriends.length === 0}
				<EmptyState title={t('friends.emptyTitle')} description={t('friends.emptyDescription')}>
					{#snippet action()}
						<div class="flex flex-wrap justify-center gap-2">
							<ButtonLink variant="primary" href="/friends/new/">{t('friends.addFirst')}</ButtonLink>
							<ButtonLink href="/friends/pair/join/">{t('friends.pairAdd')}</ButtonLink>
						</div>
					{/snippet}
				</EmptyState>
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
						{@const busy = busyFriendID === friend.id}
						<li
							class="grid grid-cols-5 items-center gap-1.5 rounded-lg border border-slate-200 bg-slate-50 px-3 py-3 dark:border-slate-800 dark:bg-slate-950/40 sm:flex sm:flex-wrap sm:gap-3 sm:px-4"
						>
							<div class="col-span-3 row-start-1 min-w-0 text-left sm:col-auto sm:row-auto sm:flex-1">
								<span class="block min-w-0">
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
							</div>
							<Button
								size="sm"
								class="col-span-2 col-start-1 row-start-2 whitespace-nowrap sm:col-auto sm:row-auto"
								disabled={busyFriendID !== null}
								onclick={() => (servicesFriendID = friend.id)}
							>
								{t('friends.viewServices')}
							</Button>
							<span
								class="col-span-2 col-start-4 row-start-1 flex items-center justify-end gap-1.5 text-xs text-slate-500 dark:text-slate-400 sm:col-auto sm:row-auto sm:justify-start"
							>
								{t('friends.enabled')}
								<Switch
									checked={friend.enabled}
									ariaLabel={t('friends.enableAria', { alias: friend.alias })}
									disabled={busyFriendID !== null}
									onchange={(next) => void setFriendEnabled(friend, next)}
								/>
							</span>
							<Button
								size="sm"
								class="col-start-3 row-start-2 whitespace-nowrap sm:col-auto sm:row-auto"
								disabled={busyFriendID !== null}
								onclick={() => void triggerFriendAction(friend, 'reconnect')}
							>
								{t('friends.reconnect')}
							</Button>
							<Button
								size="sm"
								class="col-start-4 row-start-2 whitespace-nowrap sm:col-auto sm:row-auto"
								disabled={busyFriendID !== null}
								onclick={() => void triggerFriendAction(friend, 'disconnect')}
							>
								{t('friends.disconnect')}
							</Button>
							<Button
								size="sm"
								variant="primary"
								class="col-start-5 row-start-2 whitespace-nowrap sm:col-auto sm:row-auto"
								disabled={busy}
								onclick={() => (selectedFriendID = friend.id)}
							>
								{t('friends.manage')}
							</Button>
						</li>
					{/each}
				</ul>
			{/if}
		</Card>
	{/if}
</div>

{#if selectedFriend}
	<FriendManageDialog
		friend={selectedFriend}
		profiles={data.profiles}
		onclose={closeFriendDialog}
	/>
{/if}

{#if servicesFriend}
	<FriendDialog friend={servicesFriend} onclose={closeServicesDialog} />
{/if}
