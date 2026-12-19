<script lang="ts">
	import '../app.css';
	import { browser } from '$app/env';
	import { onMount } from 'svelte';
	import favicon from '#lib/assets/favicon.svg';
	import { systemState } from '#lib/stores/system.svelte.ts';
	import { plantStore } from '#lib/stores/plant.svelte.ts';
	import TopBar from '#lib/components/TopBar.svelte';
	import DispatchModal from '#lib/components/DispatchModal.svelte';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	onMount(() => {
		if (!browser) return;
		systemState.initTheme();
		systemState.markPreloaderDone();
		const disconnect = plantStore.connect();

		const onScroll = () => {
			const max = Math.max(1, document.documentElement.scrollHeight - window.innerHeight);
			systemState.scrollProgress = Math.min(1, Math.max(0, window.scrollY / max));
		};
		window.addEventListener('scroll', onScroll, { passive: true });
		onScroll();

		return () => {
			window.removeEventListener('scroll', onScroll);
			disconnect();
		};
	});
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<TopBar />

<main class="relative z-10 min-h-screen">
	{@render children()}
</main>

<DispatchModal />
