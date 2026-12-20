<script lang="ts">
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { errorMessage, listServices } from '#lib/api.js';
	import { HOME_SERVICE_NAME, type ServiceRecord } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import ButtonLink from '#lib/components/ButtonLink.svelte';
	import Card from '#lib/components/Card.svelte';
	import LoadingState from '#lib/components/LoadingState.svelte';
	import ServiceForm from '#lib/components/ServiceForm.svelte';

	const serviceName = $derived(page.params.name ?? '');

	let service = $state<ServiceRecord | null>(null);
	let loading = $state(true);
	let loadError = $state<string | null>(null);
	let loadedName = '';

	$effect(() => {
		const next = serviceName;
		if (next && next !== loadedName) {
			loadedName = next;
			void load(next);
		}
	});

	async function load(name: string) {
		loading = true;
		loadError = null;
		service = null;
		try {
			const services = await listServices();
			const found = services.find((item) => item.name === name) ?? null;
			if (!found) {
				loadError = `服务 ${name === HOME_SERVICE_NAME ? '@' : name} 不存在`;
				return;
			}
			service = found;
		} catch (error) {
			loadError = errorMessage(error);
		} finally {
			loading = false;
		}
	}
</script>

<svelte:head>
	<title>编辑服务 · we-local</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">we-local</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">编辑服务</h1>
			<p class="text-sm text-slate-600 dark:text-slate-400">
				修改服务信息或 upstream 后立即生成并热重载路由。
			</p>
		</div>
		<ButtonLink href="/services/">返回服务列表</ButtonLink>
	</header>

	{#if loading}
		<Card>
			<LoadingState label="正在加载服务信息…" />
		</Card>
	{:else if loadError}
		<Card>
			<div class="flex flex-col items-center gap-4 py-8 text-center">
				<p class="text-sm text-rose-600 dark:text-rose-300">{loadError}</p>
				<Button onclick={() => void load(serviceName)}>重试</Button>
			</div>
		</Card>
	{:else if service}
		{#key service.id}
			<Card
				title={`编辑服务 ${service.name === HOME_SERVICE_NAME ? '@' : service.name}`}
				description="修改服务信息或 upstream 后立即生效。"
			>
				<ServiceForm
					{service}
					onSaved={() => void goto('/services/')}
					onCancel={() => void goto('/services/')}
				/>
			</Card>
		{/key}
	{/if}
</div>
