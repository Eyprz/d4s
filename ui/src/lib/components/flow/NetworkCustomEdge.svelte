<script lang="ts">
import { BaseEdge, getBezierPath, getSmoothStepPath, Position, type EdgeProps } from '@xyflow/svelte';
import type { NetworkEdge } from '$lib/types/topology';

let { 
    sourceX, 
    sourceY, 
    targetX, 
    targetY, 
	sourcePosition = Position.Right,
	targetPosition = Position.Left,
    style = '', 
    markerEnd = '' ,
	data
}: EdgeProps<NetworkEdge> = $props();

let distanceX = $derived(Math.abs(targetX - sourceX));
let isSkippingNode = $derived(distanceX > 200);
let isSameLayerNode = $derived(distanceX > 125 && distanceX < 130);

	let edgeGeometry = $derived.by(() => {
		if (isSkippingNode) {
			const offsetX = 12;
			const height = 100;
			
			const startX = sourceX + offsetX;
			const endX = targetX - offsetX;
			const bumpWidth = endX - startX;
			const midX = startX + bumpWidth / 2;
			
			const peakY = sourceY - height;

			const path = `
				M ${sourceX},${sourceY} 
				L ${startX},${sourceY} 
				C ${startX + bumpWidth * 0.15},${sourceY} ${midX - bumpWidth * 0.35},${peakY} ${midX},${peakY} 
				C ${midX + bumpWidth * 0.35},${peakY} ${endX - bumpWidth * 0.15},${targetY} ${endX},${targetY} 
				L ${targetX},${targetY}
			`.replace(/\s+/g, ' ').trim();

			// 山の頂上をバッジの中心座標にする
			return { path, labelX: midX, labelY: peakY };

		} else if (isSameLayerNode) {
			const [path, labelX, labelY] = getSmoothStepPath({
				sourceX, sourceY, sourcePosition, targetX, targetY, targetPosition
			});
			return { path, labelX, labelY };

		} else {
			const [path, labelX, labelY] = getBezierPath({
				sourceX, sourceY, sourcePosition, targetX, targetY, targetPosition
			});
			return { path, labelX, labelY };
		}
	});

	// 計算結果からそれぞれを展開
	let edgePath = $derived(edgeGeometry.path);
	let labelX = $derived(edgeGeometry.labelX);
	let labelY = $derived(edgeGeometry.labelY);
</script>

<BaseEdge path={edgePath} {style} {markerEnd} />
{#if data?.speed}
	<foreignObject
		width={100}
		height={40}
		x={labelX - 50}
		y={labelY - 20}
		class="overflow-visible pointer-events-none"
	>
		<div class="flex h-full w-full items-center justify-center pointer-events-auto">
			<div
				class="rounded-full px-2 py-0.5 text-[10px] font-bold tracking-wide shadow-sm transition-all duration-300
					bg-surface text-main border-2 border-red-200 scale-110 opacity-90 drop-shadow-md"
			>
				{data.speed}
			</div>
		</div>
	</foreignObject>
{/if}
