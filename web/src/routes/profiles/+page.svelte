<script lang="ts">
	import { invalidate } from '$app/navigation';
	import { deleteProfile, errorMessage } from '#lib/api.js';
	import { directPolicyLabel } from '#lib/directPolicy.js';
	import { notifications } from '#lib/notifications.svelte.js';
	import type { PolicyProfileRecord } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import ButtonLink from '#lib/components/ButtonLink.svelte';
	import Card from '#lib/components/Card.svelte';
	import ConfirmDialog from '#lib/components/ConfirmDialog.svelte';
	import EmptyState from '#lib/components/EmptyState.svelte';
	import { HOME_SERVICE_NAME } from '#lib/types.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const servicesByID = $derived(new Map(data.services.map((service) => [service.id, service])));

	function allowedServicesLabel(profile: PolicyProfileRecord): string {
		if (profile.allowed_services.length === 0) {
			return '无（禁止访问所有服务）';
		}
		if (data.servicesError) {
			return `${profile.allowed_services.length} 项服务`;
		}
		return profile.allowed_services
			.map((id) => {
				const service = servicesByID.get(id);
				if (!service) {
					return '未知服务';
				}
				return service.name === HOME_SERVICE_NAME ? '@' : service.name;
			})
			.join('、');
	}

	let deleteTarget = $state<PolicyProfileRecord | null>(null);
	let deleteDialogOpen = $state(false);
	let deleting = $state(false);

	const profiles = $derived(
		[...data.profiles].sort((a, b) => {
			if (a.is_default !== b.is_default) {
				return a.is_default ? -1 : 1;
			}
			return a.name.localeCompare(b.name);
		})
	);

	function askDelete(profile: PolicyProfileRecord) {
		deleteTarget = profile;
		deleteDialogOpen = true;
	}

	async function confirmDelete() {
		if (!deleteTarget || deleting) {
			return;
		}
		const target = deleteTarget;
		deleting = true;
		try {
			await deleteProfile(target.id);
			notifications.success(`已删除策略方案 ${target.name}`);
			deleteDialogOpen = false;
			deleteTarget = null;
			await invalidate('app:profiles');
		} catch (error) {
			notifications.error(errorMessage(error));
		} finally {
			deleting = false;
		}
	}
</script>

<svelte:head>
	<title>策略方案 · we-local</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">we-local</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">策略方案</h1>
			<p class="text-sm text-slate-600 dark:text-slate-400">
				管理直连策略与可访问服务；好友引用一个策略方案，未指定时使用默认策略方案。
			</p>
		</div>
		<ButtonLink variant="primary" href="/profiles/new/">添加策略方案</ButtonLink>
	</header>

	<div
		class="rounded-lg border border-brand-200 bg-brand-50 px-4 py-3 text-xs text-brand-800 dark:border-brand-500/25 dark:bg-brand-500/5 dark:text-brand-200/80"
	>
		默认策略方案不可删除；仍被好友引用的策略方案需先解除引用后才能删除。未选择任何服务的策略方案将禁止好友访问所有服务。
	</div>

	{#if data.profilesError}
		<Card>
			<div class="flex flex-col items-center gap-4 py-8 text-center">
				<p class="text-sm text-rose-600 dark:text-rose-300">{data.profilesError}</p>
				<Button onclick={() => void invalidate('app:profiles')}>重试</Button>
			</div>
		</Card>
	{:else}
		<Card title="策略方案列表" description={`共 ${profiles.length} 项策略方案`}>
			{#if profiles.length === 0}
				<EmptyState title="还没有策略方案" description="添加策略方案后即可在好友上选择使用。">
					{#snippet action()}
						<ButtonLink variant="primary" href="/profiles/new/">添加第一个策略方案</ButtonLink>
					{/snippet}
				</EmptyState>
			{:else}
				<ul class="space-y-3">
					{#each profiles as profile (profile.id)}
						<li
							class="rounded-lg border border-slate-200 bg-slate-50 p-4 dark:border-slate-800 dark:bg-slate-950/40"
						>
							<div class="flex flex-wrap items-start justify-between gap-4">
								<div class="min-w-0 space-y-1">
									<div class="flex flex-wrap items-center gap-2">
										<h3 class="font-mono text-sm font-semibold text-slate-900 dark:text-slate-100">
											{profile.name}
										</h3>
										{#if profile.is_default}
											<span
												class="rounded-full border border-violet-500/30 bg-violet-500/10 px-2 py-0.5 text-[11px] text-violet-700 dark:text-violet-300"
											>
												默认
											</span>
										{/if}
										<span
											class="rounded-full border border-slate-300 bg-slate-100 px-2 py-0.5 text-[11px] text-slate-600 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-400"
										>
											{directPolicyLabel(profile.direct_policy)}
										</span>
									</div>
									<p class="text-xs text-slate-500">
										直连策略：{directPolicyLabel(profile.direct_policy)}
									</p>
									<p class="text-xs text-slate-500">
										可访问服务：{allowedServicesLabel(profile)}
									</p>
								</div>
								<div class="flex flex-wrap items-center gap-2">
									<ButtonLink size="sm" href={`/profiles/${encodeURIComponent(profile.id)}/edit/`}>
										编辑
									</ButtonLink>
									<Button
										size="sm"
										variant="danger"
										disabled={profile.is_default}
										title={profile.is_default ? '默认策略方案不可删除' : undefined}
										onclick={() => askDelete(profile)}
									>
										删除
									</Button>
								</div>
							</div>
						</li>
					{/each}
				</ul>
			{/if}
		</Card>
	{/if}
</div>

<ConfirmDialog
	bind:open={deleteDialogOpen}
	title="删除策略方案"
	description={deleteTarget ? `确定删除策略方案 ${deleteTarget.name} 吗？` : ''}
	confirmLabel="删除"
	loading={deleting}
	onconfirm={() => void confirmDelete()}
	onclose={() => {
		if (!deleting) {
			deleteTarget = null;
		}
	}}
/>
