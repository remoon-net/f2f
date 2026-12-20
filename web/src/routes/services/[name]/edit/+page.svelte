<script lang="ts">
	import { goto, invalidate } from '$app/navigation';
	import { HOME_SERVICE_NAME } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import ButtonLink from '#lib/components/ButtonLink.svelte';
	import Card from '#lib/components/Card.svelte';
	import ServiceForm from '#lib/components/ServiceForm.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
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
				修改服务信息、upstream 或 Caddyfile 配置后立即生成并热重载路由。
			</p>
		</div>
		<ButtonLink href="/services/">返回服务列表</ButtonLink>
	</header>

	{#if data.loadError}
		<Card>
			<div class="flex flex-col items-center gap-4 py-8 text-center">
				<p class="text-sm text-rose-600 dark:text-rose-300">{data.loadError}</p>
				<Button onclick={() => void invalidate('app:services')}>重试</Button>
			</div>
		</Card>
	{:else if data.service}
		{#key data.service.id}
			<Card
				title={`编辑服务 ${data.service.name === HOME_SERVICE_NAME ? '@' : data.service.name}`}
				description="修改服务信息、upstream 或 Caddyfile 配置后立即生效。"
			>
				<ServiceForm
					service={data.service}
					onSaved={() => void goto('/services/')}
					onCancel={() => void goto('/services/')}
				/>
			</Card>
		{/key}
	{/if}
</div>
