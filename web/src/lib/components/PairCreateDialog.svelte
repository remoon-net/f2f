<script lang="ts">
	import { untrack } from 'svelte';
	import { ApiError, createPairInvite, errorMessage } from '#lib/api.js';
	import { t } from '#lib/i18n.svelte.js';
	import { directPolicyLabel } from '#lib/directPolicy.js';
	import type { PairInviteResponse, PolicyProfileRecord } from '#lib/types.js';
	import Button from './Button.svelte';
	import FieldError from './FieldError.svelte';
	import Input from './Input.svelte';
	import Select from './Select.svelte';

	let {
		open = $bindable(false),
		profiles,
		profilesError = null,
		oncreated
	}: {
		open?: boolean;
		profiles: PolicyProfileRecord[];
		profilesError?: string | null;
		oncreated: (invite: PairInviteResponse) => void;
	} = $props();

	let form = $state({ profile: '', alias: '', display_name: '' });
	let creating = $state(false);
	let createError = $state<string | null>(null);
	let aliasError = $state<string | null>(null);
	let dialog = $state<HTMLDialogElement | null>(null);

	const profileOptions = $derived(
		profiles.map((profile) => ({
			value: profile.id,
			label: t('pairCreate.profileOption', {
				name: profile.name,
				policy: directPolicyLabel(profile.direct_policy),
				suffix: profile.is_default ? t('pairCreate.defaultSuffix') : ''
			})
		}))
	);

	$effect(() => {
		const el = dialog;
		if (!el) {
			return;
		}
		if (open && !el.open) {
			el.showModal();
		} else if (!open && el.open) {
			el.close();
		}
	});

	$effect(() => {
		if (open) {
			createError = null;
			aliasError = null;
			if (!untrack(() => form.profile)) {
				const defaultProfile = untrack(
					() => profiles.find((profile) => profile.is_default) ?? profiles[0] ?? null
				);
				if (defaultProfile) {
					form.profile = defaultProfile.id;
				}
			}
		}
	});

	function close() {
		if (creating) {
			return;
		}
		open = false;
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (creating) {
			return;
		}
		const alias = form.alias.trim();
		aliasError = null;
		createError = null;
		if (!alias) {
			aliasError = t('pairCreate.aliasRequired');
			return;
		}
		if (!/^[a-z0-9-]{1,32}$/.test(alias)) {
			aliasError = t('pairCreate.aliasInvalid');
			return;
		}
		creating = true;
		try {
			const result = await createPairInvite({
				alias,
				display_name: form.display_name.trim() || undefined,
				profile: form.profile || undefined
			});
			form.alias = '';
			form.display_name = '';
			oncreated(result);
			open = false;
		} catch (error) {
			if (error instanceof ApiError) {
				const fields = error.fieldErrors();
				if (fields.alias) {
					aliasError = fields.alias;
				}
				createError = error.message;
			} else {
				createError = errorMessage(error);
			}
		} finally {
			creating = false;
		}
	}
</script>

<dialog
	bind:this={dialog}
	onclose={() => {
		open = false;
	}}
	oncancel={(event) => {
		event.preventDefault();
		close();
	}}
	class="m-auto max-h-[calc(100dvh-2rem)] w-[min(28rem,calc(100vw-2rem))] overflow-y-auto overscroll-contain rounded-xl border border-slate-200 bg-white p-0 text-slate-900 shadow-2xl backdrop:bg-slate-900/40 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100 dark:backdrop:bg-slate-950/70"
>
	<form class="space-y-4 p-5" onsubmit={submit}>
		<div class="space-y-1">
			<h2 class="text-base font-semibold text-slate-900 dark:text-slate-100">{t('pairCreate.title')}</h2>
			<p class="text-sm text-slate-600 dark:text-slate-400">
				{t('pairCreate.description')}
			</p>
		</div>

		{#if createError && !aliasError}
			<p
				class="rounded-lg border border-rose-300 bg-rose-50 px-3 py-2 text-sm text-rose-700 dark:border-rose-500/40 dark:bg-rose-500/10 dark:text-rose-200"
				role="alert"
			>
				{createError}
			</p>
		{/if}

		<div class="space-y-1.5">
			<label for="pair-profile" class="block text-sm font-medium text-slate-800 dark:text-slate-200">
				{t('pairCreate.profile')} <span class="text-rose-600 dark:text-rose-400">*</span>
			</label>
			<Select
				id="pair-profile"
				bind:value={form.profile}
				options={profileOptions}
				disabled={creating}
				required
				invalid={Boolean(profilesError)}
			/>
			{#if profilesError}
				<p class="text-xs text-rose-600 dark:text-rose-300">{profilesError}</p>
			{/if}
		</div>

		<div class="space-y-1.5">
			<label for="pair-alias" class="block text-sm font-medium text-slate-800 dark:text-slate-200">
				{t('pairCreate.alias')} <span class="text-rose-600 dark:text-rose-400">*</span>
			</label>
			<Input
				id="pair-alias"
				bind:value={form.alias}
				placeholder="alice"
				disabled={creating}
				invalid={Boolean(aliasError)}
				required
				maxlength={32}
			/>
			<p class="text-xs text-slate-500">{t('pairCreate.aliasHint')}</p>
			<FieldError message={aliasError} />
		</div>

		<details
			class="rounded-lg border border-slate-200 bg-slate-50/60 dark:border-slate-800 dark:bg-slate-950/30"
		>
			<summary
				class="cursor-pointer list-none px-3 py-2 text-sm font-medium text-slate-700 select-none dark:text-slate-300"
			>
				{t('pairCreate.more')}
			</summary>
			<div class="space-y-1.5 border-t border-slate-200 px-3 py-3 dark:border-slate-800">
				<label
					for="pair-display-name"
					class="block text-sm font-medium text-slate-800 dark:text-slate-200"
				>
					{t('pairCreate.displayName')}
				</label>
				<Input
					id="pair-display-name"
					bind:value={form.display_name}
					placeholder="Alice"
					disabled={creating}
					maxlength={100}
				/>
				<p class="text-xs text-slate-500">{t('pairCreate.displayNameHint')}</p>
			</div>
		</details>

		<div class="space-y-3">
			<p class="text-xs text-slate-500">{t('pairCreate.needLinker')}</p>
			<div class="flex justify-end gap-2">
				<Button variant="ghost" class="whitespace-nowrap" disabled={creating} onclick={close}>
					{t('common.cancel')}
				</Button>
				<Button
					variant="primary"
					type="submit"
					class="whitespace-nowrap"
					loading={creating}
					disabled={!form.alias.trim() || !form.profile}
				>
					{t('pairCreate.title')}
				</Button>
			</div>
		</div>
	</form>
</dialog>
