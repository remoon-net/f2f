<script lang="ts">
	import { goto, invalidate } from '$app/navigation';
	import Button from '#lib/components/Button.svelte';
	import ButtonLink from '#lib/components/ButtonLink.svelte';
	import Card from '#lib/components/Card.svelte';
	import LinkerForm from '#lib/components/LinkerForm.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<svelte:head>
	<title>编辑 Linker · we-local</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">we-local</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">编辑 Linker</h1>
			<p class="text-sm text-slate-600 dark:text-slate-400">
				修改 Linker 地址或状态后立即同步到隧道节点。
			</p>
		</div>
		<ButtonLink href="/linkers/">返回连接器列表</ButtonLink>
	</header>

	{#if data.loadError}
		<Card>
			<div class="flex flex-col items-center gap-4 py-8 text-center">
				<p class="text-sm text-rose-600 dark:text-rose-300">{data.loadError}</p>
				<Button onclick={() => void invalidate('app:linkers')}>重试</Button>
			</div>
		</Card>
	{:else if data.linker}
		{#key data.linker.id}
			<Card
				title={`编辑 Linker ${data.linker.name || data.linker.linker}`}
				description="修改后立即生效。"
			>
				<LinkerForm
					linker={data.linker}
					onSaved={() => void goto('/linkers/')}
					onCancel={() => void goto('/linkers/')}
				/>
			</Card>
		{/key}
	{/if}
</div>
