<script lang="ts">
	import QRCode from 'qrcode';
	import { createPairInvite, errorMessage } from '#lib/api.js';
	import { notifications } from '#lib/notifications.svelte.js';
	import type { PairInviteResponse } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import Input from '#lib/components/Input.svelte';

	let invite = $state<PairInviteResponse | null>(null);
	let inviteQr = $state('');
	let generating = $state(false);
	let inviteError = $state<string | null>(null);
	let copying = $state(false);
	let clock = $state(Date.now());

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
</script>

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
			生成邀请链接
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
					<dd class="font-mono text-3xl font-semibold tracking-[0.35em] text-brand-700 dark:text-brand-300">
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
						<span class="mt-0.5 block text-xs text-slate-500">到期时间 {expiresLabel}</span>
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
					<Input id="pair-invite-link" value={invite.link} readonly class="flex-1 font-mono text-xs" />
					<Button onclick={() => void copyInviteLink()} loading={copying}>复制</Button>
				</div>
			</div>

			<div class="flex flex-wrap items-center gap-3">
				<Button variant="secondary" loading={generating} onclick={() => void generateInvite()}>
					重新生成邀请链接
				</Button>
				<p class="text-xs text-slate-500">
					请把链接与 6 位配对码分别发给好友；配对码不包含在链接中。
				</p>
			</div>
		</div>
	</div>
{/if}
