<script lang="ts">
	import { Handle, Position, type NodeProps } from '@xyflow/svelte';
	import type { NetworkNodeData } from '$lib/types/topology';
	import { theme } from '$lib/stores/theme.svelte';

	interface CustomNodeProps {
		data: NetworkNodeData;
		isConnectable?: boolean;
	}

	let { data, isConnectable = true }: CustomNodeProps = $props();

	let srv6Color = $derived((() => {
		if (data.type === 'srv6') {
			if (data.role === 'encap') return 'bg-[#6aa84f]';
			else if (data.role === 'switcher') return 'bg-[#2986cc]';
			else if (data.role === 'video_function') return 'bg-[#2986cc]';
			else if (data.role === 'final_function') return 'bg-[#2986cc]';
			else if (data.role === 'decap') return 'bg-[#6aa84f]';
		}
		return 'bg-gray-500';
	})());

	function fitText(node: HTMLElement) {
		const resizeText = () => {
			let fontSize = 24;
			node.style.fontSize = `${fontSize}px`;
			while (
				(node.scrollHeight > node.clientHeight || node.scrollWidth > node.clientWidth) &&
				fontSize > 8
			) {
				fontSize--;
				node.style.fontSize = `${fontSize}px`;
			}
		};
		resizeText();

		const observer = new ResizeObserver(resizeText);
		observer.observe(node);

		return {
			update() {
				resizeText();
			},
			destroy() {
				observer.disconnect();
			}
		};
	}
</script>

<Handle type="target" position={Position.Left} {isConnectable} style="opacity: 0;"/>
{#if data.type === 'video_src' || data.type === 'video_dest'}
	<div class="w-35 h-20 item-center bg-surface border border-line rounded p-2 shadow-lg">
		{#if data.imageUrl}
			<img src={data.imageUrl} alt={data.name} class="w-full h-16 object-cover mb-1 rounded bg-black"/>
		{:else}
			<div use:fitText class="w-full h-16 bg-gray-900 text-white flex items-center justify-center font-bold mb-1 rounded whitespace-pre-wrap">
				{data.name}
			</div>
		{/if}
	</div>

{:else if data.type === 'srv6'}
	<div class="flex flex-col items-center justify-center relative group">
		<div use:fitText class="w-30 h-30 rounded-full {srv6Color} text-white flex flex-col items-center justify-center shadow-lg border-2 border-white/20 transition-transform hover:scale-110">
			<span class="font-bold leading-tight text-center whitespace-pre-wrap">
				{data.role === 'encap' ? 'SRv6\nEncap' :
				data.role === 'decap' ? 'SRv6\nDecap' :
				`${data.name}`}
			</span>
		</div>
		<div class="absolute top-[118px] w-[150px] text-center">
			{#if data.location}
				<div class="text-xl text-main whitespace-pre-wrap">{data.location}</div>
			{/if}
		</div>
	</div>
{/if}

<Handle type="source" position={Position.Right} {isConnectable} style="opacity: 0;"/>
