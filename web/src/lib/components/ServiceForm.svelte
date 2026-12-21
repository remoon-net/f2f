<script lang="ts">
	import { untrack } from 'svelte';
	import { invalidate } from '$app/navigation';
	import { ApiError, createService, errorMessage, updateService } from '#lib/api.js';
	import { notifications } from '#lib/notifications.svelte.js';
	import type { ServiceRecord } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import FieldError from '#lib/components/FieldError.svelte';
	import Input from '#lib/components/Input.svelte';
	import Switch from '#lib/components/Switch.svelte';
	import Textarea from '#lib/components/Textarea.svelte';

	let {
		service = null,
		onSaved,
		onCancel
	}: {
		service?: ServiceRecord | null;
		onSaved: () => void;
		onCancel: () => void;
	} = $props();

	const editing = $derived(service !== null);

	let submitting = $state(false);
	let formError = $state<string | null>(null);
	let fieldErrors = $state<Record<string, string>>({});
	let form = $state(
		untrack(() => ({
			name: service?.name ?? '',
			title: service?.title ?? '',
			description: service?.description ?? '',
			upstream: service?.upstream ?? '',
			caddyfile: service?.caddyfile ?? '',
			enabled: service?.enabled ?? true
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
			if (service) {
				await updateService(service.id, {
					title: form.title.trim(),
					description: form.description.trim(),
					upstream: form.upstream.trim(),
					caddyfile: form.caddyfile.trim(),
					enabled: form.enabled
				});
				notifications.success(`已更新服务 ${service.name}`);
			} else {
				const created = await createService({
					name: form.name.trim(),
					title: form.title.trim(),
					description: form.description.trim(),
					upstream: form.upstream.trim(),
					caddyfile: form.caddyfile.trim(),
					enabled: form.enabled
				});
				notifications.success(`已添加服务 ${created.name}`);
			}
			await invalidate('app:services');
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

	<div class="grid gap-5 sm:grid-cols-2">
		<div class="space-y-1.5">
			<label for="service-name" class="block text-sm font-medium text-slate-800 dark:text-slate-200">
				服务名 <span class="text-rose-600 dark:text-rose-400">*</span>
			</label>
			<Input
				id="service-name"
				bind:value={form.name}
				placeholder="blog 或 @"
				disabled={submitting || editing}
				invalid={Boolean(fieldErrors.name)}
				maxlength={32}
			/>
			<p class="text-xs text-slate-500">
				小写字母、数字或 -（1-32），或 @ 表示主页服务；创建后不可修改
			</p>
			<FieldError message={fieldErrors.name} />
		</div>

		<div class="space-y-1.5">
			<label for="service-title" class="block text-sm font-medium text-slate-800 dark:text-slate-200">
				标题
			</label>
			<Input
				id="service-title"
				bind:value={form.title}
				placeholder="博客"
				disabled={submitting}
				invalid={Boolean(fieldErrors.title)}
				maxlength={100}
			/>
			<FieldError message={fieldErrors.title} />
		</div>
	</div>

	<div class="space-y-1.5">
		<label for="service-upstream" class="block text-sm font-medium text-slate-800 dark:text-slate-200">
			Upstream
		</label>
		<Input
			id="service-upstream"
			bind:value={form.upstream}
			placeholder="127.0.0.1:8080 或 http://127.0.0.1:8080"
			disabled={submitting}
			invalid={Boolean(fieldErrors.upstream)}
			class="font-mono"
		/>
		<p class="text-xs text-slate-500">
			普通服务在未填写 Caddyfile 配置时必填，默认生成 reverse_proxy 路由；@ 主页服务可留空以使用内置主页；支持 host:port、http(s)://host:port 或 unix//path
		</p>
		<FieldError message={fieldErrors.upstream} />
	</div>

	<div class="space-y-1.5">
		<label
			for="service-caddyfile"
			class="block text-sm font-medium text-slate-800 dark:text-slate-200"
		>
			Caddyfile 配置
		</label>
		<Textarea
			id="service-caddyfile"
			bind:value={form.caddyfile}
			placeholder={'handle /api/* {\n\treverse_proxy 127.0.0.1:8080\n}\nhandle {\n\tfile_server /srv/site\n}'}
			disabled={submitting}
			invalid={Boolean(fieldErrors.caddyfile)}
			maxlength={8192}
			rows={6}
			class="font-mono text-xs"
		/>
		<p class="text-xs text-slate-500">
			可选；填写后替代默认的 reverse_proxy upstream，作为该服务站点块内的 Caddyfile 指令（支持 handle、file_server、respond 等）；@ 主页服务留空则使用内置主页
		</p>
		<FieldError message={fieldErrors.caddyfile} />
	</div>

	<div class="space-y-1.5">
		<label
			for="service-description"
			class="block text-sm font-medium text-slate-800 dark:text-slate-200"
		>
			描述
		</label>
		<Textarea
			id="service-description"
			bind:value={form.description}
			placeholder="展示在 well-known 服务发现中的说明"
			disabled={submitting}
			invalid={Boolean(fieldErrors.description)}
			maxlength={2000}
			rows={3}
		/>
		<FieldError message={fieldErrors.description} />
	</div>

	<div class="flex flex-wrap items-center justify-between gap-4">
		<Switch bind:checked={form.enabled} label="启用该服务" disabled={submitting} />
		<div class="flex items-center gap-2">
			<Button variant="ghost" disabled={submitting} onclick={onCancel}>取消</Button>
			<Button variant="primary" type="submit" loading={submitting}>
				{editing ? '保存修改' : '添加服务'}
			</Button>
		</div>
	</div>
</form>
