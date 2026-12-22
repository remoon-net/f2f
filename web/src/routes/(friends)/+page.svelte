<script lang="ts">
	import { onMount } from 'svelte';
	import { invalidate } from '$app/navigation';
	import { getFriendStatuses } from '#lib/api.js';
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

	const pairingAliasPattern = /^pair-[0-9a-f]{16}$/;

	function isPendingPairingFriend(friend: FriendRecord): boolean {
		return !friend.has_psk && pairingAliasPattern.test(friend.alias);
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
	<title>好友 · we-local</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">we-local</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">好友</h1>
			<p class="text-sm text-slate-600 dark:text-slate-400">点击好友查看其提供的服务。</p>
		</div>
		<div class="flex flex-wrap items-center gap-2">
			<ButtonLink href="/friends/">好友管理</ButtonLink>
			<ButtonLink href="/friends/pair/invite/">配对好友</ButtonLink>
			<ButtonLink variant="primary" href="/friends/new/">添加好友</ButtonLink>
		</div>
	</header>

	{#if data.friendsError}
		<Card>
			<div class="flex flex-col items-center gap-4 py-8 text-center">
				<p class="text-sm text-rose-600 dark:text-rose-300">{data.friendsError}</p>
				<Button onclick={() => void invalidate('app:friends')}>重试</Button>
			</div>
		</Card>
	{:else}
		<Card
			title="好友列表"
			description={normalizedQuery
				? `匹配 ${filteredFriends.length} / ${visibleFriends.length} 位好友`
				: `共 ${visibleFriends.length} 位好友`}
		>
			{#snippet actions()}
				{#if visibleFriends.length > 0}
					<div class="w-full sm:w-64">
						<label class="sr-only" for="friends-search">搜索好友</label>
						<Input id="friends-search" type="search" placeholder="搜索好友" bind:value={query} />
					</div>
				{/if}
			{/snippet}
			{#if visibleFriends.length === 0}
				{#if realFriends.length === 0}
					<EmptyState title="还没有好友" description="添加好友或使用配对邀请后即可通过隧道访问彼此的主页与服务。">
						{#snippet action()}
							<div class="flex flex-wrap justify-center gap-2">
								<ButtonLink variant="primary" href="/friends/new/">添加第一个好友</ButtonLink>
								<ButtonLink href="/friends/pair/join/">配对添加好友</ButtonLink>
							</div>
						{/snippet}
					</EmptyState>
				{:else}
					<EmptyState title="暂无已启用的好友" description="请到好友管理页启用好友后查看。">
						{#snippet action()}
							<ButtonLink variant="primary" href="/friends/">前往好友管理</ButtonLink>
						{/snippet}
					</EmptyState>
				{/if}
			{:else if filteredFriends.length === 0}
				<EmptyState title="没有匹配的好友" description={`没有找到与「${query.trim()}」匹配的好友。`}>
					{#snippet action()}
						<Button onclick={() => (query = '')}>清空搜索</Button>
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
									ariaLabel={`在好友管理中查看 ${friend.alias}`}
								>
									好友管理
								</ButtonLink>
								<button
									type="button"
									onclick={() => (selectedFriendID = friend.id)}
									class="rounded-lg px-2 py-1 text-xs font-medium text-brand-600 transition hover:bg-brand-500/10 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 dark:text-brand-300"
								>
									查看服务 →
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
