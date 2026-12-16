<script lang="ts">
	import './layout.css';
	import  sponsorsData from '$lib/data/sponsors.json';
	import { Moon, Sun, Bug, BugOff } from '@lucide/svelte';
	import { onMount } from 'svelte';
	import { theme } from '$lib/stores/theme.svelte';
	import { mode } from '$lib/stores/mode.svelte';
	import Sidebar from '$lib/components/Sidebar.svelte';

	let { children } = $props();
	export const ssr = false;
	export const prerender = true;
	
	onMount(() => {
		theme.init();
	});

	interface Sponsor {
		name: string;
		logoUrl: string;
		url: string;
	}

	const sponsors: Sponsor[] = $state(sponsorsData);
	const hasSponsors = $derived(sponsors && sponsors.length > 0);
	
</script>

<svelte:head><link rel="icon" href="/favicon.png" type="image/png" /></svelte:head>
<!--
	画面全体を覆うラッパを定義
-->
<div class="flex h-screen w-screen overflow-hidden bg-canvas text-main font-sans transition-colors duration-200">
	<!-- Left Side-bar area -->
	<Sidebar />

	<!-- Right Main area -->
	<div class="flex flex-1 flex-col">
		<header class="flex h-15 items-center justify-between border-b border-line bg-surface transition-colors duration-200 px-6">
			<div class="order-first grow items-center gap-4">
				<h1 class="text-lg font-medium text-main transition-colors">Monitoring</h1>
			</div>
			<div class="flex-none order-last items-center gap-4">
				<button
					onclick={() => mode.toggle()}
					class="flex h-10 w-10 items-center justify-center rounded-full text-main transition-colors hover:bt-neutral-100 hover:text-hover"
					aria-label="Toggle Dark Mode"
				>
					{#if mode.isDebugMode}
						<BugOff size={20} />
					{:else}
						<Bug size={20} />
					{/if}
				</button>
			</div>
			<div class="flex-none order-last items-center gap-4">
				<button
					onclick={() => theme.toggle()}
					class="flex h-10 w-10 items-center justify-center rounded-full text-main transition-colors hover:bt-neutral-100 hover:text-hover"
					aria-label="Toggle Dark Mode"
				>
					{#if theme.isDark}
						<Sun size={20} />
					{:else}
						<Moon size={20} />
					{/if}
				</button>
			</div>

			<!-- WebSocket connection status -->

		</header>
		<!-- Contents area -->
		<main class="relative flex-1 w-full h-full bg-canvas overflow-hidden">
			{@render children()}
		</main>
		{#if hasSponsors}
			<footer class="flex h-14 shrink-0 items-center justify-center gap-6 border-t border-line bg-surface transition-colors duration-200 px-6">
				<div class="flex items-center gap-16">
					{#each sponsors as sponsor}
						<a href={sponsor.url} target="_blank" rel="noopener noreferrer" class="transition-opacity hover:opacity-70">
							<img src={sponsor.logoUrl} alt={sponsor.name} class="h-8 w-auto object-contain" />
						</a>
					{/each}
				</div>
			</footer>
		{/if}
	</div>
</div>
