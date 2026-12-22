<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import QRCode from 'qrcode';
	import { errorMessage, listPairInvites, regeneratePairInviteCode } from '#lib/api.js';
	import { directPolicyLabel } from '#lib/directPolicy.js';
	import { notifications } from '#lib/notifications.svelte.js';
	import type { PairInviteResponse } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import Input from '#lib/components/Input.svelte';
	import PairCreateDialog from '#lib/components/PairCreateDialog.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let invites = $state<PairInviteResponse[]>([]);
	let invitesError = $state<string | null>(null);
	let createOpen = $state(false);
	let clock = $state(Date.now());
	let qrImages = $state<Record<string, string>>({});
	const qrPending = new Set<string>();
	let copyingID = $state<string | null>(null);
	let regeneratingID = $state<string | null>(null);

	const visibleInvites = $derived(
		invites.slice().sort((a, b) => new Date(b.expires_at).getTime() - new Date(a.expires_at).getTime())
	);

	$effect(() => {
		if (invites.length === 0) {
			return;
		}
		clock = Date.now();
		const timer = setInterval(() => {
			clock = Date.now();
		}, 1000);
		return () => clearInterval(timer);
	});

	$effect(() => {
		const items = invites;
		untrack(() => {
			for (const item of items) {
				void ensureQr(item);
			}
		});
	});

	onMount(() => {
		let active = true;
		invites = data.invites;
		invitesError = data.invitesError;
		async function refreshInvites() {
			try {
				const items = await listPairInvites();
				if (!active) {
					return;
				}
				invites = items;
				invitesError = null;
			} catch (error) {
				if (active) {
					invitesError = errorMessage(error);
				}
			}
		}
		const timer = setInterval(() => void refreshInvites(), 3000);
		return () => {
			active = false;
			clearInterval(timer);
		};
	});

	async function ensureQr(item: PairInviteResponse) {
		if (qrImages[item.invite_id] !== undefined || qrPending.has(item.invite_id)) {
			return;
		}
		qrPending.add(item.invite_id);
		try {
			const url = await QRCode.toDataURL(item.link, {
				width: 200,
				margin: 1,
				color: { dark: '#0f172a', light: '#ffffff' }
			});
			qrImages = { ...qrImages, [item.invite_id]: url };
		} catch {
			qrImages = { ...qrImages, [item.invite_id]: '' };
		} finally {
			qrPending.delete(item.invite_id);
		}
	}

	function handleCreated(result: PairInviteResponse) {
		invites = [...invites.filter((item) => item.invite_id !== result.invite_id), result];
		clock = Date.now();
		notifications.success('已生成配对邀请');
	}

	async function copyInviteLink(item: PairInviteResponse) {
		if (copyingID) {
			return;
		}
		copyingID = item.invite_id;
		try {
			if (!navigator.clipboard?.writeText) {
				throw new Error('clipboard unavailable');
			}
			await navigator.clipboard.writeText(item.link);
			notifications.success('邀请链接已复制');
		} catch {
			notifications.error('复制失败，请手动选择链接复制');
		} finally {
			copyingID = null;
		}
	}

	async function regenerateCode(item: PairInviteResponse) {
		if (regeneratingID) {
			return;
		}
		regeneratingID = item.invite_id;
		try {
			const updated = await regeneratePairInviteCode(item.invite_id);
			invites = invites.map((current) =>
				current.invite_id === updated.invite_id ? updated : current
			);
			clock = Date.now();
			notifications.success('已重新生成配对码');
		} catch (error) {
			notifications.error(errorMessage(error));
		} finally {
			regeneratingID = null;
		}
	}

	function isExpired(item: PairInviteResponse): boolean {
		return new Date(item.expires_at).getTime() <= clock;
	}

	function profileLabel(profileID: string): string {
		const profile =
			data.profiles.find((item) => item.id === profileID) ??
			data.profiles.find((item) => item.is_default) ??
			null;
		if (!profile) {
			return '默认';
		}
		return `${profile.name}（${directPolicyLabel(profile.direct_policy)}）`;
	}

	function remainingSeconds(item: PairInviteResponse): number {
		return Math.max(0, Math.floor((new Date(item.expires_at).getTime() - clock) / 1000));
	}

	function remainingLabel(item: PairInviteResponse): string {
		const total = remainingSeconds(item);
		const minutes = Math.floor(total / 60);
		const seconds = total % 60;
		return `${String(minutes).padStart(2, '0')}:${String(seconds).padStart(2, '0')}`;
	}

	function expiresLabel(item: PairInviteResponse): string {
		return new Date(item.expires_at).toLocaleTimeString('zh-CN', {
			hour12: false,
			hour: '2-digit',
			minute: '2-digit',
			second: '2-digit'
		});
	}
</script>

<div class="flex flex-wrap items-start justify-between gap-3">
	<div class="space-y-1">
		<h2 class="text-base font-semibold text-slate-900 dark:text-slate-100">配对邀请</h2>
		<p class="text-sm text-slate-600 dark:text-slate-400">
			新建配对时选择策略方案并设置好友别名；生成后好友需在 5 分钟内输入 6 位配对码完成配对。
		</p>
	</div>
	<Button variant="primary" onclick={() => (createOpen = true)}>新建配对</Button>
</div>

<section class="space-y-3">
	<header class="flex flex-wrap items-center justify-between gap-2">
		<h2 class="text-base font-semibold text-slate-900 dark:text-slate-100">未完成的配对</h2>
		<span class="text-xs text-slate-500">共 {visibleInvites.length} 个</span>
	</header>

	{#if invitesError}
		<p
			class="rounded-lg border border-rose-300 bg-rose-50 px-3 py-2 text-sm text-rose-700 dark:border-rose-500/40 dark:bg-rose-500/10 dark:text-rose-200"
			role="alert"
		>
			{invitesError}
		</p>
	{/if}

	{#if visibleInvites.length > 0}
		<ul class="space-y-3">
			{#each visibleInvites as item (item.invite_id)}
				{@const qr = qrImages[item.invite_id]}
				<li
					class="rounded-xl border border-slate-200 bg-white p-4 shadow-sm shadow-slate-900/5 dark:border-slate-800/80 dark:bg-slate-900/50 sm:p-5"
				>
					<div class="grid gap-4 md:grid-cols-[auto_minmax(0,1fr)] md:gap-6">
						<div class="flex flex-col items-center gap-2">
							{#if qr}
								<img
									src={qr}
									alt="邀请二维码"
									class="h-32 w-32 rounded-lg border border-slate-300 bg-white p-1 dark:border-slate-700"
								/>
							{:else if qr === ''}
								<div
									class="flex h-32 w-32 items-center justify-center rounded-lg border border-dashed border-slate-300 text-xs text-slate-500 dark:border-slate-700"
								>
									二维码不可用
								</div>
							{:else}
								<div
									class="flex h-32 w-32 items-center justify-center rounded-lg border border-dashed border-slate-300 text-xs text-slate-500 dark:border-slate-700"
								>
									生成二维码…
								</div>
							{/if}
							<span class="text-xs text-slate-500">好友可扫码或粘贴链接</span>
						</div>

						<div class="min-w-0 space-y-4">
							<div class="flex flex-wrap items-start justify-between gap-2">
								<div class="min-w-0 space-y-0.5">
									<h3 class="truncate font-mono text-base font-semibold text-slate-900 dark:text-slate-100">
										{item.alias}
									</h3>
									{#if item.display_name}
										<p class="truncate text-sm text-slate-600 dark:text-slate-400">
											{item.display_name}
										</p>
									{/if}
								</div>
								<span
									class="rounded-full bg-slate-100 px-2.5 py-1 text-xs text-slate-600 dark:bg-slate-800 dark:text-slate-300"
								>
									策略方案：{profileLabel(item.profile)}
								</span>
							</div>

							<dl class="grid gap-4 sm:grid-cols-2">
								<div class="space-y-1">
									<dt class="text-xs text-slate-500">6 位配对码</dt>
									<dd class="flex flex-wrap items-center gap-2">
										<span
											class="font-mono text-2xl font-semibold tracking-[0.3em] text-brand-700 dark:text-brand-300"
										>
											{item.code}
										</span>
										<Button
											size="sm"
											onclick={() => void regenerateCode(item)}
											loading={regeneratingID === item.invite_id}
											disabled={regeneratingID !== null && regeneratingID !== item.invite_id}
										>
											重新生成配对码
										</Button>
									</dd>
								</div>
								<div class="space-y-1">
									<dt class="text-xs text-slate-500">有效期</dt>
									<dd
										class="text-sm {isExpired(item)
											? 'text-rose-600 dark:text-rose-300'
											: 'text-slate-800 dark:text-slate-200'}"
									>
										{isExpired(item) ? '已过期' : `剩余 ${remainingLabel(item)}`}
										<span class="mt-0.5 block text-xs text-slate-500">
											到期时间 {expiresLabel(item)}
										</span>
									</dd>
								</div>
							</dl>

							<div class="space-y-1.5">
								<label
									for={`pair-invite-link-${item.invite_id}`}
									class="block text-sm font-medium text-slate-800 dark:text-slate-200"
								>
									邀请链接
								</label>
								<div class="flex gap-2">
									<Input
										id={`pair-invite-link-${item.invite_id}`}
										value={item.link}
										readonly
										class="flex-1 font-mono text-xs"
									/>
									<Button
										onclick={() => void copyInviteLink(item)}
										loading={copyingID === item.invite_id}
										disabled={copyingID !== null && copyingID !== item.invite_id}
									>
										复制
									</Button>
								</div>
								<p class="text-xs text-slate-500">
									请把链接与 6 位配对码分别发给好友；配对码不包含在链接中。
								</p>
							</div>
						</div>
					</div>
				</li>
			{/each}
		</ul>
	{:else if !invitesError}
		<p
			class="rounded-xl border border-dashed border-slate-300 px-4 py-6 text-center text-sm text-slate-500 dark:border-slate-700"
		>
			暂无未完成的配对
		</p>
	{/if}
</section>

<PairCreateDialog
	bind:open={createOpen}
	profiles={data.profiles}
	profilesError={data.profilesError}
	oncreated={handleCreated}
/>
