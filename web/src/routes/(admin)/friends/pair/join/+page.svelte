<script lang="ts">
	import { goto } from '$app/navigation';
	import { ApiError, errorMessage, joinPairInvite } from '#lib/api.js';
	import { directPolicyLabel } from '#lib/directPolicy.js';
	import { t } from '#lib/i18n.svelte.js';
	import { notifications } from '#lib/notifications.svelte.js';
	import Button from '#lib/components/Button.svelte';
	import FieldError from '#lib/components/FieldError.svelte';
	import Input from '#lib/components/Input.svelte';
	import QrScannerDialog from '#lib/components/QrScannerDialog.svelte';
	import Select from '#lib/components/Select.svelte';
	import Switch from '#lib/components/Switch.svelte';
	import Textarea from '#lib/components/Textarea.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let joinForm = $state({
		link: '',
		code: '',
		alias: '',
		display_name: '',
		profile: '',
		on_demand: true,
		enabled: true
	});
	let joining = $state(false);
	let joinError = $state<string | null>(null);
	let joinFieldErrors = $state<Record<string, string>>({});
	let scannerOpen = $state(false);
	let parsedInvite = $state<{ name: string; whipUrls: string[]; publicKey: string } | null>(null);
	let parseError = $state<string | null>(null);

	let nextWhipRowID = 0;
	let whipRows = $state([{ id: nextWhipRowID++, value: '' }]);
	let dragIndex = $state<number | null>(null);
	let dragOverIndex = $state<number | null>(null);
	const currentWhipURLs = $derived(
		whipRows
			.map((row) => row.value.trim())
			.filter(Boolean)
	);

	function setWhipRows(urls: string[]) {
		whipRows = (urls.length > 0 ? urls : ['']).map((value) => ({ id: nextWhipRowID++, value }));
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

	const defaultProfile = $derived(data.profiles.find((profile) => profile.is_default) ?? null);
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
		...data.profiles
			.filter((profile) => !profile.is_default)
			.map((profile) => ({
				value: profile.id,
				label: t('friendManage.profileOption', {
					name: profile.name,
					policy: directPolicyLabel(profile.direct_policy)
				})
			}))
	]);

	async function submitJoin(event: SubmitEvent) {
		event.preventDefault();
		if (joining) {
			return;
		}
		joinError = null;
		joinFieldErrors = {};
		const alias = joinForm.alias.trim();
		if (!alias) {
			joinFieldErrors = { alias: t('pairCreate.aliasRequired') };
			return;
		}
		if (!/^[a-z0-9-]{1,32}$/.test(alias)) {
			joinFieldErrors = { alias: t('pairCreate.aliasInvalid') };
			return;
		}
		joining = true;
		try {
			const result = await joinPairInvite({
				link: joinForm.link.trim(),
				code: joinForm.code.trim(),
				alias,
				display_name: joinForm.display_name.trim() || undefined,
				profile: joinForm.profile || undefined,
				peer_whip_urls: currentWhipURLs,
				on_demand: joinForm.on_demand,
				enabled: joinForm.enabled
			});
			notifications.success(t('pairJoin.addedToast', { alias: result.friend.alias }));
			await goto('/');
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
		joinForm = {
			link: '',
			code: '',
			alias: '',
			display_name: '',
			profile: '',
			on_demand: true,
			enabled: true
		};
		joinError = null;
		joinFieldErrors = {};
		parsedInvite = null;
		parseError = null;
		setWhipRows([]);
	}

	function decodeBase64Url(value: string): string {
		const normalized = value.replace(/-/g, '+').replace(/_/g, '/');
		const padded = normalized + '='.repeat((4 - (normalized.length % 4)) % 4);
		return atob(padded);
	}

	function parseInviteLink(raw: string): { name: string; whipUrls: string[]; publicKey: string } | null {
		let url: URL;
		try {
			url = new URL(raw.trim());
		} catch {
			return null;
		}
		if (url.protocol !== 'we-local:' || url.hostname !== 'pair') {
			return null;
		}
		const encoded = url.searchParams.get('d');
		if (!encoded) {
			return null;
		}
		try {
			const payload: unknown = JSON.parse(decodeBase64Url(encoded));
			if (!payload || typeof payload !== 'object') {
				return null;
			}
			const data = payload as Record<string, unknown>;
			if (data.v !== 1) {
				return null;
			}
			if (typeof data.id !== 'string' || !data.id) {
				return null;
			}
			if (typeof data.secret !== 'string' || !data.secret) {
				return null;
			}
			if (typeof data.public_key !== 'string' || !/^[0-9a-f]{64}$/.test(data.public_key)) {
				return null;
			}
			const whipUrls = Array.isArray(data.whip_urls)
				? data.whip_urls
						.filter((item): item is string => typeof item === 'string' && item.trim() !== '')
						.map((item) => item.trim())
				: [];
			return {
				name: typeof data.name === 'string' ? data.name : '',
				whipUrls,
				publicKey: data.public_key
			};
		} catch {
			return null;
		}
	}

	function applyParsedLink(raw: string): boolean {
		const parsed = parseInviteLink(raw);
		if (!parsed) {
			parsedInvite = null;
			return false;
		}
		parseError = null;
		parsedInvite = parsed;
		setWhipRows(parsed.whipUrls);
		return true;
	}

	function reparseInvite() {
		if (joining) {
			return;
		}
		if (!joinForm.link.trim()) {
			parsedInvite = null;
			parseError = t('pairJoin.parseEmpty');
			return;
		}
		if (!applyParsedLink(joinForm.link)) {
			parseError = t('pairJoin.invalidLink');
			notifications.error(t('pairJoin.invalidLink'));
			return;
		}
		notifications.success(t('pairJoin.reparseSuccess'));
	}

	function handleLinkInput(event: Event) {
		const raw = (event.currentTarget as HTMLTextAreaElement).value.trim();
		parseError = null;
		if (!raw) {
			parsedInvite = null;
			return;
		}
		applyParsedLink(raw);
	}

	function handleScannedLink(link: string) {
		joinForm.link = link;
		parseError = null;
		applyParsedLink(link);
		if (joinFieldErrors.link) {
			const { link: _link, ...rest } = joinFieldErrors;
			joinFieldErrors = rest;
		}
		notifications.success(t('pairJoin.scannedToast'));
	}
</script>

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
		<div class="flex flex-wrap items-center justify-between gap-2">
			<label
				for="pair-join-link"
				class="block text-sm font-medium text-slate-800 dark:text-slate-200"
			>
				{t('pairJoin.inviteLink')} <span class="text-rose-600 dark:text-rose-400">*</span>
			</label>
			<div class="flex items-center gap-2">
				<Button
					size="sm"
					class="shrink-0 whitespace-nowrap"
					disabled={joining || !joinForm.link.trim()}
					onclick={reparseInvite}
				>
					{t('pairJoin.reparse')}
				</Button>
				<Button size="sm" class="shrink-0 whitespace-nowrap" disabled={joining} onclick={() => (scannerOpen = true)}>
					{t('pairJoin.scanQR')}
				</Button>
			</div>
		</div>
		<Textarea
			id="pair-join-link"
			bind:value={joinForm.link}
			oninput={handleLinkInput}
			placeholder="we-local://pair?d=..."
			rows={2}
			disabled={joining}
			invalid={Boolean(joinFieldErrors.link)}
			required
			class="font-mono text-xs"
		/>
		{#if parsedInvite}
			<p class="text-xs text-slate-600 dark:text-slate-400">
				{t('pairJoin.parsedInvite', {
					name: parsedInvite.name || '-',
					count: parsedInvite.whipUrls.length
				})}
			</p>
		{/if}
		{#if parseError}
			<p class="text-xs text-rose-600 dark:text-rose-300" role="alert">{parseError}</p>
		{/if}
		<FieldError message={joinFieldErrors.link} />
	</div>
	<div class="space-y-1.5">
		<label
			for="pair-join-code"
			class="block text-sm font-medium text-slate-800 dark:text-slate-200"
		>
			{t('pairJoin.code')} <span class="text-rose-600 dark:text-rose-400">*</span>
		</label>
		<div class="max-w-xs">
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
		</div>
		<FieldError message={joinFieldErrors.code} />
	</div>
	<div class="grid gap-5 sm:grid-cols-2">
		<div class="space-y-1.5">
			<label
				for="pair-join-alias"
				class="block text-sm font-medium text-slate-800 dark:text-slate-200"
			>
				{t('pairJoin.alias')} <span class="text-rose-600 dark:text-rose-400">*</span>
			</label>
			<Input
				id="pair-join-alias"
				bind:value={joinForm.alias}
				placeholder="alice"
				disabled={joining}
				invalid={Boolean(joinFieldErrors.alias)}
				required
				maxlength={32}
			/>
			<p class="text-xs text-slate-500">
				{t('pairJoin.aliasHint')}
			</p>
			<FieldError message={joinFieldErrors.alias} />
		</div>
		<div class="space-y-1.5">
			<label
				for="pair-join-display-name"
				class="block text-sm font-medium text-slate-800 dark:text-slate-200"
			>
				{t('pairJoin.displayName')}
			</label>
			<Input
				id="pair-join-display-name"
				bind:value={joinForm.display_name}
				placeholder="Alice"
				disabled={joining}
				invalid={Boolean(joinFieldErrors.display_name)}
				maxlength={100}
			/>
			<p class="text-xs text-slate-500">{t('pairJoin.displayNameHint')}</p>
			<FieldError message={joinFieldErrors.display_name} />
		</div>
	</div>
	<div class="space-y-1.5">
		<label
			for="pair-join-peer-public"
			class="block text-sm font-medium text-slate-800 dark:text-slate-200"
		>
			{t('friendNew.peerPublic')} <span class="text-rose-600 dark:text-rose-400">*</span>
		</label>
		<Input
			id="pair-join-peer-public"
			value={parsedInvite?.publicKey ?? ''}
			placeholder={t('pairJoin.peerPublicPlaceholder')}
			readonly
			class="font-mono"
		/>
		<p class="text-xs text-slate-500">{t('friendNew.peerPublicHint')}</p>
		<FieldError message={joinFieldErrors.peer_public} />
	</div>
	<div class="space-y-1.5">
		<label
			for="pair-join-whip-urls"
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
						draggable={!joining}
						ondragstart={(event) => startWhipDrag(event, index)}
						ondragend={resetWhipDrag}
						aria-label={t('friendManage.dragWhip', { index: index + 1 })}
						title={t('friendManage.dragSort')}
						class="inline-flex h-8 w-6 shrink-0 cursor-grab items-center justify-center text-slate-400 active:cursor-grabbing"
					>
						⋮⋮
					</span>
					<Input
						id={`pair-join-whip-url-${row.id}`}
						bind:value={row.value}
						placeholder="wss://linker.example.com/api/salt/whip/ep"
						disabled={joining}
						class="flex-1 font-mono text-xs"
					/>
					{#if index === 0}
						<button
							type="button"
							aria-label={t('friendManage.addWhip')}
							title={t('friendManage.addWhip')}
							disabled={joining}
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
							disabled={joining}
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
		<FieldError message={joinFieldErrors.whip_urls} />
	</div>
	<div class="space-y-1.5">
		<label
			for="pair-join-profile"
			class="block text-sm font-medium text-slate-800 dark:text-slate-200"
		>
			{t('friendNew.profile')}
		</label>
		<Select
			id="pair-join-profile"
			bind:value={joinForm.profile}
			options={profileOptions}
			disabled={joining}
			invalid={Boolean(data.profilesError || joinFieldErrors.profile)}
		/>
		<p class="text-xs text-slate-500">
			{t('friendNew.profileHintBefore')}<a
				href="/profiles/"
				class="text-brand-700 underline-offset-2 hover:underline dark:text-brand-300"
				>{t('nav.profiles')}</a
			>{t('friendNew.profileHintAfter')}
		</p>
		{#if data.profilesError}
			<p class="text-xs text-rose-600 dark:text-rose-300">{data.profilesError}</p>
		{/if}
		<FieldError message={joinFieldErrors.profile} />
	</div>
	<div class="flex items-start justify-between gap-3 rounded-lg border border-slate-200 p-3 dark:border-slate-700">
		<div class="space-y-0.5">
			<p class="text-sm font-medium text-slate-800 dark:text-slate-200">{t('friendManage.onDemand')}</p>
			<p class="text-xs text-slate-500">{t('friendManage.onDemandHint')}</p>
		</div>
		<Switch bind:checked={joinForm.on_demand} ariaLabel={t('friendManage.onDemand')} disabled={joining} />
	</div>
	{#if joinError && Object.keys(joinFieldErrors).length > 0}
		<p class="text-sm text-rose-600 dark:text-rose-300" role="alert">{joinError}</p>
	{/if}
	<div class="flex flex-wrap items-center justify-between gap-4">
		<Switch bind:checked={joinForm.enabled} label={t('friendNew.enableNow')} disabled={joining} />
		<div class="flex items-center gap-2">
			<Button variant="ghost" disabled={joining} onclick={resetJoinForm}>{t('pairJoin.clear')}</Button>
			<Button
				variant="primary"
				type="submit"
				loading={joining}
				disabled={!joinForm.link.trim() || !joinForm.code.trim() || !joinForm.alias.trim()}
			>
				{t('pairJoin.join')}
			</Button>
		</div>
	</div>
</form>

<QrScannerDialog bind:open={scannerOpen} onscanned={handleScannedLink} />
