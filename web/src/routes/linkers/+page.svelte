<script lang="ts">
	import { invalidate } from '$app/navigation';
	import {
		deleteLinker,
		errorMessage,
		runLinkerAction,
		updateLinker,
		updateSettingValue
	} from '#lib/api.js';
	import { notifications } from '#lib/notifications.svelte.js';
	import type { LinkerRecord } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import ButtonLink from '#lib/components/ButtonLink.svelte';
	import Card from '#lib/components/Card.svelte';
	import ConfirmDialog from '#lib/components/ConfirmDialog.svelte';
	import EmptyState from '#lib/components/EmptyState.svelte';
	import Switch from '#lib/components/Switch.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let pending = $state<Record<string, boolean>>({});

	let localListenPending = $state(false);
	let deleteTarget = $state<LinkerRecord | null>(null);
	let deleteDialogOpen = $state(false);
	let deleting = $state(false);

	const linkers = $derived(data.linkers);
	const localListen = $derived(data.settings?.localListen ?? false);
	const localListenRecord = $derived(data.settings?.rows.local_listen ?? null);

	async function setLocalListen(enabled: boolean) {
		if (localListenPending || !localListenRecord) {
			return;
		}
		localListenPending = true;
		try {
			await updateSettingValue(localListenRecord.id, enabled);
			notifications.success(enabled ? '已开启本地监听' : '已关闭本地监听');
			await invalidate('app:linkers');
			await invalidate('app:settings');
		} catch (error) {
			notifications.error(errorMessage(error));
		} finally {
			localListenPending = false;
		}
	}

	function linkerLabel(linker: LinkerRecord): string {
		return linker.name || linker.linker;
	}

	function statusLabel(linker: LinkerRecord): string {
		if (linker.disabled) {
			return '已禁用';
		}
		switch (linker.status) {
			case 'connecting':
				return '连接中';
			case 'connected':
				return '已连接';
			case 'stopped':
				return '已停止';
			case 'error':
				return '连接失败';
			case 'disabled':
				return '已禁用';
			default:
				return '未连接';
		}
	}

	function statusClass(linker: LinkerRecord): string {
		if (linker.disabled || linker.status === 'disabled') {
			return 'border-slate-300 bg-slate-100 text-slate-600 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-400';
		}
		switch (linker.status) {
			case 'connecting':
				return 'border-brand-500/30 bg-brand-500/10 text-brand-700 dark:text-brand-300';
			case 'connected':
				return 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300';
			case 'stopped':
				return 'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-300';
			case 'error':
				return 'border-rose-500/30 bg-rose-500/10 text-rose-700 dark:text-rose-300';
			default:
				return 'border-slate-300 bg-slate-100 text-slate-600 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-400';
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

	async function setEnabled(linker: LinkerRecord, enabled: boolean) {
		await withPending(linker.id, async () => {
			try {
				await updateLinker(linker.id, { disabled: !enabled });
				notifications.success(`已${enabled ? '启用' : '禁用'} Linker ${linkerLabel(linker)}`);
			} catch (error) {
				notifications.error(errorMessage(error));
			} finally {
				await invalidate('app:linkers');
			}
		});
	}

	async function runAction(linker: LinkerRecord, action: 'reconnect' | 'disconnect') {
		await withPending(linker.id, async () => {
			try {
				await runLinkerAction(linker.id, action);
				notifications.success(
					action === 'reconnect'
						? `已触发 ${linkerLabel(linker)} 重连`
						: `已断开 ${linkerLabel(linker)} 连接`
				);
				await invalidate('app:linkers');
			} catch (error) {
				notifications.error(errorMessage(error));
			}
		});
	}

	function askDelete(linker: LinkerRecord) {
		deleteTarget = linker;
		deleteDialogOpen = true;
	}

	async function confirmDelete() {
		if (!deleteTarget || deleting) {
			return;
		}
		const target = deleteTarget;
		deleting = true;
		try {
			await deleteLinker(target.id);
			notifications.success(`已删除 Linker ${linkerLabel(target)}`);
			deleteDialogOpen = false;
			deleteTarget = null;
			await invalidate('app:linkers');
		} catch (error) {
			notifications.error(errorMessage(error));
		} finally {
			deleting = false;
		}
	}
</script>

<svelte:head>
	<title>连接器 · we-local</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">we-local</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">连接器</h1>
			<p class="text-sm text-slate-600 dark:text-slate-400">
				管理设备入站 linker，好友通过它们连接本机；启用且填写 whip 的 linker 可用于生成配对邀请。
			</p>
		</div>
		<ButtonLink variant="primary" href="/linkers/new/">添加 Linker</ButtonLink>
	</header>

	{#if data.linkersError}
		<Card>
			<div class="flex flex-col items-center gap-4 py-8 text-center">
				<p class="text-sm text-rose-600 dark:text-rose-300">{data.linkersError}</p>
				<Button onclick={() => void invalidate('app:linkers')}>重试</Button>
			</div>
		</Card>
	{:else}
		<Card
			title="本地监听"
			description="开启后其他节点可直接连接本机 whip 地址，无需 salt linker；默认关闭。"
		>
			{#if data.settingsError}
				<p class="text-sm text-rose-600 dark:text-rose-300">{data.settingsError}</p>
			{:else}
				<div class="flex flex-wrap items-center justify-between gap-4">
					<p class="text-sm text-slate-600 dark:text-slate-400">
						{localListen ? '已开启，其他节点可通过本机 whip 地址直连。' : '已关闭，其他节点无法通过本机 whip 地址直连。'}
					</p>
					<Switch
						checked={localListen}
						label="开启本地监听"
						disabled={localListenPending || !localListenRecord}
						onchange={(next) => void setLocalListen(next)}
					/>
				</div>
				<p class="mt-3 text-xs text-slate-500">
					示例：<code class="break-all font-mono text-slate-700 dark:text-slate-300"
						>ws://0.0.0.0:7799/api/salt/whip/local</code
					>
					（其他节点连接时把 0.0.0.0 换为可访问的 IP 或域名，端口以实际监听端口为准）
				</p>
			{/if}
		</Card>

		<Card title="Linker 列表" description={`共 ${linkers.length} 个 Linker`}>
			{#if linkers.length === 0}
				<EmptyState title="还没有 Linker" description="添加设备入站 linker 后，好友才能通过隧道连接本机并互访服务。">
					{#snippet action()}
						<ButtonLink variant="primary" href="/linkers/new/">添加第一个 Linker</ButtonLink>
					{/snippet}
				</EmptyState>
			{:else}
				<ul class="space-y-3">
					{#each linkers as linker (linker.id)}
						<li
							class="rounded-lg border border-slate-200 bg-slate-50 p-4 dark:border-slate-800 dark:bg-slate-950/40"
						>
							<div class="flex flex-wrap items-start justify-between gap-4">
								<div class="min-w-0 space-y-1">
									<div class="flex flex-wrap items-center gap-2">
										<h3 class="break-all font-mono text-sm font-semibold text-slate-900 dark:text-slate-100">
											{linker.name || linker.linker}
										</h3>
										<span
											class="rounded-full border px-2 py-0.5 text-[11px] {statusClass(linker)}"
										>
											{statusLabel(linker)}
										</span>
									</div>
									{#if linker.name}
										<p class="break-all font-mono text-xs text-slate-600 dark:text-slate-400">
											{linker.linker}
										</p>
									{/if}
								</div>
								<div class="flex flex-wrap items-center gap-2">
									<Switch
										checked={!linker.disabled}
										ariaLabel={`启用 Linker ${linkerLabel(linker)}`}
										disabled={Boolean(pending[linker.id])}
										onchange={(next) => void setEnabled(linker, next)}
									/>
									<Button
										size="sm"
										disabled={Boolean(pending[linker.id])}
										onclick={() => void runAction(linker, 'reconnect')}
									>
										重连
									</Button>
									<Button
										size="sm"
										disabled={Boolean(pending[linker.id])}
										onclick={() => void runAction(linker, 'disconnect')}
									>
										断开
									</Button>
									<ButtonLink size="sm" href={`/linkers/${encodeURIComponent(linker.id)}/edit/`}>
										编辑
									</ButtonLink>
									<Button
										size="sm"
										variant="danger"
										disabled={Boolean(pending[linker.id])}
										onclick={() => askDelete(linker)}
									>
										删除
									</Button>
								</div>
							</div>

							<dl class="mt-4 grid gap-3 text-xs">
								<div class="space-y-1">
									<dt class="text-slate-500">Whip URL</dt>
									<dd class="break-all font-mono text-slate-700 dark:text-slate-300">
										{#if linker.whip}
											<a
												href={linker.whip}
												target="_blank"
												rel="noreferrer"
												class="font-mono text-brand-700 underline-offset-2 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 dark:text-brand-300"
											>
												{linker.whip}
											</a>
										{:else}
											<span class="font-sans text-slate-500">未配置</span>
										{/if}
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
	title="删除 Linker"
	description={deleteTarget
		? `确定删除 Linker ${linkerLabel(deleteTarget)} 吗？删除后对应连接会断开，且不可恢复。`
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
