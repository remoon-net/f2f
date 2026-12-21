<script lang="ts">
	import { invalidate } from '$app/navigation';
	import {
		deleteService,
		errorMessage,
		reloadService,
		updateService
	} from '#lib/api.js';
	import { notifications } from '#lib/notifications.svelte.js';
	import { HOME_SERVICE_NAME, type ServiceRecord } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import ButtonLink from '#lib/components/ButtonLink.svelte';
	import Card from '#lib/components/Card.svelte';
	import ConfirmDialog from '#lib/components/ConfirmDialog.svelte';
	import EmptyState from '#lib/components/EmptyState.svelte';
	import Switch from '#lib/components/Switch.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let pending = $state<Record<string, boolean>>({});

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

	const services = $derived(sortServices([...data.services]));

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
			} catch (error) {
				notifications.error(errorMessage(error));
			} finally {
				await invalidate('app:services');
			}
		});
	}

	async function reload(service: ServiceRecord) {
		await withPending(service.id, async () => {
			try {
				await reloadService(service.id);
				notifications.success(`已重载路由配置（${service.name}）`);
				await invalidate('app:services');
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
			await invalidate('app:services');
		} catch (error) {
			notifications.error(errorMessage(error));
		} finally {
			deleting = false;
		}
	}

	function serviceURL(service: Pick<ServiceRecord, 'name'>): string {
		const host = service.name === HOME_SERVICE_NAME ? 'we.localhost' : `${service.name}.we-net.localhost`;
		const port = typeof window === 'undefined' ? '7799' : window.location.port;
		return `http://${host}${port ? `:${port}` : ''}/`;
	}
</script>

<svelte:head>
	<title>服务 · we-local</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">we-local</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">服务</h1>
			<p class="text-sm text-slate-600 dark:text-slate-400">
				配置对外暴露的本机服务与主页反代，变更后自动热重载 Caddy 路由；好友访问权限由策略方案控制。
			</p>
		</div>
		<ButtonLink variant="primary" href="/services/new/">添加服务</ButtonLink>
	</header>

	<div
		class="rounded-lg border border-brand-200 bg-brand-50 px-4 py-3 text-xs text-brand-800 dark:border-brand-500/25 dark:bg-brand-500/5 dark:text-brand-200/80"
	>
		特殊服务名 <code class="rounded bg-brand-500/10 px-1 font-mono">@</code> 表示主页服务：可留空使用内置主页，或将
		<code class="rounded bg-brand-500/10 px-1 font-mono">we.localhost</code>
		反代到该 upstream / 执行其 Caddyfile 配置；well-known 仍由内置处理。好友可访问的服务由策略方案的「允许访问的服务」控制。
	</div>

	{#if data.servicesError}
		<Card>
			<div class="flex flex-col items-center gap-4 py-8 text-center">
				<p class="text-sm text-rose-600 dark:text-rose-300">{data.servicesError}</p>
				<Button onclick={() => void invalidate('app:services')}>重试</Button>
			</div>
		</Card>
	{:else}
		<Card title="服务列表" description={`共 ${services.length} 项服务`}>
			{#if services.length === 0}
				<EmptyState title="还没有暴露服务" description="添加本机服务后即可通过子域名访问，或使用 @ 配置主页反代。">
					{#snippet action()}
						<ButtonLink variant="primary" href="/services/new/">添加第一个服务</ButtonLink>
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
									<ButtonLink
										size="sm"
										href={`/services/${encodeURIComponent(service.name)}/edit/`}
									>
										编辑
									</ButtonLink>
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
										{#if service.upstream}
											{service.upstream}
										{:else}
											<span class="font-sans text-slate-500">未填写（使用 Caddyfile 配置）</span>
										{/if}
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
								{#if service.caddyfile}
									<div class="space-y-1 sm:col-span-2">
										<dt class="text-slate-500">Caddyfile 配置</dt>
										<dd>
											<pre
												class="overflow-x-auto whitespace-pre-wrap break-words rounded-md border border-slate-200 bg-white p-2 font-mono text-slate-700 dark:border-slate-800 dark:bg-slate-950/60 dark:text-slate-300">{service.caddyfile}</pre>
										</dd>
									</div>
								{/if}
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
