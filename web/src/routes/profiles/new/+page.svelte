<script lang="ts">
	import { goto } from '$app/navigation';
	import ButtonLink from '#lib/components/ButtonLink.svelte';
	import Card from '#lib/components/Card.svelte';
	import ProfileForm from '#lib/components/ProfileForm.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<svelte:head>
	<title>添加策略方案 · we-local</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">we-local</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">添加策略方案</h1>
			<p class="text-sm text-slate-600 dark:text-slate-400">
				配置一套直连策略与可访问服务，供好友引用。
			</p>
		</div>
		<ButtonLink href="/profiles/">返回策略方案列表</ButtonLink>
	</header>

	<Card title="策略方案信息">
		<ProfileForm
			services={data.services}
			servicesError={data.servicesError}
			onSaved={() => void goto('/profiles/')}
			onCancel={() => void goto('/profiles/')}
		/>
	</Card>
</div>
