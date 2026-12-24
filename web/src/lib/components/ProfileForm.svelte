<script lang="ts">
	import { untrack } from 'svelte';
	import { invalidate } from '$app/navigation';
	import { ApiError, createProfile, errorMessage, updateProfile } from '#lib/api.js';
	import { directPolicyOptions } from '#lib/directPolicy.js';
	import { t } from '#lib/i18n.svelte.js';
	import { notifications } from '#lib/notifications.svelte.js';
	import { HOME_SERVICE_NAME, type DirectPolicy, type PolicyProfileRecord, type ServiceRecord } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import FieldError from '#lib/components/FieldError.svelte';
	import Input from '#lib/components/Input.svelte';
	import Select from '#lib/components/Select.svelte';

	let {
		profile = null,
		services = [],
		servicesError = null,
		onSaved,
		onCancel
	}: {
		profile?: PolicyProfileRecord | null;
		services?: ServiceRecord[];
		servicesError?: string | null;
		onSaved: () => void;
		onCancel: () => void;
	} = $props();

	const editing = $derived(profile !== null);
	const directPolicyOptionItems = $derived(directPolicyOptions());
	const serviceOptions = $derived(
		[...services].sort((a, b) => {
			if (a.name === HOME_SERVICE_NAME && b.name !== HOME_SERVICE_NAME) return -1;
			if (b.name === HOME_SERVICE_NAME && a.name !== HOME_SERVICE_NAME) return 1;
			return a.name.localeCompare(b.name);
		})
	);

	let submitting = $state(false);
	let formError = $state<string | null>(null);
	let fieldErrors = $state<Record<string, string>>({});
	let form = $state(
		untrack(() => ({
			name: profile?.name ?? '',
			direct_policy: (profile?.direct_policy ?? 'auto') as DirectPolicy,
			allowed_services: [...(profile?.allowed_services ?? [])]
		}))
	);

	function toggleService(id: string, checked: boolean) {
		if (checked) {
			if (!form.allowed_services.includes(id)) {
				form.allowed_services = [...form.allowed_services, id];
			}
			return;
		}
		form.allowed_services = form.allowed_services.filter((value) => value !== id);
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (submitting) {
			return;
		}
		submitting = true;
		fieldErrors = {};
		formError = null;
		try {
			if (profile) {
				await updateProfile(profile.id, {
					name: form.name.trim(),
					direct_policy: form.direct_policy,
					allowed_services: [...form.allowed_services]
				});
				notifications.success(t('profileForm.updatedToast', { name: form.name.trim() }));
			} else {
				const created = await createProfile({
					name: form.name.trim(),
					direct_policy: form.direct_policy,
					allowed_services: [...form.allowed_services]
				});
				notifications.success(t('profileForm.addedToast', { name: created.name }));
			}
			await invalidate('app:profiles');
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

	{#if profile?.is_default}
		<p
			class="rounded-lg border border-brand-200 bg-brand-50 px-3 py-2 text-xs text-brand-800 dark:border-brand-500/25 dark:bg-brand-500/5 dark:text-brand-200/80"
		>
			{t('profileForm.defaultNotice')}
		</p>
	{/if}

	<div class="space-y-1.5">
		<label for="profile-name" class="block text-sm font-medium text-slate-800 dark:text-slate-200">
			{t('profileForm.name')} <span class="text-rose-600 dark:text-rose-400">*</span>
		</label>
		<Input
			id="profile-name"
			bind:value={form.name}
			placeholder={t('profileForm.namePlaceholder')}
			disabled={submitting}
			invalid={Boolean(fieldErrors.name)}
			maxlength={100}
		/>
		<p class="text-xs text-slate-500">{t('profileForm.nameHint')}</p>
		<FieldError message={fieldErrors.name} />
	</div>

	<div class="space-y-1.5">
		<label
			for="profile-direct-policy"
			class="block text-sm font-medium text-slate-800 dark:text-slate-200"
		>
			{t('profileForm.directPolicy')}
		</label>
		<Select
			id="profile-direct-policy"
			bind:value={form.direct_policy}
			options={directPolicyOptionItems}
			disabled={submitting}
			invalid={Boolean(fieldErrors.direct_policy)}
		/>
		<p class="text-xs text-slate-500">
			{t('profileForm.directPolicyHint')}
		</p>
		<FieldError message={fieldErrors.direct_policy} />
	</div>

	<fieldset class="space-y-2">
		<legend class="block text-sm font-medium text-slate-800 dark:text-slate-200">
			{t('profileForm.allowedServices')}
		</legend>
		<p class="text-xs text-slate-500">
			{t('profileForm.allowedServicesHintBefore')}<code class="rounded bg-brand-500/10 px-1 font-mono">@</code>
			{t('profileForm.allowedServicesHintAfter')}
		</p>
		{#if servicesError}
			<p class="text-sm text-rose-600 dark:text-rose-300" role="alert">
				{t('profileForm.servicesError', { message: servicesError })}
			</p>
		{:else if serviceOptions.length === 0}
			<p class="text-sm text-slate-500">{t('profileForm.noServices')}</p>
		{:else}
			<div class="grid gap-2 sm:grid-cols-2">
				{#each serviceOptions as service (service.id)}
					<label
						class="flex cursor-pointer items-start gap-2.5 rounded-lg border border-slate-200 bg-slate-50 px-3 py-2 transition hover:border-brand-400 hover:bg-brand-500/5 dark:border-slate-800 dark:bg-slate-950/40 {submitting
							? 'cursor-not-allowed opacity-60'
							: ''}"
					>
						<input
							type="checkbox"
							class="mt-0.5 h-4 w-4 shrink-0 accent-brand-500"
							checked={form.allowed_services.includes(service.id)}
							disabled={submitting}
							onchange={(event) =>
								toggleService(service.id, (event.currentTarget as HTMLInputElement).checked)}
						/>
						<span class="min-w-0 space-y-0.5">
							<span class="flex flex-wrap items-center gap-1.5">
								<span class="font-mono text-sm font-medium text-slate-900 dark:text-slate-100">
									{service.name === HOME_SERVICE_NAME ? '@' : service.name}
								</span>
								{#if service.name === HOME_SERVICE_NAME}
									<span
										class="rounded-full border border-violet-500/30 bg-violet-500/10 px-1.5 py-0.5 text-[10px] text-violet-700 dark:text-violet-300"
									>
										{t('profileForm.homeService')}
									</span>
								{/if}
								{#if !service.enabled}
									<span
										class="rounded-full border border-slate-300 bg-slate-100 px-1.5 py-0.5 text-[10px] text-slate-600 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-400"
									>
										{t('profileForm.disabled')}
									</span>
								{/if}
							</span>
							{#if service.title}
								<span class="block truncate text-xs text-slate-500">{service.title}</span>
							{/if}
						</span>
					</label>
				{/each}
			</div>
		{/if}
		<FieldError message={fieldErrors.allowed_services} />
	</fieldset>

	<div class="flex flex-wrap items-center justify-end gap-2">
		<Button variant="ghost" disabled={submitting} onclick={onCancel}>{t('common.cancel')}</Button>
		<Button variant="primary" type="submit" loading={submitting}>
			{editing ? t('profileForm.save') : t('profileForm.add')}
		</Button>
	</div>
</form>
