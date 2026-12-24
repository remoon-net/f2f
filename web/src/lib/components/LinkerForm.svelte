<script lang="ts">
	import { untrack } from 'svelte';
	import { invalidate } from '$app/navigation';
	import { ApiError, createLinker, errorMessage, updateLinker } from '#lib/api.js';
	import { t } from '#lib/i18n.svelte.js';
	import { notifications } from '#lib/notifications.svelte.js';
	import type { LinkerRecord } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import FieldError from '#lib/components/FieldError.svelte';
	import Input from '#lib/components/Input.svelte';
	import Switch from '#lib/components/Switch.svelte';

	let {
		linker = null,
		onSaved,
		onCancel
	}: {
		linker?: LinkerRecord | null;
		onSaved: () => void;
		onCancel: () => void;
	} = $props();

	const editing = $derived(linker !== null);

	let submitting = $state(false);
	let formError = $state<string | null>(null);
	let fieldErrors = $state<Record<string, string>>({});
	let form = $state(
		untrack(() => ({
			name: linker?.name ?? '',
			linker: linker?.linker ?? '',
			whip: linker?.whip ?? '',
			disabled: linker?.disabled ?? false
		}))
	);

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (submitting) {
			return;
		}
		submitting = true;
		fieldErrors = {};
		formError = null;
		try {
			if (linker) {
				await updateLinker(linker.id, {
					name: form.name.trim(),
					linker: form.linker.trim(),
					whip: form.whip.trim(),
					disabled: form.disabled
				});
				notifications.success(t('linkerForm.updatedToast', { name: form.name.trim() || form.linker.trim() }));
			} else {
				const created = await createLinker({
					name: form.name.trim(),
					linker: form.linker.trim(),
					whip: form.whip.trim(),
					disabled: form.disabled
				});
				notifications.success(t('linkerForm.addedToast', { name: created.name || created.linker }));
			}
			await invalidate('app:linkers');
			onSaved();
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

<form class="space-y-5" onsubmit={submit}>
	{#if formError && Object.keys(fieldErrors).length === 0}
		<p
			class="rounded-lg border border-rose-300 bg-rose-50 px-3 py-2 text-sm text-rose-700 dark:border-rose-500/40 dark:bg-rose-500/10 dark:text-rose-200"
			role="alert"
		>
			{formError}
		</p>
	{/if}

	<div class="space-y-1.5">
		<label for="linker-name" class="block text-sm font-medium text-slate-800 dark:text-slate-200">
			{t('linkerForm.name')}
		</label>
		<Input
			id="linker-name"
			bind:value={form.name}
			placeholder="primary"
			disabled={submitting}
			invalid={Boolean(fieldErrors.name)}
			maxlength={100}
		/>
		<p class="text-xs text-slate-500">{t('linkerForm.nameHint')}</p>
		<FieldError message={fieldErrors.name} />
	</div>

	<div class="space-y-1.5">
		<label for="linker-url" class="block text-sm font-medium text-slate-800 dark:text-slate-200">
			Linker URL <span class="text-rose-600 dark:text-rose-400">*</span>
		</label>
		<Input
			id="linker-url"
			bind:value={form.linker}
			placeholder="wss://linker.example.com/api/salt/link/ep/token"
			disabled={submitting}
			invalid={Boolean(fieldErrors.linker)}
			class="font-mono"
		/>
		<p class="text-xs text-slate-500">
			{t('linkerForm.linkerHint')}
		</p>
		<FieldError message={fieldErrors.linker} />
	</div>

	<div class="space-y-1.5">
		<label for="linker-whip" class="block text-sm font-medium text-slate-800 dark:text-slate-200">
			Whip URL
		</label>
		<Input
			id="linker-whip"
			bind:value={form.whip}
			placeholder="https://linker.example.com/api/salt/whip/ep/token"
			disabled={submitting}
			invalid={Boolean(fieldErrors.whip)}
			class="font-mono"
		/>
		<p class="text-xs text-slate-500">{t('linkerForm.whipHint')}</p>
		<FieldError message={fieldErrors.whip} />
	</div>

	<div class="flex flex-wrap items-center justify-between gap-4">
		<Switch bind:checked={form.disabled} label={t('linkerForm.disabled')} disabled={submitting} />
		<div class="flex items-center gap-2">
			<Button variant="ghost" disabled={submitting} onclick={onCancel}>{t('common.cancel')}</Button>
			<Button variant="primary" type="submit" loading={submitting}>
				{editing ? t('linkerForm.save') : t('linkerForm.add')}
			</Button>
		</div>
	</div>
</form>
