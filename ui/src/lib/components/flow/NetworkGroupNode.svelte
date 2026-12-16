<script lang="ts">
	import type { NodeProps } from '@xyflow/svelte';
	import type { NetworkNode } from '$lib/types/topology';
	import { mode } from '$lib/stores/mode.svelte';

	let { data }: NodeProps<NetworkNode> = $props();
	let lanes = $derived((data.laneSettings || []) as any[]);

</script>
<style>
	/* Svelte Flow が自動生成する外側のラッパー要素自体のクリック判定を強制的に消す */
	:global(.svelte-flow__node-networkGroupNode) {
		pointer-events: none !important;
	}
</style>
<div class="relative w-full h-full border-2 border-dashed border-[#4daafc] bg-[#4daafc]/5 rounded-xl pointer-events-none">
    
    <div class="absolute -top-4 left-6 text-[#4daafc] font-bold text-xl px-3 py-1 bg-surface border-2 border-dashed border-[#4daafc] rounded-full shadow-sm">
        {data.name}
    </div>

	{#if mode.isDebugMode === true}
		{#each lanes as lane}
			
			<div 
				class="absolute top-6 -translate-x-1/2 text-[10px] font-bold text-gray-400 uppercase tracking-widest"
				style="left: {lane.center}px;" 
			>
				{lane.name}
			</div>

			{#if lane.dividerX !== null && lane.dividerX !== undefined}
				<div 
					class="absolute top-12 bottom-4 border-l-2 border-dotted border-line opacity-50"
					style="left: {lane.dividerX}px;"
				></div>
			{/if}

		{/each}
	{/if}
</div>
