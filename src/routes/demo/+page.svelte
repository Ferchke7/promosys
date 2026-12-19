<script lang="ts">
	import { page } from '$app/state';
	import PromsysLiveWorkbench from '#lib/components/PromsysLiveWorkbench.svelte';

	const initialTab = $derived(page.url.searchParams.get('tab') ?? 'executive');
</script>

<svelte:head>
	<title>PROMSYS Enterprise OS // Рабочий пульт управления заводом (MES, APS, WMS, SCADA, ТОиР на Go)</title>
</svelte:head>

<PromsysLiveWorkbench fullScreen {initialTab} />
