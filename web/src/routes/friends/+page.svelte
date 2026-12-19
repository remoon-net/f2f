<script lang="ts">
	import { onMount } from 'svelte';
	import {
		ApiError,
		createFriend,
		deleteFriend,
		errorMessage,
		listFriends,
		runFriendAction,
		updateFriend
	} from '#lib/api.js';
	import { notifications } from '#lib/notifications.svelte.js';
	import type { FriendRecord } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import Card from '#lib/components/Card.svelte';
	import ConfirmDialog from '#lib/components/ConfirmDialog.svelte';
	import EmptyState from '#lib/components/EmptyState.svelte';
	import FieldError from '#lib/components/FieldError.svelte';
	import Input from '#lib/components/Input.svelte';
	import LoadingState from '#lib/components/LoadingState.svelte';
	import Switch from '#lib/components/Switch.svelte';
	import Textarea from '#lib/components/Textarea.svelte';

	let friends = $state<FriendRecord[]>([]);
	let loading = $state(true);
	let loadError = $state<string | null>(null);
	let pending = $state<Record<string, boolean>>({});

	let showForm = $state(false);
	let submitting = $state(false);
	let formError = $state<string | null>(null);
	let fieldErrors = $state<Record<string, string>>({});
	let form = $state({
		alias: '',
		display_name: '',
		peer_public: '',
		psk: '',
		pairing_code: '',
		whip_urls: '',
		enabled: true
	});

	let deleteTarget = $state<FriendRecord | null>(null);
	let deleting = $state(false);
	let deleteDialogOpen = $state(false);

	function parseWhipUrls(raw: string): string[] {
		return raw
			.split(/\r?\n/)
			.map((line) => line.trim())
			.filter(Boolean);
	}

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

	function resetForm() {
		form = {
			alias: '',
			display_name: '',
			peer_public: '',
			psk: '',
			pairing_code: '',
			whip_urls: '',
			enabled: true
		};
		fieldErrors = {};
		formError = null;
	}

	function openCreateForm() {
		resetForm();
		showForm = true;
	}

	function closeCreateForm() {
		if (submitting) {
			return;
		}
		showForm = false;
		resetForm();
	}

	async function submitCreate(event: SubmitEvent) {
		event.preventDefault();
		if (submitting) {
			return;
		}
		submitting = true;
		fieldErrors = {};
		formError = null;
		try {
			const created = await createFriend({
				alias: form.alias.trim(),
				display_name: form.display_name.trim(),
				peer_public: form.peer_public.trim(),
				psk: form.psk.trim() || undefined,
				pairing_code: form.pairing_code.trim() || undefined,
				whip_urls: parseWhipUrls(form.whip_urls),
				enabled: form.enabled
			});
			notifications.success(`已添加好友 ${created.alias}`);
			showForm = false;
			resetForm();
			await load(false);
		} catch (error) {
			if (error instanceof ApiError) {
				fieldErrors = error.fieldErrors();
				formError = error.message;
			} else {
				formError = errorMessage(error);
			}
		} finally {
			submitting = false;
		}
	}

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
	<title>好友 · well-net</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-sky-400">well-net</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">好友</h1>
			<p class="text-sm text-slate-400">管理好友关系、密钥与连接状态。</p>
		</div>
		<Button variant="primary" onclick={openCreateForm}>添加好友</Button>
	</header>

	{#if showForm}
		<Card title="添加好友" description="填写好友关系的公钥与认证信息，内部密钥由服务端自动生成。">
			<form class="space-y-5" onsubmit={submitCreate}>
				{#if formError && Object.keys(fieldErrors).length === 0}
					<p
						class="rounded-lg border border-rose-500/40 bg-rose-500/10 px-3 py-2 text-sm text-rose-200"
						role="alert"
					>
						{formError}
					</p>
				{/if}

				<div class="grid gap-5 sm:grid-cols-2">
					<div class="space-y-1.5">
						<label for="friend-alias" class="block text-sm font-medium text-slate-200">
							别名 <span class="text-rose-400">*</span>
						</label>
						<Input
							id="friend-alias"
							bind:value={form.alias}
							placeholder="alice"
							disabled={submitting}
							invalid={Boolean(fieldErrors.alias)}
							maxlength={32}
						/>
						<p class="text-xs text-slate-500">
							小写字母、数字或 -，长度 1-32，对应 &lt;alias&gt;.well.localhost
						</p>
						<FieldError message={fieldErrors.alias} />
					</div>

					<div class="space-y-1.5">
						<label for="friend-display-name" class="block text-sm font-medium text-slate-200">
							显示名称
						</label>
						<Input
							id="friend-display-name"
							bind:value={form.display_name}
							placeholder="Alice"
							disabled={submitting}
							invalid={Boolean(fieldErrors.display_name)}
							maxlength={100}
						/>
						<FieldError message={fieldErrors.display_name} />
					</div>
				</div>

				<div class="space-y-1.5">
					<label for="friend-peer-public" class="block text-sm font-medium text-slate-200">
						对方公钥 <span class="text-rose-400">*</span>
					</label>
					<Input
						id="friend-peer-public"
						bind:value={form.peer_public}
						placeholder="64 位十六进制"
						disabled={submitting}
						invalid={Boolean(fieldErrors.peer_public)}
						class="font-mono"
					/>
					<p class="text-xs text-slate-500">好友在该关系中的 X25519 公钥（hex，32 字节）</p>
					<FieldError message={fieldErrors.peer_public} />
				</div>

				<div class="grid gap-5 sm:grid-cols-2">
					<div class="space-y-1.5">
						<label for="friend-psk" class="block text-sm font-medium text-slate-200">PSK</label>
						<Input
							id="friend-psk"
							type="password"
							bind:value={form.psk}
							placeholder="64 位十六进制，可选"
							disabled={submitting}
							invalid={Boolean(fieldErrors.psk)}
							class="font-mono"
						/>
						<p class="text-xs text-slate-500">与配对码至少填写一个</p>
						<FieldError message={fieldErrors.psk} />
					</div>

					<div class="space-y-1.5">
						<label for="friend-pairing-code" class="block text-sm font-medium text-slate-200">
							配对码
						</label>
						<Input
							id="friend-pairing-code"
							bind:value={form.pairing_code}
							placeholder="如 6 位数字"
							disabled={submitting}
							invalid={Boolean(fieldErrors.pairing_code)}
							maxlength={128}
						/>
						<p class="text-xs text-slate-500">首次配对时使用，与 PSK 至少填写一个</p>
						<FieldError message={fieldErrors.pairing_code} />
					</div>
				</div>

				<div class="space-y-1.5">
					<label for="friend-whip-urls" class="block text-sm font-medium text-slate-200">
						Whip URLs
					</label>
					<Textarea
						id="friend-whip-urls"
						bind:value={form.whip_urls}
						placeholder={'wss://linker.example.com/api/salt/whip/ep\n每行一个地址'}
						disabled={submitting}
						invalid={Boolean(fieldErrors.whip_urls)}
						rows={3}
						class="font-mono"
					/>
					<p class="text-xs text-slate-500">出站拨号地址，每行一个；留空表示只接受对方连接</p>
					<FieldError message={fieldErrors.whip_urls} />
				</div>

				<div class="flex flex-wrap items-center justify-between gap-4">
					<Switch bind:checked={form.enabled} label="创建后立即启用" disabled={submitting} />
					<div class="flex items-center gap-2">
						<Button variant="ghost" disabled={submitting} onclick={closeCreateForm}>取消</Button>
						<Button variant="primary" type="submit" loading={submitting}>添加好友</Button>
					</div>
				</div>
			</form>
		</Card>
	{/if}

	{#if loading}
		<Card>
			<LoadingState label="正在加载好友列表…" />
		</Card>
	{:else if loadError}
		<Card>
			<div class="flex flex-col items-center gap-4 py-8 text-center">
				<p class="text-sm text-rose-300">{loadError}</p>
				<Button onclick={() => void load()}>重试</Button>
			</div>
		</Card>
	{:else}
		<Card title="好友列表" description={`共 ${friends.length} 位好友`}>
			{#if friends.length === 0}
				<EmptyState title="还没有好友" description="添加好友后即可通过隧道访问彼此的主页与服务。">
					{#snippet action()}
						<Button variant="primary" onclick={openCreateForm}>添加第一个好友</Button>
					{/snippet}
				</EmptyState>
			{:else}
				<ul class="space-y-3">
					{#each friends as friend (friend.id)}
						<li class="rounded-lg border border-slate-800 bg-slate-950/40 p-4">
							<div class="flex flex-wrap items-start justify-between gap-4">
								<div class="min-w-0 space-y-1">
									<div class="flex flex-wrap items-center gap-2">
										<h3 class="font-mono text-sm font-semibold text-slate-100">{friend.alias}</h3>
										<span
											class="rounded-full border px-2 py-0.5 text-[11px] {friend.enabled
												? 'border-emerald-500/30 bg-emerald-500/10 text-emerald-300'
												: 'border-slate-600 bg-slate-800 text-slate-400'}"
										>
											{friend.enabled ? '已启用' : '已禁用'}
										</span>
										<span
											class="rounded-full border px-2 py-0.5 text-[11px] {friend.has_psk
												? 'border-sky-500/30 bg-sky-500/10 text-sky-300'
												: 'border-amber-500/30 bg-amber-500/10 text-amber-300'}"
										>
											{friend.has_psk ? '已配置 PSK' : '未配置 PSK'}
										</span>
									</div>
									{#if friend.display_name}
										<p class="text-sm text-slate-300">{friend.display_name}</p>
									{/if}
								</div>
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
									<dd class="break-all font-mono text-slate-300">{friend.identity_public}</dd>
								</div>
								<div class="space-y-1">
									<dt class="text-slate-500">Whip URLs</dt>
									<dd class="space-y-1 text-slate-300">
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
