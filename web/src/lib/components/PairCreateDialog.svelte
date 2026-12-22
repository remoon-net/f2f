<script lang="ts">
	import { untrack } from 'svelte';
	import { ApiError, createPairInvite, errorMessage } from '#lib/api.js';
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
			label: `${profile.name}（${directPolicyLabel(profile.direct_policy)}）${profile.is_default ? ' · 默认' : ''}`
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
			aliasError = '请填写别名';
			return;
		}
		if (!/^[a-z0-9-]{1,32}$/.test(alias)) {
			aliasError = '别名格式无效，需为小写字母、数字或 -，长度 1-32';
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
			<h2 class="text-base font-semibold text-slate-900 dark:text-slate-100">新建配对</h2>
			<p class="text-sm text-slate-600 dark:text-slate-400">
				选择策略方案并设置好友别名；生成后好友需在 5 分钟内输入 6 位配对码完成配对。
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
				策略方案 <span class="text-rose-600 dark:text-rose-400">*</span>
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
				别名 <span class="text-rose-600 dark:text-rose-400">*</span>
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
			<p class="text-xs text-slate-500">小写字母、数字或 -，长度 1-32，对应 &lt;alias&gt;.we.localhost</p>
			<FieldError message={aliasError} />
		</div>

		<details
			class="rounded-lg border border-slate-200 bg-slate-50/60 dark:border-slate-800 dark:bg-slate-950/30"
		>
			<summary
				class="cursor-pointer list-none px-3 py-2 text-sm font-medium text-slate-700 select-none dark:text-slate-300"
			>
				更多选项（显示名称）
			</summary>
			<div class="space-y-1.5 border-t border-slate-200 px-3 py-3 dark:border-slate-800">
				<label
					for="pair-display-name"
					class="block text-sm font-medium text-slate-800 dark:text-slate-200"
				>
					显示名称
				</label>
				<Input
					id="pair-display-name"
					bind:value={form.display_name}
					placeholder="Alice"
					disabled={creating}
					maxlength={100}
				/>
				<p class="text-xs text-slate-500">可选，仅自己可见。</p>
			</div>
		</details>

		<div class="space-y-3">
			<p class="text-xs text-slate-500">需要至少一个启用且填写了 whip 地址的 linker。</p>
			<div class="flex justify-end gap-2">
				<Button variant="ghost" class="whitespace-nowrap" disabled={creating} onclick={close}>
					取消
				</Button>
				<Button
					variant="primary"
					type="submit"
					class="whitespace-nowrap"
					loading={creating}
					disabled={!form.alias.trim() || !form.profile}
				>
					新建配对
				</Button>
			</div>
		</div>
	</form>
</dialog>
