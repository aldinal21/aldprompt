<script lang="ts">
	import type { PageData } from './$types';
	import Sidebar from '$lib/components/Sidebar.svelte';
	import ToastContainer from '$lib/components/ToastContainer.svelte';
	import { initTheme } from '$lib/themeStore';
	import { onMount } from 'svelte';
	import './layout.css';

	let { children } = $props();

	onMount(() => {
		initTheme();
	});
</script>

<div class="flex h-screen overflow-hidden bg-slate-50 dark:bg-slate-950 text-slate-800 dark:text-slate-100 transition-colors duration-200">
	<Sidebar />

	<div class="flex-1 flex flex-col h-full overflow-hidden">
		<main class="flex-1 overflow-auto p-8 bg-slate-50 dark:bg-slate-950 transition-colors">
			{@render children()}
		</main>
	</div>
</div>

<ToastContainer />
