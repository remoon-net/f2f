<script lang="ts">
	import { onMount } from 'svelte';
	import {
		ApiError,
		createService,
		deleteService,
		errorMessage,
		listServices,
		reloadService,
		updateService
	} from '#lib/api.js';
	import { notifications } from '#lib/notifications.svelte.js';
	import { HOME_SERVICE_NAME, type ServiceRecord } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import Card from '#lib/components/Card.svelte';
	import ConfirmDialog from '#lib/components/ConfirmDialog.svelte';
	import EmptyState from '#lib/components/EmptyState.svelte';
	import FieldError from '#lib/components/FieldError.svelte';
	import Input from '#lib/components/Input.svelte';
	import LoadingState from '#lib/components/LoadingState.svelte';
	import Switch from '#lib/components/Switch.svelte';
	import Textarea from '#lib/components/Textarea.svelte';

	let services = $state<ServiceRecord[]>([]);
	let loading = $state(true);
	let loadError = $state<string | null>(null);
	let pending = $state<Record<string, boolean>>({});

	let showForm = $state(false);
	let editing = $state<ServiceRecord | null>(null);
	let submitting = $state(false);
	let formError = $state<string | null>(null);
	let fieldErrors = $state<Record<string, string>>({});
	let form = $state({
		name: '',
		title: '',
		description: '',
		upstream: '',
		enabled: true
	});

	let deleteTarget = $state<ServiceRecord | null>(null);
	let deleteDialogOpen = $state(false);
	let deleting = $state(false);

	function sortServices(items: ServiceRecord[]): ServiceRecord[] {
		return items.sort((a, b) => {
			if (a.name === HOME_SERVICE_NAME) return -1;
			if (b.name === HOME_SERVICE_NAME) return 1;
			return a.name.localeCompare(b.name);
		});
	}

	async function load(showSpinner = true) {
		if (showSpinner) {
			loading = true;
		}
		loadError = null;
		try {
			services = sortServices(await listServices());
		} catch (error) {
			loadError = errorMessage(error);
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void load();
	});

	function resetForm() {
		form = {
			name: '',
			title: '',
			description: '',
			upstream: '',
			enabled: true
		};
		fieldErrors = {};
		formError = null;
	}

	function openCreateForm() {
		editing = null;
		resetForm();
		showForm = true;
	}

	function openEditForm(service: ServiceRecord) {
		editing = service;
		form = {
			name: service.name,
			title: service.title,
			description: service.description,
			upstream: service.upstream,
			enabled: service.enabled
		};
		fieldErrors = {};
		formError = null;
		showForm = true;
	}

	function closeForm() {
		if (submitting) {
			return;
		}
		showForm = false;
		editing = null;
		resetForm();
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
			if (editing) {
				await updateService(editing.id, {
					title: form.title.trim(),
					description: form.description.trim(),
					upstream: form.upstream.trim(),
					enabled: form.enabled
				});
				notifications.success(`已更新服务 ${editing.name}`);
			} else {
				const created = await createService({
					name: form.name.trim(),
					title: form.title.trim(),
					description: form.description.trim(),
					upstream: form.upstream.trim(),
					enabled: form.enabled
				});
				notifications.success(`已添加服务 ${created.name}`);
			}
			showForm = false;
			editing = null;
			resetForm();
			await load(false);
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

	async function withPending(id: string, task: () => Promise<void>) {
		pending[id] = true;
		try {
			await task();
		} finally {
			delete pending[id];
		}
	}

	async function setEnabled(service: ServiceRecord, enabled: boolean) {
		await withPending(service.id, async () => {
			try {
				await updateService(service.id, { enabled });
				notifications.success(`已${enabled ? '启用' : '禁用'}服务 ${service.name}`);
				await load(false);
			} catch (error) {
				notifications.error(errorMessage(error));
				await load(false);
			}
		});
	}

	async function reload(service: ServiceRecord) {
		await withPending(service.id, async () => {
			try {
				await reloadService(service.id);
				notifications.success(`已重载路由配置（${service.name}）`);
				await load(false);
			} catch (error) {
				notifications.error(errorMessage(error));
			}
		});
	}

	function askDelete(service: ServiceRecord) {
		deleteTarget = service;
		deleteDialogOpen = true;
	}

	async function confirmDelete() {
		if (!deleteTarget || deleting) {
			return;
		}
		const target = deleteTarget;
		deleting = true;
		try {
			await deleteService(target.id);
			notifications.success(`已删除服务 ${target.name === HOME_SERVICE_NAME ? '@' : target.name}`);
			deleteDialogOpen = false;
			deleteTarget = null;
			await load(false);
		} catch (error) {
			notifications.error(errorMessage(error));
		} finally {
			deleting = false;
		}
	}

	function serviceURL(service: Pick<ServiceRecord, 'name'>): string {
		const host = service.name === HOME_SERVICE_NAME ? 'well.localhost' : `${service.name}.well-net.localhost`;
		const port = typeof window === 'undefined' ? '7799' : window.location.port;
		return `http://${host}${port ? `:${port}` : ''}/`;
	}
</script>

<svelte:head>
	<title>服务 · well-net</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">well-net</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">服务</h1>
			<p class="text-sm text-slate-600 dark:text-slate-400">
				配置对外暴露的本机服务与主页反代，变更后自动热重载 Caddy 路由。
			</p>
		</div>
		<Button variant="primary" onclick={openCreateForm}>添加服务</Button>
	</header>

	<div
		class="rounded-lg border border-brand-200 bg-brand-50 px-4 py-3 text-xs text-brand-800 dark:border-brand-500/25 dark:bg-brand-500/5 dark:text-brand-200/80"
	>
		特殊服务名 <code class="rounded bg-brand-500/10 px-1 font-mono">@</code> 表示主页服务，会将
		<code class="rounded bg-brand-500/10 px-1 font-mono">well.localhost</code>
		反代到该 upstream；well-known 仍由内置处理。
	</div>

	{#if showForm}
		<Card
			title={editing ? `编辑服务 ${editing.name}` : '添加服务'}
			description={editing ? '修改服务信息或 upstream 后立即生效。' : '填写本机服务信息，保存后生成对应 host 路由。'}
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
							for="service-name"
							class="block text-sm font-medium text-slate-800 dark:text-slate-200"
						>
							服务名 <span class="text-rose-600 dark:text-rose-400">*</span>
						</label>
						<Input
							id="service-name"
							bind:value={form.name}
							placeholder="blog 或 @"
							disabled={submitting || Boolean(editing)}
							invalid={Boolean(fieldErrors.name)}
							maxlength={32}
						/>
						<p class="text-xs text-slate-500">
							小写字母、数字或 -（1-32），或 @ 表示主页服务；创建后不可修改
						</p>
						<FieldError message={fieldErrors.name} />
					</div>

					<div class="space-y-1.5">
						<label
							for="service-title"
							class="block text-sm font-medium text-slate-800 dark:text-slate-200"
							>标题</label
						>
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
					<label
						for="service-upstream"
						class="block text-sm font-medium text-slate-800 dark:text-slate-200"
					>
						Upstream <span class="text-rose-600 dark:text-rose-400">*</span>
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
						支持 host:port、http(s)://host:port 或 unix//path
					</p>
					<FieldError message={fieldErrors.upstream} />
				</div>

				<div class="space-y-1.5">
					<label
						for="service-description"
						class="block text-sm font-medium text-slate-800 dark:text-slate-200"
						>描述</label
					>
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
						<Button variant="ghost" disabled={submitting} onclick={closeForm}>取消</Button>
						<Button variant="primary" type="submit" loading={submitting}>
							{editing ? '保存修改' : '添加服务'}
						</Button>
					</div>
				</div>
			</form>
		</Card>
	{/if}

	{#if loading}
		<Card>
			<LoadingState label="正在加载服务列表…" />
		</Card>
	{:else if loadError}
		<Card>
			<div class="flex flex-col items-center gap-4 py-8 text-center">
				<p class="text-sm text-rose-600 dark:text-rose-300">{loadError}</p>
				<Button onclick={() => void load()}>重试</Button>
			</div>
		</Card>
	{:else}
		<Card title="服务列表" description={`共 ${services.length} 项服务`}>
			{#if services.length === 0}
				<EmptyState title="还没有暴露服务" description="添加本机服务后即可通过子域名访问，或使用 @ 配置主页反代。">
					{#snippet action()}
						<Button variant="primary" onclick={openCreateForm}>添加第一个服务</Button>
					{/snippet}
				</EmptyState>
			{:else}
				<ul class="space-y-3">
					{#each services as service (service.id)}
						<li
							class="rounded-lg border border-slate-200 bg-slate-50 p-4 dark:border-slate-800 dark:bg-slate-950/40"
						>
							<div class="flex flex-wrap items-start justify-between gap-4">
								<div class="min-w-0 space-y-1">
									<div class="flex flex-wrap items-center gap-2">
										<h3 class="font-mono text-sm font-semibold text-slate-900 dark:text-slate-100">
											{service.name === HOME_SERVICE_NAME ? '@' : service.name}
										</h3>
										{#if service.name === HOME_SERVICE_NAME}
											<span
												class="rounded-full border border-violet-500/30 bg-violet-500/10 px-2 py-0.5 text-[11px] text-violet-700 dark:text-violet-300"
											>
												主页服务
											</span>
										{/if}
										<span
											class="rounded-full border px-2 py-0.5 text-[11px] {service.enabled
												? 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300'
												: 'border-slate-300 bg-slate-100 text-slate-600 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-400'}"
										>
											{service.enabled ? '已启用' : '已禁用'}
										</span>
									</div>
									{#if service.title}
										<p class="text-sm text-slate-800 dark:text-slate-200">{service.title}</p>
									{/if}
									{#if service.description}
										<p class="text-sm text-slate-600 dark:text-slate-400">{service.description}</p>
									{/if}
								</div>
								<div class="flex flex-wrap items-center gap-2">
									<Switch
										checked={service.enabled}
										ariaLabel={`启用服务 ${service.name}`}
										disabled={Boolean(pending[service.id])}
										onchange={(next) => void setEnabled(service, next)}
									/>
									<Button
										size="sm"
										disabled={Boolean(pending[service.id])}
										onclick={() => openEditForm(service)}
									>
										编辑
									</Button>
									<Button
										size="sm"
										disabled={Boolean(pending[service.id])}
										title="重新生成并热重载 Caddy 路由"
										onclick={() => void reload(service)}
									>
										重载
									</Button>
									<Button
										size="sm"
										variant="danger"
										disabled={Boolean(pending[service.id])}
										onclick={() => askDelete(service)}
									>
										删除
									</Button>
								</div>
							</div>

							<dl class="mt-4 grid gap-3 text-xs sm:grid-cols-2">
								<div class="space-y-1">
									<dt class="text-slate-500">Upstream</dt>
									<dd class="break-all font-mono text-slate-700 dark:text-slate-300">
										{service.upstream}
									</dd>
								</div>
								<div class="space-y-1">
									<dt class="text-slate-500">访问地址</dt>
									<dd class="break-all">
										<a
											href={serviceURL(service)}
											target="_blank"
											rel="noreferrer"
											class="font-mono text-brand-700 underline-offset-2 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 dark:text-brand-300"
										>
											{serviceURL(service)}
										</a>
									</dd>
								</div>
							</dl>
						</li>
					{/each}
				</ul>
			{/if}
		</Card>
	{/if}
</div>

<ConfirmDialog
	bind:open={deleteDialogOpen}
	title="删除服务"
	description={deleteTarget
		? `确定删除服务 ${deleteTarget.name === HOME_SERVICE_NAME ? '@' : deleteTarget.name} 吗？对应访问地址会立即失效。`
		: ''}
	confirmLabel="删除"
	loading={deleting}
	onconfirm={() => void confirmDelete()}
	onclose={() => {
		if (!deleting) {
			deleteTarget = null;
		}
	}}
/>
