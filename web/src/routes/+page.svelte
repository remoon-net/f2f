<script lang="ts">
	import { onMount } from 'svelte';
	import QRCode from 'qrcode';
	import {
		ApiError,
		createFriend,
		createPairInvite,
		deleteFriend,
		errorMessage,
		getFriendServices,
		joinPairInvite,
		listFriends,
		runFriendAction,
		updateFriend
	} from '#lib/api.js';
	import { notifications } from '#lib/notifications.svelte.js';
	import type { FriendRecord, FriendServicesResponse, PairInviteResponse } from '#lib/types.js';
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

	type FriendServicesView = {
		expanded: boolean;
		loading: boolean;
		error: string | null;
		data: FriendServicesResponse | null;
	};

	let serviceViews = $state<Record<string, FriendServicesView>>({});

	let showPairing = $state(false);
	let pairTab = $state<'invite' | 'join'>('invite');

	let invite = $state<PairInviteResponse | null>(null);
	let inviteQr = $state('');
	let generating = $state(false);
	let inviteError = $state<string | null>(null);
	let copying = $state(false);
	let clock = $state(Date.now());

	let joinForm = $state({ link: '', code: '' });
	let joining = $state(false);
	let joinError = $state<string | null>(null);
	let joinFieldErrors = $state<Record<string, string>>({});

	const pairingAliasPattern = /^pair-[0-9a-f]{16}$/;

	function isPendingPairingFriend(friend: FriendRecord): boolean {
		return !friend.has_psk && pairingAliasPattern.test(friend.alias);
	}

	const visibleFriends = $derived(friends.filter((friend) => !isPendingPairingFriend(friend)));
	const remainingSeconds = $derived(
		invite ? Math.max(0, Math.floor((new Date(invite.expires_at).getTime() - clock) / 1000)) : 0
	);
	const inviteIsExpired = $derived(invite ? remainingSeconds <= 0 : false);
	const remainingLabel = $derived.by(() => {
		const total = remainingSeconds;
		const minutes = Math.floor(total / 60);
		const seconds = total % 60;
		return `${String(minutes).padStart(2, '0')}:${String(seconds).padStart(2, '0')}`;
	});
	const expiresLabel = $derived(
		invite
			? new Date(invite.expires_at).toLocaleTimeString('zh-CN', {
					hour12: false,
					hour: '2-digit',
					minute: '2-digit',
					second: '2-digit'
				})
			: ''
	);

	$effect(() => {
		if (!invite) {
			return;
		}
		clock = Date.now();
		const timer = setInterval(() => {
			clock = Date.now();
		}, 1000);
		return () => clearInterval(timer);
	});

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

	function setServiceView(id: string, patch: Partial<FriendServicesView>) {
		const current = serviceViews[id];
		serviceViews[id] = {
			expanded: current?.expanded ?? false,
			loading: current?.loading ?? false,
			error: current?.error ?? null,
			data: current?.data ?? null,
			...patch
		};
	}

	async function loadFriendServices(id: string) {
		setServiceView(id, { loading: true, error: null, data: serviceViews[id]?.data ?? null });
		try {
			const data = await getFriendServices(id);
			setServiceView(id, { loading: false, error: null, data });
		} catch (error) {
			setServiceView(id, { loading: false, error: errorMessage(error), data: null });
		}
	}

	function toggleFriendServices(friend: FriendRecord) {
		const current = serviceViews[friend.id];
		if (current?.expanded) {
			setServiceView(friend.id, { expanded: false });
			return;
		}
		setServiceView(friend.id, { expanded: true });
		void loadFriendServices(friend.id);
	}

	function friendServiceURL(alias: string, name: string, port: number): string {
		const suffix = port > 0 ? `:${port}` : '';
		return `http://${name}.${alias}.we.localhost${suffix}`;
	}

	function openPairing(tab: 'invite' | 'join') {
		showPairing = true;
		pairTab = tab;
	}

	async function generateInvite() {
		if (generating) {
			return;
		}
		generating = true;
		inviteError = null;
		inviteQr = '';
		try {
			const result = await createPairInvite();
			invite = result;
			clock = Date.now();
			try {
				inviteQr = await QRCode.toDataURL(result.link, {
					width: 240,
					margin: 1,
					color: { dark: '#0f172a', light: '#ffffff' }
				});
			} catch {
				inviteQr = '';
			}
			await load(false);
		} catch (error) {
			inviteError = errorMessage(error);
		} finally {
			generating = false;
		}
	}

	async function copyInviteLink() {
		if (!invite || copying) {
			return;
		}
		copying = true;
		try {
			if (!navigator.clipboard?.writeText) {
				throw new Error('clipboard unavailable');
			}
			await navigator.clipboard.writeText(invite.link);
			notifications.success('邀请链接已复制');
		} catch {
			notifications.error('复制失败，请手动选择链接复制');
		} finally {
			copying = false;
		}
	}

	async function submitJoin(event: SubmitEvent) {
		event.preventDefault();
		if (joining) {
			return;
		}
		joining = true;
		joinError = null;
		joinFieldErrors = {};
		try {
			const result = await joinPairInvite({
				link: joinForm.link.trim(),
				code: joinForm.code.trim()
			});
			notifications.success(`已添加好友 ${result.friend.alias}`);
			joinForm = { link: '', code: '' };
			showPairing = false;
			await load(false);
		} catch (error) {
			if (error instanceof ApiError) {
				joinFieldErrors = error.fieldErrors();
				joinError = error.message;
			} else {
				joinError = errorMessage(error);
			}
		} finally {
			joining = false;
		}
	}

	function resetJoinForm() {
		joinForm = { link: '', code: '' };
		joinError = null;
		joinFieldErrors = {};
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
			<Button onclick={() => openPairing('invite')}>配对好友</Button>
			<Button variant="primary" onclick={openCreateForm}>添加好友</Button>
		</div>
	</header>

	{#if showPairing}
		<Card title="配对好友" description="生成邀请发给好友，或粘贴好友发来的邀请链接完成配对。">
			{#snippet actions()}
				<Button variant="ghost" size="sm" onclick={() => (showPairing = false)}>关闭</Button>
			{/snippet}
			<div class="space-y-5">
				<div class="flex gap-2" role="tablist" aria-label="配对方式">
					<Button
						size="sm"
						variant={pairTab === 'invite' ? 'primary' : 'ghost'}
						onclick={() => (pairTab = 'invite')}
					>
						生成邀请
					</Button>
					<Button
						size="sm"
						variant={pairTab === 'join' ? 'primary' : 'ghost'}
						onclick={() => (pairTab = 'join')}
					>
						加入邀请
					</Button>
				</div>

				{#if pairTab === 'invite'}
					{#if inviteError}
						<p
							class="rounded-lg border border-rose-300 bg-rose-50 px-3 py-2 text-sm text-rose-700 dark:border-rose-500/40 dark:bg-rose-500/10 dark:text-rose-200"
							role="alert"
						>
							{inviteError}
						</p>
					{/if}
					{#if !invite}
						<div class="space-y-3">
							<p class="text-sm text-slate-600 dark:text-slate-400">
								需要至少一个启用且填写了 whip 地址的 linker。生成后好友需在 5 分钟内输入 6 位配对码完成配对。
							</p>
							<Button variant="primary" loading={generating} onclick={() => void generateInvite()}>
								生成邀请
							</Button>
						</div>
					{:else}
						<div class="grid gap-6 md:grid-cols-[auto_minmax(0,1fr)]">
							<div class="flex flex-col items-center gap-3">
								{#if inviteQr}
									<img
										src={inviteQr}
										alt="邀请二维码"
										class="h-48 w-48 rounded-lg border border-slate-300 bg-white p-1 dark:border-slate-700"
									/>
								{:else}
									<div
										class="flex h-48 w-48 items-center justify-center rounded-lg border border-dashed border-slate-300 text-xs text-slate-500 dark:border-slate-700"
									>
										二维码不可用
									</div>
								{/if}
								<span class="text-xs text-slate-500">好友可扫码或粘贴链接</span>
							</div>

							<div class="space-y-4">
								<dl class="grid gap-4 sm:grid-cols-2">
									<div class="space-y-1">
										<dt class="text-xs text-slate-500">6 位配对码</dt>
										<dd
											class="font-mono text-3xl font-semibold tracking-[0.35em] text-brand-700 dark:text-brand-300"
										>
											{invite.code}
										</dd>
									</div>
									<div class="space-y-1">
										<dt class="text-xs text-slate-500">有效期</dt>
										<dd
											class="text-sm {inviteIsExpired
												? 'text-rose-600 dark:text-rose-300'
												: 'text-slate-800 dark:text-slate-200'}"
										>
											{inviteIsExpired ? '邀请已过期' : `剩余 ${remainingLabel}`}
											<span class="mt-0.5 block text-xs text-slate-500">
												到期时间 {expiresLabel}
											</span>
										</dd>
									</div>
								</dl>

								<div class="space-y-1.5">
									<label
										for="pair-invite-link"
										class="block text-sm font-medium text-slate-800 dark:text-slate-200"
									>
										邀请链接
									</label>
									<div class="flex gap-2">
										<Input
											id="pair-invite-link"
											value={invite.link}
											readonly
											class="flex-1 font-mono text-xs"
										/>
										<Button onclick={() => void copyInviteLink()} loading={copying}>复制</Button>
									</div>
								</div>

								<div class="flex flex-wrap items-center gap-3">
									<Button
										variant="secondary"
										loading={generating}
										onclick={() => void generateInvite()}
									>
										重新生成邀请
									</Button>
									<p class="text-xs text-slate-500">
										请把链接与 6 位配对码分别发给好友；配对码不包含在链接中。
									</p>
								</div>
							</div>
						</div>
					{/if}
				{:else}
					<form class="space-y-4" onsubmit={submitJoin}>
						{#if joinError && Object.keys(joinFieldErrors).length === 0}
							<p
								class="rounded-lg border border-rose-300 bg-rose-50 px-3 py-2 text-sm text-rose-700 dark:border-rose-500/40 dark:bg-rose-500/10 dark:text-rose-200"
								role="alert"
							>
								{joinError}
							</p>
						{/if}
						<div class="space-y-1.5">
							<label
								for="pair-join-link"
								class="block text-sm font-medium text-slate-800 dark:text-slate-200"
							>
								邀请链接 <span class="text-rose-600 dark:text-rose-400">*</span>
							</label>
							<Textarea
								id="pair-join-link"
								bind:value={joinForm.link}
								placeholder="we-local://pair?d=..."
								rows={2}
								disabled={joining}
								invalid={Boolean(joinFieldErrors.link)}
								required
								class="font-mono text-xs"
							/>
							<FieldError message={joinFieldErrors.link} />
						</div>
						<div class="max-w-xs space-y-1.5">
							<label
								for="pair-join-code"
								class="block text-sm font-medium text-slate-800 dark:text-slate-200"
							>
								6 位配对码 <span class="text-rose-600 dark:text-rose-400">*</span>
							</label>
							<Input
								id="pair-join-code"
								bind:value={joinForm.code}
								placeholder="000000"
								inputmode="numeric"
								maxlength={6}
								disabled={joining}
								invalid={Boolean(joinFieldErrors.code)}
								required
								class="font-mono tracking-[0.3em]"
							/>
							<FieldError message={joinFieldErrors.code} />
						</div>
						{#if joinError && Object.keys(joinFieldErrors).length > 0}
							<p class="text-sm text-rose-600 dark:text-rose-300" role="alert">{joinError}</p>
						{/if}
						<div class="flex justify-end gap-2">
							<Button variant="ghost" disabled={joining} onclick={resetJoinForm}>清空</Button>
							<Button
								variant="primary"
								type="submit"
								loading={joining}
								disabled={!joinForm.link.trim() || !joinForm.code.trim()}
							>
								加入配对
							</Button>
						</div>
					</form>
				{/if}
			</div>
		</Card>
	{/if}

	{#if showForm}
		<Card title="添加好友" description="填写好友关系的公钥与认证信息，内部密钥由服务端自动生成。">
			<form class="space-y-5" onsubmit={submitCreate}>
				{#if formError && Object.keys(fieldErrors).length === 0}
					<p
						class="rounded-lg border border-rose-300 bg-rose-50 px-3 py-2 text-sm text-rose-700 dark:border-rose-500/40 dark:bg-rose-500/10 dark:text-rose-200"
						role="alert"
					>
						{formError}
					</p>
				{/if}

				<div class="grid gap-5 sm:grid-cols-2">
					<div class="space-y-1.5">
						<label
							for="friend-alias"
							class="block text-sm font-medium text-slate-800 dark:text-slate-200"
						>
							别名 <span class="text-rose-600 dark:text-rose-400">*</span>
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
							小写字母、数字或 -，长度 1-32，对应 &lt;alias&gt;.we.localhost
						</p>
						<FieldError message={fieldErrors.alias} />
					</div>

					<div class="space-y-1.5">
						<label
							for="friend-display-name"
							class="block text-sm font-medium text-slate-800 dark:text-slate-200"
						>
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
					<label
						for="friend-peer-public"
						class="block text-sm font-medium text-slate-800 dark:text-slate-200"
					>
						对方公钥 <span class="text-rose-600 dark:text-rose-400">*</span>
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
						<label
							for="friend-psk"
							class="block text-sm font-medium text-slate-800 dark:text-slate-200">PSK</label
						>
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
						<label
							for="friend-pairing-code"
							class="block text-sm font-medium text-slate-800 dark:text-slate-200"
						>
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
					<label
						for="friend-whip-urls"
						class="block text-sm font-medium text-slate-800 dark:text-slate-200"
					>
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
							<Button variant="primary" onclick={openCreateForm}>添加第一个好友</Button>
							<Button onclick={() => openPairing('join')}>配对添加好友</Button>
						</div>
					{/snippet}
				</EmptyState>
			{:else}
				<ul class="space-y-3">
					{#each visibleFriends as friend (friend.id)}
						{@const view = serviceViews[friend.id]}
						{@const expanded = view?.expanded ?? false}
						<li
							class="rounded-lg border border-slate-200 bg-slate-50 p-4 dark:border-slate-800 dark:bg-slate-950/40"
						>
							<div class="flex flex-wrap items-start justify-between gap-4">
								<button
									type="button"
									class="-m-1 flex min-w-0 flex-1 items-start gap-2 rounded-lg p-1 text-left transition hover:bg-slate-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 dark:hover:bg-slate-800/50"
									aria-expanded={expanded}
									aria-controls={`friend-services-${friend.id}`}
									onclick={() => toggleFriendServices(friend)}
								>
									<span
										class="mt-0.5 inline-flex h-4 w-4 shrink-0 items-center justify-center text-[10px] text-slate-500 transition-transform {expanded
											? 'rotate-90'
											: ''}"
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
										<span class="block text-xs text-slate-500">
											{expanded ? '收起好友提供的服务' : '查看好友提供的服务'}
										</span>
									</span>
								</button>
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

							{#if expanded}
								<div
									id={`friend-services-${friend.id}`}
									class="mt-4 rounded-lg border border-slate-200 bg-white p-3 dark:border-slate-800 dark:bg-slate-900/50"
								>
									<div class="mb-2 flex items-center justify-between gap-2">
										<h4 class="text-xs font-semibold uppercase tracking-wide text-slate-500">
											好友提供的服务
										</h4>
										<Button
											size="sm"
											variant="ghost"
											loading={view?.loading ?? false}
											onclick={() => void loadFriendServices(friend.id)}
										>
											刷新
										</Button>
									</div>
									{#if view?.loading && !view.data}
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
									{:else if view?.error}
										<div class="flex flex-wrap items-center justify-between gap-2">
											<p class="text-sm text-rose-600 dark:text-rose-300" role="alert">
												{view.error}
											</p>
											<Button size="sm" onclick={() => void loadFriendServices(friend.id)}>
												重试
											</Button>
										</div>
									{:else if !view?.data || view.data.services.length === 0}
										<p class="text-sm text-slate-500">该好友暂未提供任何服务</p>
									{:else}
										<ul class="space-y-2">
											{#each view.data.services as service (service.name)}
												<li>
													<a
														href={friendServiceURL(friend.alias, service.name, view.data.port)}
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
								</div>
							{/if}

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
