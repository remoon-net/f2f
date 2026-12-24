<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { invalidate } from '$app/navigation';
	import { deleteFriend, errorMessage, updateFriend } from '#lib/api.js';
	import { t } from '#lib/i18n.svelte.js';
	import { directPolicyLabel } from '#lib/directPolicy.js';
	import { notifications } from '#lib/notifications.svelte.js';
	import type { FriendRecord, PolicyProfileRecord } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import ConfirmDialog from '#lib/components/ConfirmDialog.svelte';
	import Input from '#lib/components/Input.svelte';
	import Select from '#lib/components/Select.svelte';
	import Switch from '#lib/components/Switch.svelte';

	let {
		friend,
		profiles = [],
		onclose
	}: {
		friend: FriendRecord;
		profiles?: PolicyProfileRecord[];
		onclose?: () => void;
	} = $props();

	let dialog = $state<HTMLDialogElement | null>(null);
	let pending = $state(false);
	let deleteDialogOpen = $state(false);

	const defaultProfile = $derived(profiles.find((profile) => profile.is_default) ?? null);

	const profileOptions = $derived([
		{
			value: '',
			label: defaultProfile
				? t('friendManage.defaultProfile', {
						name: defaultProfile.name,
						policy: directPolicyLabel(defaultProfile.direct_policy)
					})
				: t('friendManage.default')
		},
		...profiles
			.filter((profile) => !profile.is_default)
			.map((profile) => ({
				value: profile.id,
				label: t('friendManage.profileOption', {
					name: profile.name,
					policy: directPolicyLabel(profile.direct_policy)
				})
			}))
	]);

	let alias = $state(untrack(() => friend.alias));
	const aliasChanged = $derived(alias.trim() !== friend.alias);

	let displayName = $state(untrack(() => friend.display_name ?? ''));
	const displayNameChanged = $derived(displayName.trim() !== (friend.display_name ?? '').trim());

	let selectedProfile = $state(untrack(() => profileValue(friend)));
	const profileChanged = $derived(selectedProfile !== profileValue(friend));

	let onDemand = $state(untrack(() => friend.on_demand));
	const onDemandChanged = $derived(onDemand !== friend.on_demand);

	let nextWhipRowID = 0;
	let whipRows = $state(
		untrack(() => {
			const urls = (friend.whip_urls ?? []).map((url) => url.trim()).filter(Boolean);
			return (urls.length > 0 ? urls : ['']).map((value) => ({ id: nextWhipRowID++, value }));
		})
	);
	let dragIndex = $state<number | null>(null);
	let dragOverIndex = $state<number | null>(null);
	const currentWhipURLs = $derived(
		whipRows
			.map((row) => row.value.trim())
			.filter(Boolean)
	);
	const savedWhipURLs = $derived(
		(friend.whip_urls ?? []).map((url) => url.trim()).filter(Boolean)
	);
	const whipUrlsChanged = $derived(
		currentWhipURLs.length !== savedWhipURLs.length ||
			currentWhipURLs.some((url, index) => url !== savedWhipURLs[index])
	);

	const hasChanges = $derived(
		aliasChanged || displayNameChanged || profileChanged || whipUrlsChanged || onDemandChanged
	);

	onMount(() => {
		dialog?.showModal();
	});

	function profileValue(target: FriendRecord): string {
		if (!target.profile || target.profile === defaultProfile?.id) {
			return '';
		}
		return target.profile;
	}

	function addWhipRow() {
		whipRows.push({ id: nextWhipRowID++, value: '' });
	}

	function removeWhipRow(index: number) {
		whipRows.splice(index, 1);
	}

	function startWhipDrag(event: DragEvent, index: number) {
		dragIndex = index;
		dragOverIndex = index;
		if (event.dataTransfer) {
			event.dataTransfer.effectAllowed = 'move';
			event.dataTransfer.setData('text/plain', String(index));
		}
	}

	function dragOverWhipRow(event: DragEvent, index: number) {
		if (dragIndex === null) {
			return;
		}
		event.preventDefault();
		dragOverIndex = index;
	}

	function dropWhipRow(event: DragEvent, index: number) {
		event.preventDefault();
		if (dragIndex !== null && dragIndex !== index) {
			const [row] = whipRows.splice(dragIndex, 1);
			whipRows.splice(index, 0, row);
		}
		resetWhipDrag();
	}

	function resetWhipDrag() {
		dragIndex = null;
		dragOverIndex = null;
	}

	async function runPending(task: () => Promise<void>) {
		if (pending) {
			return;
		}
		pending = true;
		try {
			await task();
		} finally {
			pending = false;
		}
	}

	async function saveFriend() {
		if (!hasChanges) {
			return;
		}
		await runPending(async () => {
			try {
				await updateFriend(friend.id, {
					alias: alias.trim(),
					display_name: displayName.trim(),
					profile: selectedProfile,
					whip_urls: currentWhipURLs,
					on_demand: onDemand
				});
				notifications.success(t('friendManage.saved', { alias: friend.alias }));
			} catch (error) {
				notifications.error(errorMessage(error));
			} finally {
				await invalidate('app:friends');
			}
		});
	}

	async function confirmDelete() {
		await runPending(async () => {
			try {
				await deleteFriend(friend.id);
				notifications.success(t('friendManage.deleted', { alias: friend.alias }));
				deleteDialogOpen = false;
				await invalidate('app:friends');
				close();
			} catch (error) {
				notifications.error(errorMessage(error));
			}
		});
	}

	function close() {
		if (pending) {
			return;
		}
		onclose?.();
	}

	function handleDialogClick(event: MouseEvent) {
		if (event.target === dialog) {
			close();
		}
	}
</script>

<dialog
	bind:this={dialog}
	onclick={handleDialogClick}
	onclose={() => {
		close();
	}}
	oncancel={(event) => {
		event.preventDefault();
		close();
	}}
	class="m-auto max-h-[calc(100dvh-2rem)] w-[min(32rem,calc(100vw-2rem))] overflow-y-auto overscroll-contain rounded-xl border border-slate-200 bg-white p-0 text-slate-900 shadow-2xl backdrop:bg-slate-900/40 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100 dark:backdrop:bg-slate-950/70"
>
	<div class="space-y-5 p-5">
		<header class="flex items-start justify-between gap-3">
			<div class="min-w-0 space-y-1">
				<h2 class="truncate text-base font-semibold text-slate-900 dark:text-slate-100">
					{friend.display_name || friend.alias}
				</h2>
				<p class="text-xs text-slate-500">
					{t('friendManage.subtitle')}
				</p>
			</div>
			<button
				type="button"
				aria-label={t('common.close')}
				disabled={pending}
				onclick={close}
				class="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-md text-slate-500 transition hover:bg-slate-100 hover:text-slate-900 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 disabled:cursor-not-allowed disabled:opacity-50 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-100"
			>
				✕
			</button>
		</header>

		<div class="grid gap-4 sm:grid-cols-2">
			<div class="space-y-1.5">
				<label
					for={`friend-manage-alias-${friend.id}`}
					class="block text-sm font-medium text-slate-800 dark:text-slate-200"
				>
					{t('friendManage.alias')}
				</label>
				<Input
					id={`friend-manage-alias-${friend.id}`}
					bind:value={alias}
					disabled={pending}
					maxlength={32}
					class="font-mono"
				/>
			</div>

			<div class="space-y-1.5">
				<label
					for={`friend-manage-display-name-${friend.id}`}
					class="block text-sm font-medium text-slate-800 dark:text-slate-200"
				>
					{t('friendManage.displayName')}
				</label>
				<Input
					id={`friend-manage-display-name-${friend.id}`}
					bind:value={displayName}
					disabled={pending}
					maxlength={100}
				/>
			</div>
		</div>

		<div class="space-y-1.5">
			<label
				for={`friend-manage-profile-${friend.id}`}
				class="block text-sm font-medium text-slate-800 dark:text-slate-200"
			>
				{t('friendManage.profile')}
			</label>
			<Select
				id={`friend-manage-profile-${friend.id}`}
				bind:value={selectedProfile}
				options={profileOptions}
				disabled={pending}
			/>
		</div>

		<div class="flex items-start justify-between gap-3 rounded-lg border border-slate-200 p-3 dark:border-slate-800">
			<div class="space-y-0.5">
				<p class="text-sm font-medium text-slate-800 dark:text-slate-200">{t('friendManage.onDemand')}</p>
				<p class="text-xs text-slate-500">{t('friendManage.onDemandHint')}</p>
			</div>
			<Switch
				checked={onDemand}
				ariaLabel={t('friendManage.onDemandAria', { alias: friend.alias })}
				disabled={pending}
				onchange={(next) => (onDemand = next)}
			/>
		</div>

		<div class="space-y-1.5">
			<label
				for={`friend-manage-identity-public-${friend.id}`}
				class="block text-sm font-medium text-slate-800 dark:text-slate-200"
			>
				{t('friendManage.identityPublic')}
			</label>
			<Input
				id={`friend-manage-identity-public-${friend.id}`}
				value={friend.identity_public}
				readonly
				class="font-mono text-xs"
			/>
			<p class="text-xs text-slate-500">{t('friendManage.identityPublicHint')}</p>
		</div>

		<div class="space-y-1.5">
			<label
				for={`friend-manage-peer-public-${friend.id}`}
				class="block text-sm font-medium text-slate-800 dark:text-slate-200"
			>
				{t('friendManage.peerPublic')}
			</label>
			<Input
				id={`friend-manage-peer-public-${friend.id}`}
				value={friend.peer_public}
				placeholder={t('friendManage.peerPublicPlaceholder')}
				readonly
				class="font-mono text-xs"
			/>
			<p class="text-xs text-slate-500">{t('friendManage.peerPublicHint')}</p>
		</div>

		<div class="space-y-1.5">
			<label
				for={`friend-manage-whip-urls-${friend.id}`}
				class="block text-sm font-medium text-slate-800 dark:text-slate-200"
			>
				{t('friendManage.whipUrls')}
			</label>
			<ul class="space-y-2">
				{#each whipRows as row, index (row.id)}
					<li
						ondragover={(event) => dragOverWhipRow(event, index)}
						ondrop={(event) => dropWhipRow(event, index)}
						class="flex items-center gap-2 rounded-lg border border-slate-200 bg-slate-50 p-1.5 transition {dragOverIndex ===
						index && dragIndex !== index
							? 'border-brand-400 ring-2 ring-brand-400/30'
							: 'dark:border-slate-800'} dark:bg-slate-950/40"
					>
						<span
							role="button"
							tabindex="-1"
							draggable={!pending}
							ondragstart={(event) => startWhipDrag(event, index)}
							ondragend={resetWhipDrag}
							aria-label={t('friendManage.dragWhip', { index: index + 1 })}
							title={t('friendManage.dragSort')}
							class="inline-flex h-8 w-6 shrink-0 cursor-grab items-center justify-center text-slate-400 active:cursor-grabbing"
						>
							⋮⋮
						</span>
						<Input
							id={`friend-manage-whip-url-${friend.id}-${row.id}`}
							bind:value={row.value}
							placeholder="wss://linker.example.com/api/salt/whip/ep"
							disabled={pending}
							class="flex-1 font-mono text-xs"
						/>
						{#if index === 0}
							<button
								type="button"
								aria-label={t('friendManage.addWhip')}
								title={t('friendManage.addWhip')}
								disabled={pending}
								onclick={addWhipRow}
								class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-md border border-slate-300 text-base font-medium text-slate-600 transition hover:border-brand-400 hover:text-brand-600 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 disabled:cursor-not-allowed disabled:opacity-50 dark:border-slate-700 dark:text-slate-300"
							>
								+
							</button>
						{:else}
							<button
								type="button"
								aria-label={t('friendManage.deleteWhip', { index: index + 1 })}
								title={t('common.delete')}
								disabled={pending}
								onclick={() => removeWhipRow(index)}
								class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-md border border-slate-300 text-rose-600 transition hover:border-rose-400 hover:bg-rose-500/10 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-rose-400 disabled:cursor-not-allowed disabled:opacity-50 dark:border-slate-700 dark:text-rose-400"
							>
								<svg
									viewBox="0 0 24 24"
									fill="none"
									stroke="currentColor"
									stroke-width="1.8"
									stroke-linecap="round"
									stroke-linejoin="round"
									class="h-4 w-4"
									aria-hidden="true"
								>
									<path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v6M14 11v6" />
								</svg>
							</button>
						{/if}
					</li>
				{/each}
			</ul>
			<p class="text-xs text-slate-500">{t('friendManage.whipUrlsHint')}</p>
		</div>

		<div class="flex flex-wrap items-center justify-between gap-2 border-t border-slate-200 pt-4 dark:border-slate-800">
			<Button
				size="sm"
				variant="danger"
				disabled={pending}
				onclick={() => (deleteDialogOpen = true)}
			>
				{t('common.delete')}
			</Button>
			<div class="flex items-center gap-2">
				<Button variant="ghost" disabled={pending} onclick={close}>{t('common.close')}</Button>
				<Button
					variant="primary"
					disabled={!hasChanges || alias.trim() === ''}
					loading={pending}
					onclick={() => void saveFriend()}
				>
					{t('common.save')}
				</Button>
			</div>
		</div>
	</div>
</dialog>

<ConfirmDialog
	bind:open={deleteDialogOpen}
	title={t('friendManage.deleteTitle')}
	description={t('friendManage.deleteDescription', { alias: friend.alias })}
	confirmLabel={t('common.delete')}
	loading={pending}
	onconfirm={() => void confirmDelete()}
	onclose={() => {
		if (!pending) {
			deleteDialogOpen = false;
		}
	}}
/>
