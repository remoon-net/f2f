<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import LoadingState from '#lib/components/LoadingState.svelte';

	onMount(() => {
		void goto('/', { replace: true });
	});
</script>

<svelte:head>
	<title>好友 · we-local</title>
</svelte:head>

<LoadingState label="正在前往好友列表…" />
