<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { ApiError, createFriend, errorMessage, generateIdentityKeyPair } from '#lib/api.js';
	import { directPolicyLabel } from '#lib/directPolicy.js';
	import { t } from '#lib/i18n.svelte.js';
	import { notifications } from '#lib/notifications.svelte.js';
	import Button from '#lib/components/Button.svelte';
	import ButtonLink from '#lib/components/ButtonLink.svelte';
	import Card from '#lib/components/Card.svelte';
	import FieldError from '#lib/components/FieldError.svelte';
	import Input from '#lib/components/Input.svelte';
	import Select from '#lib/components/Select.svelte';
	import Switch from '#lib/components/Switch.svelte';
	import type { IdentityKeyPair } from '#lib/types.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let submitting = $state(false);
	let formError = $state<string | null>(null);
	let fieldErrors = $state<Record<string, string>>({});
	let keypair = $state<IdentityKeyPair | null>(null);
	let generatingKeypair = $state(false);
	let copyingKeypair = $state(false);
	let copyingPsk = $state(false);
	let form = $state({
		alias: '',
		display_name: '',
		peer_public: '',
		psk: '',
		on_demand: true,
		profile: '',
		enabled: true
	});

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

	let nextWhipRowID = 0;
	let whipRows = $state([{ id: nextWhipRowID++, value: '' }]);
	let dragIndex = $state<number | null>(null);
	let dragOverIndex = $state<number | null>(null);
	const currentWhipURLs = $derived(
		whipRows
			.map((row) => row.value.trim())
			.filter(Boolean)
	);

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

	async function generateKeypair(notify = true) {
		if (generatingKeypair) {
			return;
		}
		generatingKeypair = true;
		try {
			keypair = await generateIdentityKeyPair();
			if (fieldErrors.identity_private) {
				const { identity_private: _ignored, ...rest } = fieldErrors;
				fieldErrors = rest;
			}
			if (notify) {
				notifications.success(t('friendNew.keypairGenerated'));
			}
		} catch (error) {
			notifications.error(errorMessage(error));
		} finally {
			generatingKeypair = false;
		}
	}

	function generatePsk(notify = true) {
		const bytes = new Uint8Array(32);
		crypto.getRandomValues(bytes);
		form.psk = Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join('');
		if (fieldErrors.psk) {
			const { psk: _ignored, ...rest } = fieldErrors;
			fieldErrors = rest;
		}
		if (notify) {
			notifications.success(t('friendNew.pskGenerated'));
		}
	}

	onMount(() => {
		void generateKeypair(false);
		generatePsk(false);
	});

	async function copyIdentityPublic() {
		if (!keypair || copyingKeypair) {
			return;
		}
		copyingKeypair = true;
		try {
			if (!navigator.clipboard?.writeText) {
				throw new Error('clipboard unavailable');
			}
			await navigator.clipboard.writeText(keypair.identity_public);
			notifications.success(t('friendNew.keypairCopied'));
		} catch {
			notifications.error(t('friendNew.keypairCopyFailed'));
		} finally {
			copyingKeypair = false;
		}
	}

	async function copyPsk() {
		if (!form.psk || copyingPsk) {
			return;
		}
		copyingPsk = true;
		try {
			if (!navigator.clipboard?.writeText) {
				throw new Error('clipboard unavailable');
			}
			await navigator.clipboard.writeText(form.psk);
			notifications.success(t('friendNew.pskCopied'));
		} catch {
			notifications.error(t('friendNew.pskCopyFailed'));
		} finally {
			copyingPsk = false;
		}
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (submitting) {
			return;
		}
		fieldErrors = {};
		formError = null;
		const nextErrors: Record<string, string> = {};
		const alias = form.alias.trim();
		if (!alias) {
			nextErrors.alias = t('pairCreate.aliasRequired');
		} else if (!/^[a-z0-9-]{1,32}$/.test(alias)) {
			nextErrors.alias = t('pairCreate.aliasInvalid');
		}
		const peerPublic = form.peer_public.trim();
		if (!peerPublic) {
			nextErrors.peer_public = t('friendNew.peerPublicRequired');
		} else if (!/^[0-9a-f]{64}$/.test(peerPublic)) {
			nextErrors.peer_public = t('friendNew.peerPublicInvalid');
		}
		const psk = form.psk.trim();
		if (!psk) {
			nextErrors.psk = t('friendNew.pskRequired');
		} else if (!/^[0-9a-f]{64}$/.test(psk)) {
			nextErrors.psk = t('friendNew.pskInvalid');
		}
		if (!keypair) {
			nextErrors.identity_private = t('friendNew.keypairRequired');
		}
		if (Object.keys(nextErrors).length > 0) {
			fieldErrors = nextErrors;
			return;
		}
		submitting = true;
		try {
			const created = await createFriend({
				alias,
				display_name: form.display_name.trim(),
				peer_public: peerPublic,
				identity_private: keypair?.identity_private,
				identity_public: keypair?.identity_public,
				psk,
				whip_urls: currentWhipURLs,
				on_demand: form.on_demand,
				profile: form.profile || undefined,
				enabled: form.enabled
			});
			notifications.success(t('friendNew.addedToast', { alias: created.alias }));
			await goto('/');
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
</script>

<svelte:head>
	<title>{t('friendNew.pageTitle')}</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">we-local</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">{t('friendNew.title')}</h1>
			<p class="text-sm text-slate-600 dark:text-slate-400">
				{t('friendNew.description')}
			</p>
		</div>
		<ButtonLink href="/">{t('friendNew.back')}</ButtonLink>
	</header>

	<Card
		title={t('friendNew.cardTitle')}
		description={t('friendNew.cardDescription')}
	>
		<form class="space-y-5" onsubmit={submit}>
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
						{t('friendNew.alias')} <span class="text-rose-600 dark:text-rose-400">*</span>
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
						{t('friendNew.aliasHint')}
					</p>
					<FieldError message={fieldErrors.alias} />
				</div>

				<div class="space-y-1.5">
					<label
						for="friend-display-name"
						class="block text-sm font-medium text-slate-800 dark:text-slate-200"
					>
						{t('friendNew.displayName')}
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
				<div class="flex items-center justify-between gap-2">
					<label
						for="friend-identity-public"
						class="block text-sm font-medium text-slate-800 dark:text-slate-200"
					>
						{t('friendNew.keypairTitle')} <span class="text-rose-600 dark:text-rose-400">*</span>
					</label>
					<div class="flex items-center gap-1.5">
						<Button
							size="sm"
							class="shrink-0 whitespace-nowrap"
							loading={generatingKeypair}
							disabled={submitting}
							onclick={() => void generateKeypair()}
						>
							{keypair ? t('friendNew.regenerateKeypair') : t('friendNew.generateKeypair')}
						</Button>
						<Button
							size="sm"
							class="shrink-0 whitespace-nowrap"
							loading={copyingKeypair}
							disabled={submitting || !keypair}
							onclick={() => void copyIdentityPublic()}
						>
							{t('common.copy')}
						</Button>
					</div>
				</div>
				<Input
					id="friend-identity-public"
					value={keypair?.identity_public ?? ''}
					placeholder={t('friendNew.identityPublicPlaceholder')}
					readonly
					class="font-mono"
				/>
				<p class="text-xs text-slate-500">{t('friendNew.identityPublicHint')}</p>
				<FieldError message={fieldErrors.identity_private} />
			</div>

			<div class="space-y-1.5">
				<div class="flex items-center justify-between gap-2">
					<label
						for="friend-psk"
						class="block text-sm font-medium text-slate-800 dark:text-slate-200"
					>
						PSK <span class="text-rose-600 dark:text-rose-400">*</span>
					</label>
					<div class="flex items-center gap-1.5">
						<Button
							size="sm"
							class="shrink-0 whitespace-nowrap"
							disabled={submitting}
							onclick={() => generatePsk()}
						>
							{t('friendNew.generatePsk')}
						</Button>
						<Button
							size="sm"
							class="shrink-0 whitespace-nowrap"
							loading={copyingPsk}
							disabled={submitting || !form.psk}
							onclick={() => void copyPsk()}
						>
							{t('common.copy')}
						</Button>
					</div>
				</div>
				<Input
					id="friend-psk"
					bind:value={form.psk}
					placeholder={t('friendNew.pskPlaceholder')}
					disabled={submitting}
					invalid={Boolean(fieldErrors.psk)}
					class="font-mono"
				/>
				<p class="text-xs text-slate-500">{t('friendNew.pskHint')}</p>
				<FieldError message={fieldErrors.psk} />
			</div>

			<div class="space-y-1.5">
				<label
					for="friend-peer-public"
					class="block text-sm font-medium text-slate-800 dark:text-slate-200"
				>
					{t('friendNew.peerPublic')} <span class="text-rose-600 dark:text-rose-400">*</span>
				</label>
				<Input
					id="friend-peer-public"
					bind:value={form.peer_public}
					placeholder={t('friendNew.peerPublicPlaceholder')}
					disabled={submitting}
					invalid={Boolean(fieldErrors.peer_public)}
					class="font-mono"
				/>
				<p class="text-xs text-slate-500">{t('friendNew.peerPublicHint')}</p>
				<FieldError message={fieldErrors.peer_public} />
			</div>

			<div class="space-y-1.5">
				<label
					for="friend-whip-urls"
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
								draggable={!submitting}
								ondragstart={(event) => startWhipDrag(event, index)}
								ondragend={resetWhipDrag}
								aria-label={t('friendManage.dragWhip', { index: index + 1 })}
								title={t('friendManage.dragSort')}
								class="inline-flex h-8 w-6 shrink-0 cursor-grab items-center justify-center text-slate-400 active:cursor-grabbing"
							>
								⋮⋮
							</span>
							<Input
								id={`friend-whip-url-${row.id}`}
								bind:value={row.value}
								placeholder="wss://linker.example.com/api/salt/whip/ep"
								disabled={submitting}
								class="flex-1 font-mono text-xs"
							/>
							{#if index === 0}
								<button
									type="button"
									aria-label={t('friendManage.addWhip')}
									title={t('friendManage.addWhip')}
									disabled={submitting}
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
									disabled={submitting}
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
				<FieldError message={fieldErrors.whip_urls} />
			</div>

			<div class="space-y-1.5">
				<label
					for="friend-profile"
					class="block text-sm font-medium text-slate-800 dark:text-slate-200"
				>
					{t('friendNew.profile')}
				</label>
				<Select
					id="friend-profile"
					bind:value={form.profile}
					options={profileOptions}
					disabled={submitting}
					invalid={Boolean(fieldErrors.profile)}
				/>
				<p class="text-xs text-slate-500">
					{t('friendNew.profileHintBefore')}<a
						href="/profiles/"
						class="text-brand-700 underline-offset-2 hover:underline dark:text-brand-300">{t('nav.profiles')}</a
					>{t('friendNew.profileHintAfter')}
				</p>
				{#if data.profilesError}
					<p class="text-xs text-rose-600 dark:text-rose-300">{data.profilesError}</p>
				{/if}
				<FieldError message={fieldErrors.profile} />
			</div>

			<div class="flex items-start justify-between gap-3 rounded-lg border border-slate-200 p-3 dark:border-slate-700">
				<div class="space-y-0.5">
					<p class="text-sm font-medium text-slate-800 dark:text-slate-200">{t('friendManage.onDemand')}</p>
					<p class="text-xs text-slate-500">{t('friendManage.onDemandHint')}</p>
				</div>
				<Switch bind:checked={form.on_demand} ariaLabel={t('friendManage.onDemand')} disabled={submitting} />
			</div>

			<div class="flex flex-wrap items-center justify-between gap-4">
				<Switch bind:checked={form.enabled} label={t('friendNew.enableNow')} disabled={submitting} />
				<div class="flex items-center gap-2">
					<ButtonLink variant="ghost" href="/">{t('common.cancel')}</ButtonLink>
					<Button variant="primary" type="submit" loading={submitting}>{t('friendNew.title')}</Button>
				</div>
			</div>
		</form>
	</Card>
</div>
