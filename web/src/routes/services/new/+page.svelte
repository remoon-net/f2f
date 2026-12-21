<script lang="ts">
	import { goto } from '$app/navigation';
	import ButtonLink from '#lib/components/ButtonLink.svelte';
	import Card from '#lib/components/Card.svelte';
	import ServiceForm from '#lib/components/ServiceForm.svelte';
</script>

<svelte:head>
	<title>添加服务 · we-local</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">we-local</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">添加服务</h1>
			<p class="text-sm text-slate-600 dark:text-slate-400">
				填写本机服务信息，保存后生成对应 host 路由。
			</p>
		</div>
		<ButtonLink href="/services/">返回服务列表</ButtonLink>
	</header>

	<Card title="服务信息" description="服务名创建后不可修改；@ 表示主页服务，可留空配置使用内置主页。">
		<ServiceForm
			onSaved={() => void goto('/services/')}
			onCancel={() => void goto('/services/')}
		/>
	</Card>
</div>
