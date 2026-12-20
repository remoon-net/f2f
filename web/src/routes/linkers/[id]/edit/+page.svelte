<script lang="ts">
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { errorMessage, listLinkers } from '#lib/api.js';
	import type { LinkerRecord } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import ButtonLink from '#lib/components/ButtonLink.svelte';
	import Card from '#lib/components/Card.svelte';
	import LinkerForm from '#lib/components/LinkerForm.svelte';
	import LoadingState from '#lib/components/LoadingState.svelte';

	const linkerId = $derived(page.params.id ?? '');

	let linker = $state<LinkerRecord | null>(null);
	let loading = $state(true);
	let loadError = $state<string | null>(null);
	let loadedId = '';

	$effect(() => {
		const next = linkerId;
		if (next && next !== loadedId) {
			loadedId = next;
			void load(next);
		}
	});

	async function load(id: string) {
		loading = true;
		loadError = null;
		linker = null;
		try {
			const linkers = await listLinkers();
			const found = linkers.find((item) => item.id === id) ?? null;
			if (!found) {
				loadError = 'Linker 不存在';
				return;
			}
			linker = found;
		} catch (error) {
			loadError = errorMessage(error);
		} finally {
			loading = false;
		}
	}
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

	{#if loading}
		<Card>
			<LoadingState label="正在加载 Linker 信息…" />
		</Card>
	{:else if loadError}
		<Card>
			<div class="flex flex-col items-center gap-4 py-8 text-center">
				<p class="text-sm text-rose-600 dark:text-rose-300">{loadError}</p>
				<Button onclick={() => void load(linkerId)}>重试</Button>
			</div>
		</Card>
	{:else if linker}
		{#key linker.id}
			<Card
				title={`编辑 Linker ${linker.name || linker.linker}`}
				description="修改后立即生效。"
			>
				<LinkerForm
					{linker}
					onSaved={() => void goto('/linkers/')}
					onCancel={() => void goto('/linkers/')}
				/>
			</Card>
		{/key}
	{/if}
</div>
