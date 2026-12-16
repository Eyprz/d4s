<script>
	import { theme } from '$lib/stores/theme.svelte';
	import { ChartNetwork, Settings, ChevronRight, ChevronLeft, Info, X } from '@lucide/svelte';
	import { fade } from 'svelte/transition';
	let isOpen = $state(false);

	let showInfo = $state(false);

	const items = [
		{ name: 'SFC Topology Map', icon: ChartNetwork, href: '/' },
		{ name: 'SFC Operation Mode', icon: Settings, href: '/operation_mode' }
	];

	const infoImages = [];
</script>

<aside class="flex flex-col border-r border-line bg-surface transition-all duration-300 ease-in-out overflow-hidden {isOpen ? 'w-52' : 'w-16'}">
<!-- logo area -->
	<div class="relative h-15 w-full border-b border-line transition-colors duration-200 overflow-hidden">
		<div class="absolute inset-y-0 left-5 flex items-center transition-opacity duration-400 ease-in-out {isOpen ? 'opacity-100 delay-150' : 'opacity-0 pointer-events-none'}">
			<h2 class="text-lg font-semibold tracking-wide text-blue-500 dark:text-blue-400 whitespace-nowrap">
				DASH-4-SFC
			</h2>
		</div>
		<div class="absolute inset-0 flex items-center justify-center transition-opacity duration-400 ease-in-out {!isOpen ? 'opacity-100 delay-150' : 'opacity-0 pointer-events-none'}">
			<h3 class="text-lg font-semibold tracking-wide text-blue-500 dark:text-blue-400">
				D4S
			</h3>
		</div>
	</div>
	<nav class="flex-1 py-2 p-2">
		<ul class="space-y-1">
			{#each items as item}
				<li>
					<a href={item.href} class="flex item-center rounded-lg p-2 px-3 py-3 text-sm text-main transition-colors duration-200 hover:bg-neutral-700 hover:text-white">
						<div class="flex items-center justify-center">
							<svelte:component this={item.icon} size={16} />
						</div>
						<div class="transition-all duration-400 ease-in-out {isOpen ? 'max-w-[200px] ml-3' : 'max-w-o ml-0'}">
							<span class="block whitespace-nowrap transition-opacity duration-300 ease-in-out {isOpen ? 'opacity-100 delay-150' : 'opacity-0 pointer-events-none'}">{item.name}</span>
						</div>
					</a>
				</li>
			{/each}
		</ul>
		{#if infoImages.length > 0}
			<ul class="space-y-1 border-t border-line/30 pt-2">
				<li>
					<button
						onclick={() => showInfo = true}
						class="flex w-full items-center rounded-lg p-2 px-3 py-3 text-sm text-main transition-colors duration-200 hover:bg-neutral-700 hover:text-white"
					>
						<div class="flex items-center justify-center">
							<Info size={16} />
						</div>
						<div class="transition-all duration-400 ease-in-out {isOpen ? 'max-w-[200px] ml-3' : 'max-w-0 ml-0'}">
							<span class="block whitespace-nowrap transition-opacity duration-300 ease-in-out {isOpen ? 'opacity-100 delay-150' : 'opacity-0 pointer-events-none'}">
								Information
							</span>
						</div>
					</button>
				</li>
			</ul>
		{/if}
	</nav>
	<div class="border-t border-line p-2 h-14">
		<button
			onclick={() => isOpen = !isOpen}
			class="flex w-full items-center justify-center rounded-lg p-2 text-main transition-colors hover:bg-neutral-700 hover:text-white"
		>
			{#if isOpen}
				<ChevronLeft />
			{:else}
				<ChevronRight />
			{/if}
		</button>
	</div>
</aside>

{#if showInfo}
	<div
		transition:fade={{ duration: 250 }}
		class="fixed inset-0 z-50 flex items-center justify-center bg-black/75 backdrop-blur-sm"
	>
		<button
			onclick={() => showInfo = false }
			class="absolute top-6 right-6 z-50 rounded-full bg-white/10 p-3 text-white transition-colors hover:bg-white/20"
			aria-label="Close information"
		>
			<X size={24} />
		</button>

		<div class="h-full w-full overflow-y-scroll snap-y snap-mandetory scroll-smooth">
			{#each infoImages as src, index}
				<div class="flex h-full w-full snap-start items-center justify-center p-8 relative">
					<img
						{src}
						alt="Information Slide {index + 1}"
						class="max-h-[85vh] max--w-[90vw] rounded-xl object-contain shadow-2xl select-none"
					/>
					<div class="absolute bottom-6 text-white/50 text-sm font-mono">
						{index + 1} / {infoImages.length}
					</div>
				</div>
			{/each}
		</div>
	</div>
{/if}
