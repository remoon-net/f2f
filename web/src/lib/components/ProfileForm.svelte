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
	const serviceByID = $derived(new Map(services.map((service) => [service.id, service])));

	let submitting = $state(false);
	let formError = $state<string | null>(null);
	let fieldErrors = $state<Record<string, string>>({});
	let draggedIndex = $state<number | null>(null);
	let overIndex = $state<number | null>(null);
	let form = $state(
		untrack(() => ({
			name: profile?.name ?? '',
			direct_policy: (profile?.direct_policy ?? 'auto') as DirectPolicy,
			allowed_services: [...(profile?.allowed_services ?? [])]
		}))
	);
	const selectedServices = $derived(
		form.allowed_services
			.map((id) => serviceByID.get(id))
			.filter((service): service is ServiceRecord => service !== undefined)
	);
	const unselectedServices = $derived(
		serviceOptions.filter((service) => !form.allowed_services.includes(service.id))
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

	function reorderSelected(from: number, to: number) {
		if (submitting) {
			return;
		}
		const ids = selectedServices.map((service) => service.id);
		if (from === to || from < 0 || to < 0 || from >= ids.length || to >= ids.length) {
			return;
		}
		const next = [...ids];
		const [moved] = next.splice(from, 1);
		next.splice(to, 0, moved);
		const unknown = form.allowed_services.filter((id) => !serviceByID.has(id));
		form.allowed_services = [...next, ...unknown];
	}

	function moveService(index: number, delta: number) {
		reorderSelected(index, index + delta);
	}

	function handleDragStart(event: DragEvent, index: number) {
		if (submitting) {
			event.preventDefault();
			return;
		}
		draggedIndex = index;
		overIndex = index;
		if (event.dataTransfer) {
			event.dataTransfer.effectAllowed = 'move';
			event.dataTransfer.setData('text/plain', String(index));
		}
	}

	function handleDragOver(event: DragEvent, index: number) {
		if (submitting) {
			return;
		}
		event.preventDefault();
		if (event.dataTransfer) {
			event.dataTransfer.dropEffect = 'move';
		}
		overIndex = index;
	}

	function handleDrop(event: DragEvent, index: number) {
		event.preventDefault();
		if (!submitting && draggedIndex !== null) {
			reorderSelected(draggedIndex, index);
		}
		draggedIndex = null;
		overIndex = null;
	}

	function handleDragEnd() {
		draggedIndex = null;
		overIndex = null;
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

{#snippet serviceDetails(service: ServiceRecord)}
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
{/snippet}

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
		<p class="text-xs text-slate-500">{t('profileForm.allowedServicesOrderHint')}</p>
		{#if servicesError}
			<p class="text-sm text-rose-600 dark:text-rose-300" role="alert">
				{t('profileForm.servicesError', { message: servicesError })}
			</p>
		{:else if serviceOptions.length === 0}
			<p class="text-sm text-slate-500">{t('profileForm.noServices')}</p>
		{:else}
			<div class="space-y-1.5">
				<h3 class="text-xs font-medium text-slate-500 dark:text-slate-400">
					{t('profileForm.selectedServices')}
				</h3>
				{#if selectedServices.length === 0}
					<p class="text-xs text-slate-500">{t('profileForm.noSelectedServices')}</p>
				{:else}
					<ul
						class="grid gap-2 sm:grid-cols-2"
						aria-label={t('profileForm.selectedServices')}
					>
						{#each selectedServices as service, index (service.id)}
							{@const isDragging = draggedIndex === index}
							{@const isDropTarget =
								overIndex === index && draggedIndex !== null && draggedIndex !== index}
							<li
								class="flex min-w-0 flex-wrap items-start gap-x-2 gap-y-1.5 rounded-lg border px-2.5 py-2 transition {isDropTarget
									? 'border-brand-500 bg-brand-500/5 dark:border-brand-400'
									: 'border-slate-200 bg-slate-50 dark:border-slate-800 dark:bg-slate-950/40'} {isDragging
									? 'opacity-40'
									: ''} {submitting ? 'opacity-60' : ''}"
								ondragover={(event) => handleDragOver(event, index)}
								ondrop={(event) => handleDrop(event, index)}
							>
								<button
									type="button"
									class="mt-0.5 inline-flex shrink-0 items-center justify-center rounded p-1 text-slate-400 transition {submitting
										? 'cursor-not-allowed'
										: 'cursor-grab hover:bg-slate-200/70 hover:text-slate-600 active:cursor-grabbing dark:hover:bg-slate-800'}"
									draggable={submitting ? 'false' : 'true'}
									disabled={submitting}
									aria-label={t('profileForm.dragHandle')}
									title={t('profileForm.dragHandle')}
									ondragstart={(event) => handleDragStart(event, index)}
									ondragend={handleDragEnd}
								>
									<svg class="h-4 w-4" viewBox="0 0 16 16" fill="currentColor" aria-hidden="true">
										<circle cx="5" cy="3" r="1.25" />
										<circle cx="11" cy="3" r="1.25" />
										<circle cx="5" cy="8" r="1.25" />
										<circle cx="11" cy="8" r="1.25" />
										<circle cx="5" cy="13" r="1.25" />
										<circle cx="11" cy="13" r="1.25" />
									</svg>
								</button>
								<label
									class="flex min-w-32 flex-1 items-start gap-2.5 {submitting
										? 'cursor-not-allowed'
										: 'cursor-pointer'}"
								>
									<input
										type="checkbox"
										class="mt-0.5 h-4 w-4 shrink-0 accent-brand-500"
										checked={form.allowed_services.includes(service.id)}
										disabled={submitting}
										onchange={(event) =>
											toggleService(service.id, (event.currentTarget as HTMLInputElement).checked)}
									/>
									{@render serviceDetails(service)}
								</label>
								<div class="ml-auto flex shrink-0 items-center gap-1">
									<button
										type="button"
										class="inline-flex h-7 w-7 items-center justify-center rounded-md border border-slate-200 bg-white text-slate-500 transition hover:border-brand-400 hover:text-brand-600 disabled:cursor-not-allowed disabled:opacity-40 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-400 dark:hover:text-brand-300"
										aria-label={t('profileForm.moveUp')}
										title={t('profileForm.moveUp')}
										disabled={submitting || index === 0}
										onclick={() => moveService(index, -1)}
									>
										<svg
											class="h-4 w-4"
											viewBox="0 0 20 20"
											fill="none"
											stroke="currentColor"
											stroke-width="1.8"
											aria-hidden="true"
										>
											<path stroke-linecap="round" stroke-linejoin="round" d="M5 12l5-5 5 5" />
										</svg>
									</button>
									<button
										type="button"
										class="inline-flex h-7 w-7 items-center justify-center rounded-md border border-slate-200 bg-white text-slate-500 transition hover:border-brand-400 hover:text-brand-600 disabled:cursor-not-allowed disabled:opacity-40 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-400 dark:hover:text-brand-300"
										aria-label={t('profileForm.moveDown')}
										title={t('profileForm.moveDown')}
										disabled={submitting || index === selectedServices.length - 1}
										onclick={() => moveService(index, 1)}
									>
										<svg
											class="h-4 w-4"
											viewBox="0 0 20 20"
											fill="none"
											stroke="currentColor"
											stroke-width="1.8"
											aria-hidden="true"
										>
											<path stroke-linecap="round" stroke-linejoin="round" d="M5 8l5 5 5-5" />
										</svg>
									</button>
								</div>
							</li>
						{/each}
					</ul>
				{/if}
			</div>
			<div class="space-y-1.5">
				<h3 class="text-xs font-medium text-slate-500 dark:text-slate-400">
					{t('profileForm.unselectedServices')}
				</h3>
				{#if unselectedServices.length === 0}
					<p class="text-xs text-slate-500">{t('profileForm.allSelectedServices')}</p>
				{:else}
					<div class="grid gap-2 sm:grid-cols-2">
						{#each unselectedServices as service (service.id)}
							<label
								class="flex items-start gap-2.5 rounded-lg border border-slate-200 bg-slate-50 px-3 py-2 transition hover:border-brand-400 hover:bg-brand-500/5 dark:border-slate-800 dark:bg-slate-950/40 {submitting
									? 'cursor-not-allowed opacity-60'
									: 'cursor-pointer'}"
							>
								<input
									type="checkbox"
									class="mt-0.5 h-4 w-4 shrink-0 accent-brand-500"
									checked={form.allowed_services.includes(service.id)}
									disabled={submitting}
									onchange={(event) =>
										toggleService(service.id, (event.currentTarget as HTMLInputElement).checked)}
								/>
								{@render serviceDetails(service)}
							</label>
						{/each}
					</div>
				{/if}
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
