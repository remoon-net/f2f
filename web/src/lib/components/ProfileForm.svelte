<script lang="ts">
	import { untrack } from 'svelte';
	import { invalidate } from '$app/navigation';
	import { ApiError, createProfile, errorMessage, updateProfile } from '#lib/api.js';
	import { DIRECT_POLICY_OPTIONS } from '#lib/directPolicy.js';
	import { notifications } from '#lib/notifications.svelte.js';
	import type { DirectPolicy, PolicyProfileRecord } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import FieldError from '#lib/components/FieldError.svelte';
	import Input from '#lib/components/Input.svelte';
	import Select from '#lib/components/Select.svelte';

	let {
		profile = null,
		onSaved,
		onCancel
	}: {
		profile?: PolicyProfileRecord | null;
		onSaved: () => void;
		onCancel: () => void;
	} = $props();

	const editing = $derived(profile !== null);

	let submitting = $state(false);
	let formError = $state<string | null>(null);
	let fieldErrors = $state<Record<string, string>>({});
	let form = $state(
		untrack(() => ({
			name: profile?.name ?? '',
			direct_policy: (profile?.direct_policy ?? 'auto') as DirectPolicy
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
			if (profile) {
				await updateProfile(profile.id, {
					name: form.name.trim(),
					direct_policy: form.direct_policy
				});
				notifications.success(`已更新策略方案 ${form.name.trim()}`);
			} else {
				const created = await createProfile({
					name: form.name.trim(),
					direct_policy: form.direct_policy
				});
				notifications.success(`已添加策略方案 ${created.name}`);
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
			这是默认策略方案：未指定策略方案的好友会使用它的直连策略；默认策略方案不可删除，也不可取消默认。
		</p>
	{/if}

	<div class="space-y-1.5">
		<label for="profile-name" class="block text-sm font-medium text-slate-800 dark:text-slate-200">
			名称 <span class="text-rose-600 dark:text-rose-400">*</span>
		</label>
		<Input
			id="profile-name"
			bind:value={form.name}
			placeholder="如 仅中继"
			disabled={submitting}
			invalid={Boolean(fieldErrors.name)}
			maxlength={100}
		/>
		<p class="text-xs text-slate-500">在好友的策略方案选择中展示，名称不可重复</p>
		<FieldError message={fieldErrors.name} />
	</div>

	<div class="space-y-1.5">
		<label
			for="profile-direct-policy"
			class="block text-sm font-medium text-slate-800 dark:text-slate-200"
		>
			直连策略
		</label>
		<Select
			id="profile-direct-policy"
			bind:value={form.direct_policy}
			options={DIRECT_POLICY_OPTIONS}
			disabled={submitting}
			invalid={Boolean(fieldErrors.direct_policy)}
		/>
		<p class="text-xs text-slate-500">
			auto：优先 WebRTC 直连并回退 WS 中继；relay_only：仅 WS 中继；direct_only：仅 WebRTC 直连
		</p>
		<FieldError message={fieldErrors.direct_policy} />
	</div>

	<div class="flex flex-wrap items-center justify-end gap-2">
		<Button variant="ghost" disabled={submitting} onclick={onCancel}>取消</Button>
		<Button variant="primary" type="submit" loading={submitting}>
			{editing ? '保存修改' : '添加策略方案'}
		</Button>
	</div>
</form>
