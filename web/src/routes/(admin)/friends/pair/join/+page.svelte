<script lang="ts">
	import { goto } from '$app/navigation';
	import { ApiError, errorMessage, joinPairInvite } from '#lib/api.js';
	import { t } from '#lib/i18n.svelte.js';
	import { notifications } from '#lib/notifications.svelte.js';
	import Button from '#lib/components/Button.svelte';
	import FieldError from '#lib/components/FieldError.svelte';
	import Input from '#lib/components/Input.svelte';
	import QrScannerDialog from '#lib/components/QrScannerDialog.svelte';
	import Textarea from '#lib/components/Textarea.svelte';

	let joinForm = $state({ link: '', code: '', alias: '', display_name: '' });
	let joining = $state(false);
	let joinError = $state<string | null>(null);
	let joinFieldErrors = $state<Record<string, string>>({});
	let scannerOpen = $state(false);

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
				display_name: joinForm.display_name.trim() || undefined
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
		joinForm = { link: '', code: '', alias: '', display_name: '' };
		joinError = null;
		joinFieldErrors = {};
	}

	function handleScannedLink(link: string) {
		joinForm.link = link;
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
			<Button size="sm" disabled={joining} onclick={() => (scannerOpen = true)}>
				{t('pairJoin.scanQR')}
			</Button>
		</div>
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
			{t('pairJoin.code')} <span class="text-rose-600 dark:text-rose-400">*</span>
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
	<div class="grid gap-4 sm:grid-cols-2">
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
	{#if joinError && Object.keys(joinFieldErrors).length > 0}
		<p class="text-sm text-rose-600 dark:text-rose-300" role="alert">{joinError}</p>
	{/if}
	<div class="flex justify-end gap-2">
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
</form>

<QrScannerDialog bind:open={scannerOpen} onscanned={handleScannedLink} />
