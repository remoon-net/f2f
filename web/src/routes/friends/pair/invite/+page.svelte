<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import QRCode from 'qrcode';
	import { deletePairInvite, errorMessage, listPairInvites, regeneratePairInviteCode } from '#lib/api.js';
	import { directPolicyLabel } from '#lib/directPolicy.js';
	import { t } from '#lib/i18n.svelte.js';
	import { notifications } from '#lib/notifications.svelte.js';
	import type { PairInviteResponse } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import ConfirmDialog from '#lib/components/ConfirmDialog.svelte';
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
	let deleteTarget = $state<PairInviteResponse | null>(null);
	let deleteDialogOpen = $state(false);
	let deleting = $state(false);

	const visibleInvites = $derived(invites);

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
				errorCorrectionLevel: 'L',
				width: 512,
				margin: 4,
				color: { dark: '#000000', light: '#ffffff' }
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
		notifications.success(t('pairInvite.createdToast'));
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
			notifications.success(t('pairInvite.linkCopied'));
		} catch {
			notifications.error(t('pairInvite.copyFailed'));
		} finally {
			copyingID = null;
		}
	}

	function requestDelete(item: PairInviteResponse) {
		deleteTarget = item;
		deleteDialogOpen = true;
	}

	async function confirmDelete() {
		if (!deleteTarget || deleting) {
			return;
		}
		deleting = true;
		try {
			await deletePairInvite(deleteTarget.invite_id);
			invites = invites.filter((item) => item.invite_id !== deleteTarget?.invite_id);
			deleteDialogOpen = false;
			deleteTarget = null;
			notifications.success(t('pairInvite.deletedToast'));
		} catch (error) {
			notifications.error(errorMessage(error));
		} finally {
			deleting = false;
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
			notifications.success(t('pairInvite.regeneratedToast'));
		} catch (error) {
			notifications.error(errorMessage(error));
		} finally {
			regeneratingID = null;
		}
	}

	function isExpired(item: PairInviteResponse): boolean {
		return new Date(item.expires_at).getTime() <= clock;
	}

	function displayCode(item: PairInviteResponse): string {
		return item.code && !isExpired(item) ? item.code : '------';
	}

	function profileLabel(profileID: string): string {
		const profile =
			data.profiles.find((item) => item.id === profileID) ??
			data.profiles.find((item) => item.is_default) ??
			null;
		if (!profile) {
			return t('pairInvite.defaultProfile');
		}
		return t('pairInvite.profileOption', {
			name: profile.name,
			policy: directPolicyLabel(profile.direct_policy)
		});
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

</script>

<div class="flex flex-wrap items-start justify-between gap-3">
	<div class="space-y-1">
		<h2 class="text-base font-semibold text-slate-900 dark:text-slate-100">{t('pairInvite.title')}</h2>
		<p class="text-sm text-slate-600 dark:text-slate-400">
			{t('pairInvite.description')}
		</p>
	</div>
	<Button variant="primary" onclick={() => (createOpen = true)}>{t('pairInvite.create')}</Button>
</div>

<section class="space-y-3">
	<header class="flex flex-wrap items-center justify-between gap-2">
		<h2 class="text-base font-semibold text-slate-900 dark:text-slate-100">{t('pairInvite.pendingTitle')}</h2>
		<span class="text-xs text-slate-500">{t('pairInvite.pendingCount', { count: visibleInvites.length })}</span>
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
		<ul class="grid gap-4 lg:grid-cols-2">
			{#each visibleInvites as item (item.invite_id)}
				{@const qr = qrImages[item.invite_id]}
				<li
					class="flex flex-col overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm shadow-slate-900/5 dark:border-slate-800/80 dark:bg-slate-900/50"
				>
					<div class="min-w-0 flex-1 space-y-3 p-4">
						<div class="flex items-start justify-between gap-2">
							<div class="min-w-0">
								<h3 class="truncate font-mono text-base font-semibold text-slate-900 dark:text-slate-100">
									{item.alias}
								</h3>
								{#if item.display_name}
									<p class="truncate text-xs text-slate-500">{item.display_name}</p>
								{/if}
								<span
									class="mt-1.5 inline-flex max-w-full truncate rounded-full bg-slate-100 px-2 py-0.5 text-[11px] text-slate-600 dark:bg-slate-800 dark:text-slate-300"
								>
									{t('pairInvite.profileLabel', { profile: profileLabel(item.profile) })}
								</span>
							</div>
							<button
								type="button"
								aria-label={t('pairInvite.deleteAria')}
								title={t('pairInvite.deleteAria')}
								disabled={deleting}
								onclick={() => requestDelete(item)}
								class="-mt-1.5 -mr-1.5 inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-slate-400 transition hover:bg-rose-50 hover:text-rose-600 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-rose-400 disabled:cursor-not-allowed disabled:opacity-50 dark:text-slate-500 dark:hover:bg-rose-500/10 dark:hover:text-rose-300"
							>
								<svg
									class="h-4 w-4"
									viewBox="0 0 24 24"
									fill="none"
									stroke="currentColor"
									stroke-width="1.8"
									stroke-linecap="round"
									stroke-linejoin="round"
									aria-hidden="true"
								>
									<path d="M3 6h18" />
									<path d="M8 6V4h8v2" />
									<path d="M19 6l-1 14H6L5 6" />
									<path d="M10 11v6M14 11v6" />
								</svg>
							</button>
						</div>

						<div class="rounded-lg bg-brand-50/70 px-3 py-2.5 dark:bg-brand-950/40">
							<div class="flex items-center justify-between gap-2">
								<span class="text-[11px] font-medium text-brand-700/70 dark:text-brand-300/70">
									{t('pairInvite.codeLabel')}
								</span>
								<span
									class="inline-flex items-center gap-1 text-[11px] font-medium tabular-nums {isExpired(
										item
									)
										? 'text-rose-600 dark:text-rose-300'
										: 'text-brand-700/70 dark:text-brand-300/70'}"
								>
									<span
										class="h-1.5 w-1.5 rounded-full {isExpired(item)
											? 'bg-rose-500'
											: 'bg-emerald-500'}"
										aria-hidden="true"
									></span>
									{isExpired(item) ? t('pairInvite.expired') : remainingLabel(item)}
								</span>
							</div>
							<div class="mt-1 flex items-center gap-2">
								<span
									class="font-mono text-2xl font-bold tracking-[0.25em] text-brand-700 dark:text-brand-200 sm:text-3xl"
								>
									{displayCode(item)}
								</span>
								<button
									type="button"
									aria-label={t('pairInvite.regenerateAria')}
									title={t('pairInvite.regenerateAria')}
									disabled={regeneratingID !== null}
									onclick={() => void regenerateCode(item)}
									class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-brand-700/60 transition hover:bg-brand-500/10 hover:text-brand-700 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 disabled:cursor-not-allowed disabled:opacity-50 dark:text-brand-300/70 dark:hover:bg-brand-500/15 dark:hover:text-brand-200"
								>
									{#if regeneratingID === item.invite_id}
										<span
											class="h-3.5 w-3.5 animate-spin rounded-full border-2 border-current border-t-transparent"
											aria-hidden="true"
										></span>
									{:else}
										<svg
											class="h-4 w-4"
											viewBox="0 0 24 24"
											fill="none"
											stroke="currentColor"
											stroke-width="1.8"
											stroke-linecap="round"
											stroke-linejoin="round"
											aria-hidden="true"
										>
											<path d="M21 12a9 9 0 0 0-9-9 9.75 9.75 0 0 0-6.74 2.74L3 8" />
											<path d="M3 3v5h5" />
											<path d="M3 12a9 9 0 0 0 9 9 9.75 9.75 0 0 0 6.74-2.74L21 16" />
											<path d="M16 16h5v5" />
										</svg>
									{/if}
								</button>
							</div>
						</div>

						<div class="space-y-1">
							<label
								for={`pair-invite-link-${item.invite_id}`}
								class="block text-xs font-medium text-slate-600 dark:text-slate-400"
							>
								{t('pairInvite.inviteLink')}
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
									{t('common.copy')}
								</Button>
							</div>
						</div>

						<p class="text-[11px] leading-tight text-slate-500">
							{t('pairInvite.copyHint')}
						</p>
					</div>

					<div
						class="flex shrink-0 flex-col items-center justify-center gap-2 border-t border-dashed border-slate-200 bg-slate-50/70 p-4 dark:border-slate-800 dark:bg-slate-950/30"
					>
						{#if qr}
							<img src={qr} alt={t('pairInvite.qrAlt')} class="h-52 w-52 rounded-lg bg-white" />
						{:else if qr === ''}
							<div
								class="flex h-52 w-52 items-center justify-center rounded-lg border border-dashed border-slate-300 text-center text-xs text-slate-500 dark:border-slate-700"
							>
								{t('pairInvite.qrUnavailable')}
							</div>
						{:else}
							<div
								class="flex h-52 w-52 items-center justify-center rounded-lg border border-dashed border-slate-300 text-center text-xs text-slate-500 dark:border-slate-700"
							>
								{t('pairInvite.qrGenerating')}
							</div>
						{/if}
						<span class="text-center text-xs text-slate-500">{t('pairInvite.qrHint')}</span>
					</div>
				</li>
			{/each}
		</ul>
	{:else if !invitesError}
		<p
			class="rounded-xl border border-dashed border-slate-300 px-4 py-6 text-center text-sm text-slate-500 dark:border-slate-700"
		>
			{t('pairInvite.empty')}
		</p>
	{/if}
</section>

<ConfirmDialog
	bind:open={deleteDialogOpen}
	title={t('pairInvite.deleteTitle')}
	description={deleteTarget
		? t('pairInvite.deleteDescription', { alias: deleteTarget.alias })
		: ''}
	confirmLabel={t('common.delete')}
	loading={deleting}
	onconfirm={() => void confirmDelete()}
	onclose={() => {
		if (!deleting) {
			deleteTarget = null;
		}
	}}
/>

<PairCreateDialog
	bind:open={createOpen}
	profiles={data.profiles}
	profilesError={data.profilesError}
	oncreated={handleCreated}
/>
