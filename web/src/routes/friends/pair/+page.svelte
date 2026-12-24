<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { t } from '#lib/i18n.svelte.js';
	import LoadingState from '#lib/components/LoadingState.svelte';

	onMount(() => {
		void goto('/friends/pair/invite/', { replace: true });
	});
</script>

<LoadingState label={t('pair.redirectLoading')} />
