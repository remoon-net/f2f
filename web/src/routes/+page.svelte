<script lang="ts">
	import { onMount } from 'svelte';
	import {
		deleteFriend,
		errorMessage,
		listFriends,
		runFriendAction,
		updateFriend
	} from '#lib/api.js';
	import { notifications } from '#lib/notifications.svelte.js';
	import type { FriendRecord } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import ButtonLink from '#lib/components/ButtonLink.svelte';
	import Card from '#lib/components/Card.svelte';
	import ConfirmDialog from '#lib/components/ConfirmDialog.svelte';
	import EmptyState from '#lib/components/EmptyState.svelte';
	import LoadingState from '#lib/components/LoadingState.svelte';
	import Switch from '#lib/components/Switch.svelte';

	let friends = $state<FriendRecord[]>([]);
	let loading = $state(true);
	let loadError = $state<string | null>(null);
	let pending = $state<Record<string, boolean>>({});

	let deleteTarget = $state<FriendRecord | null>(null);
	let deleting = $state(false);
	let deleteDialogOpen = $state(false);

	const pairingAliasPattern = /^pair-[0-9a-f]{16}$/;

	function isPendingPairingFriend(friend: FriendRecord): boolean {
		return !friend.has_psk && pairingAliasPattern.test(friend.alias);
	}

	const visibleFriends = $derived(friends.filter((friend) => !isPendingPairingFriend(friend)));

	async function load(showSpinner = true) {
		if (showSpinner) {
			loading = true;
		}
		loadError = null;
		try {
			friends = await listFriends();
		} catch (error) {
			loadError = errorMessage(error);
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void load();
	});

	async function withPending(id: string, task: () => Promise<void>) {
		pending[id] = true;
		try {
			await task();
		} finally {
			delete pending[id];
		}
	}

	async function setEnabled(friend: FriendRecord, enabled: boolean) {
		await withPending(friend.id, async () => {
			try {
				await updateFriend(friend.id, { enabled });
				notifications.success(`已${enabled ? '启用' : '禁用'}好友 ${friend.alias}`);
				await load(false);
			} catch (error) {
				notifications.error(errorMessage(error));
				await load(false);
			}
		});
	}

	async function runAction(friend: FriendRecord, action: 'reconnect' | 'disconnect') {
		await withPending(friend.id, async () => {
			try {
				await runFriendAction(friend.id, action);
				notifications.success(
					action === 'reconnect' ? `已触发 ${friend.alias} 重连` : `已断开 ${friend.alias} 连接`
				);
				await load(false);
			} catch (error) {
				notifications.error(errorMessage(error));
			}
		});
	}

	function askDelete(friend: FriendRecord) {
		deleteTarget = friend;
		deleteDialogOpen = true;
	}

	async function confirmDelete() {
		if (!deleteTarget || deleting) {
			return;
		}
		deleting = true;
		try {
			await deleteFriend(deleteTarget.id);
			notifications.success(`已删除好友 ${deleteTarget.alias}`);
			deleteDialogOpen = false;
			deleteTarget = null;
			await load(false);
		} catch (error) {
			notifications.error(errorMessage(error));
		} finally {
			deleting = false;
		}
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
			<p class="text-sm text-slate-600 dark:text-slate-400">管理好友关系、密钥与连接状态。</p>
		</div>
		<div class="flex flex-wrap items-center gap-2">
			<ButtonLink href="/friends/pair/invite/">配对好友</ButtonLink>
			<ButtonLink variant="primary" href="/friends/new/">添加好友</ButtonLink>
		</div>
	</header>

	{#if loading}
		<Card>
			<LoadingState label="正在加载好友列表…" />
		</Card>
	{:else if loadError}
		<Card>
			<div class="flex flex-col items-center gap-4 py-8 text-center">
				<p class="text-sm text-rose-600 dark:text-rose-300">{loadError}</p>
				<Button onclick={() => void load()}>重试</Button>
			</div>
		</Card>
	{:else}
		<Card title="好友列表" description={`共 ${visibleFriends.length} 位好友`}>
			{#if visibleFriends.length === 0}
				<EmptyState title="还没有好友" description="添加好友或使用配对邀请后即可通过隧道访问彼此的主页与服务。">
					{#snippet action()}
						<div class="flex flex-wrap justify-center gap-2">
							<ButtonLink variant="primary" href="/friends/new/">添加第一个好友</ButtonLink>
							<ButtonLink href="/friends/pair/join/">配对添加好友</ButtonLink>
						</div>
					{/snippet}
				</EmptyState>
			{:else}
				<ul class="space-y-3">
					{#each visibleFriends as friend (friend.id)}
						<li
							class="rounded-lg border border-slate-200 bg-slate-50 p-4 dark:border-slate-800 dark:bg-slate-950/40"
						>
							<div class="flex flex-wrap items-start justify-between gap-4">
								<a
									href={`/friends/${encodeURIComponent(friend.alias)}/services/`}
									class="-m-1 flex min-w-0 flex-1 items-start gap-2 rounded-lg p-1 text-left transition hover:bg-slate-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 dark:hover:bg-slate-800/50"
								>
									<span
										class="mt-0.5 inline-flex h-4 w-4 shrink-0 items-center justify-center text-[10px] text-slate-500"
										aria-hidden="true"
									>
										▶
									</span>
									<span class="min-w-0 space-y-1">
										<span class="flex flex-wrap items-center gap-2">
											<span
												class="font-mono text-sm font-semibold text-slate-900 dark:text-slate-100"
											>
												{friend.alias}
											</span>
											<span
												class="rounded-full border px-2 py-0.5 text-[11px] {friend.enabled
													? 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300'
													: 'border-slate-300 bg-slate-100 text-slate-600 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-400'}"
											>
												{friend.enabled ? '已启用' : '已禁用'}
											</span>
											<span
												class="rounded-full border px-2 py-0.5 text-[11px] {friend.has_psk
													? 'border-brand-500/30 bg-brand-500/10 text-brand-700 dark:text-brand-300'
													: 'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-300'}"
											>
												{friend.has_psk ? '已配置 PSK' : '未配置 PSK'}
											</span>
										</span>
										{#if friend.display_name}
											<span class="block text-sm text-slate-700 dark:text-slate-300">
												{friend.display_name}
											</span>
										{/if}
										<span class="block text-xs text-slate-500">查看好友提供的服务</span>
									</span>
								</a>
								<div class="flex flex-wrap items-center gap-2">
									<Switch
										checked={friend.enabled}
										ariaLabel={`启用好友 ${friend.alias}`}
										disabled={Boolean(pending[friend.id])}
										onchange={(next) => void setEnabled(friend, next)}
									/>
									<Button
										size="sm"
										disabled={Boolean(pending[friend.id])}
										onclick={() => void runAction(friend, 'reconnect')}
									>
										重连
									</Button>
									<Button
										size="sm"
										disabled={Boolean(pending[friend.id])}
										onclick={() => void runAction(friend, 'disconnect')}
									>
										断开
									</Button>
									<Button
										size="sm"
										variant="danger"
										disabled={Boolean(pending[friend.id])}
										onclick={() => askDelete(friend)}
									>
										删除
									</Button>
								</div>
							</div>

							<dl class="mt-4 grid gap-3 text-xs sm:grid-cols-2">
								<div class="space-y-1">
									<dt class="text-slate-500">identity_public</dt>
									<dd class="break-all font-mono text-slate-700 dark:text-slate-300">
										{friend.identity_public}
									</dd>
								</div>
								<div class="space-y-1">
									<dt class="text-slate-500">Whip URLs</dt>
									<dd class="space-y-1 text-slate-700 dark:text-slate-300">
										{#if friend.whip_urls && friend.whip_urls.length > 0}
											{#each friend.whip_urls as url, index (url + index)}
												<div class="break-all font-mono">{url}</div>
											{/each}
										{:else}
											<span class="text-slate-500">未配置</span>
										{/if}
									</dd>
								</div>
							</dl>
						</li>
					{/each}
				</ul>
			{/if}
		</Card>
	{/if}
</div>

<ConfirmDialog
	bind:open={deleteDialogOpen}
	title="删除好友"
	description={deleteTarget
		? `确定删除好友 ${deleteTarget.alias} 吗？该操作会同时断开连接，且不可恢复。`
		: ''}
	confirmLabel="删除"
	loading={deleting}
	onconfirm={() => void confirmDelete()}
	onclose={() => {
		if (!deleting) {
			deleteTarget = null;
		}
	}}
/>
