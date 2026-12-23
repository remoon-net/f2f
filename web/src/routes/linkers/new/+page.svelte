<script lang="ts">
	import { goto } from '$app/navigation';
	import ButtonLink from '#lib/components/ButtonLink.svelte';
	import Card from '#lib/components/Card.svelte';
	import LinkerForm from '#lib/components/LinkerForm.svelte';
</script>

<svelte:head>
	<title>添加 Linker · we-local</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">we-local</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">添加 Linker</h1>
			<p class="text-sm text-slate-600 dark:text-slate-400">
				配置设备入站 linker 地址，保存后立即同步到隧道节点。
			</p>
		</div>
		<ButtonLink href="/linkers/">返回连接器列表</ButtonLink>
	</header>

	<Card
		title="Linker 信息"
		description="Linker URL 必填，支持 ws://、wss://、http://、https:// 或 ssh://user:pass@sshd.host:22/80/127.0.0.1 反向 SSH 隧道。"
	>
		<LinkerForm
			onSaved={() => void goto('/linkers/')}
			onCancel={() => void goto('/linkers/')}
		/>
	</Card>
</div>
