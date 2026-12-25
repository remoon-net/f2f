<script lang="ts">
	import { goto } from '$app/navigation';
	import '../app.css';
	import appIcon from '#lib/assets/icon.png';
	import { stripAdminTokenFromUrl } from '#lib/auth.js';
	import { i18n, htmlLang } from '#lib/i18n.svelte.js';
	import Toaster from '#lib/components/Toaster.svelte';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	const cleanURL = stripAdminTokenFromUrl();
	if (cleanURL !== null) {
		void goto(cleanURL, { replace: true, shallow: true });
	}

	$effect(() => {
		document.documentElement.lang = htmlLang(i18n.locale);
	});
</script>

<svelte:head>
	<link rel="icon" href={appIcon} />
</svelte:head>

{@render children()}
<Toaster />
