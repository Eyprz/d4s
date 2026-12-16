<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { theme } from '$lib/stores/theme.svelte';
	import { routeSelection } from '$lib/stores/routeSelector.svelte';
	import {
		SvelteFlow,
		Controls,
		Background,
		BackgroundVariant,
		type Node
	} from '@xyflow/svelte';
	import { nodesStore, edgesStore, loadTopology, connectTopologyWebSocket } from '$lib/stores/topologyStore';
	import NetworkCustomNode from './NetworkCustomNode.svelte';
	import NetworkCustomEdge from './NetworkCustomEdge.svelte';
	import NetworkGroupNode from './NetworkGroupNode.svelte';

	const nodeTypes = {
		networkCustomNode: NetworkCustomNode,
		networkGroupNode: NetworkGroupNode
	};
	const edgeTypes = {
		detour: NetworkCustomEdge,
	};

	let wsConnection: WebSocket;
	let isSubmitting = $state(false);
	let errorMessage = $state<string | null>(null);
	let successMessage = $state<string | null>(null);

	onMount(() => {
		loadTopology();
		wsConnection = connectTopologyWebSocket();
		console.log('Topology WebSocket connection established.');
	});
	onDestroy(() => {
		if (wsConnection) {
			console.log('Closing topology WebSocket connection...');
			wsConnection.close();
		}
	});

	let displayNodes = $derived($nodesStore.map(node => {
		if (node.type === 'networkGroupNode') {
			return {
				...node,
				draggable: false
			};
		}
		const role = node.data?.role;
		const isSwitcher = role === 'switcher' || (node.id && node.id.toLowerCase().includes('switcher'));
		const isSelectable = (!isSwitcher && role === 'video_function' ) || role === 'final_function' || role === 'decap';

		return {
			...node,
			//style: isSelectable ? node.style : `${node.style || ''} opacity: 0.4; filter: grayscale(100%); pointer-events: none;`,
			style: isSelectable ? node.style : `${node.style || ''} pointer-events: none;`,
			draggable: false
		};
	}));
	let activeSwitcherId = $derived.by(() => {
		const activeEdges = $edgesStore.filter(e => e.data?.is_selected);
		const switcherNodes = $nodesStore.filter(n => n.data?.role === 'switcher');

		const finalStageEdge = activeEdges.find(e => {
			const sourceIsSwitcher = switcherNodes.some(s => s.id === e.source);
			const targetIsSwitcher = switcherNodes.some(s => s.id === e.target);
			return sourceIsSwitcher && ! targetIsSwitcher;
		});

		if (finalStageEdge) {
			return finalStageEdge.source;
		}

		const fallbackEdge = [...activeEdges].reverse().find(e => switcherNodes.some(s => s.id === e.target));
		if (fallbackEdge) {
			return fallbackEdge.target;
		}
		return null;
	});

	let displayEdges = $derived.by(() => {
		let newEdges = [...$edgesStore];
		newEdges = newEdges.map(edge => {
			const sourceNode = $nodesStore.find(n => n.id === edge.source);
			const role = sourceNode?.data?.role;
			const type = sourceNode?.type;

			const isEncapToSwitcher = type === 'video_src' || role === 'encap';
			if (!isEncapToSwitcher && edge.source !== 'srv6-domain') {
				return {
					...edge,
					style: "stroke-width: 6px; stroke: currentColor; opacity: 0.15; stroke-dasharray: 8,8;", 
					class: "text-muted transition-all duration-300",
				};
			}
			return {
				...edge,
				class: "text-muted transition-all duration-300",
			};
		});
		const selected = routeSelection.selectedNodeIds;
		if (selected.length > 0 && activeSwitcherId) {
			const routePath = [activeSwitcherId, ...selected];
			for ( let i = 0; i < routePath.length - 1; i++ ) {
				newEdges.push({
					id: `temp-new-route-${routePath[i]}-to-${routePath[i+1]}`,
					source: routePath[i],
					target: routePath[i+1],
					type: 'detour',
					animated: true,
					style: "stroke-width: 14px; stroke: #3b826f; opacity: 0.9; filter: drop-shadow(0px 0px 6px rgba(59, 130, 246, 0.8));",
					class: "transition-all duration-300",
					zIndex: 100,
				});
			}
		}
		return newEdges;
	});

	const handleNodeClick = (e: any) => {
		const node = e.node;
		const role = node?.data?.role;
		const isSwitcher = role === 'switcher' || (node.id && node.id.toLowerCase().includes('switcher'));
		if (node && ((!isSwitcher && role === 'video_function') || role === 'final_function' || role === 'decap')) {
			routeSelection.addNode(node.id);
		}
	}

	function handleRemove(nodeId: string) {
		routeSelection.removeNode(nodeId);
	}
	async function applyRoute(isDryRun: boolean = false) {
		if (routeSelection.selectedNodeIds.length === 0) return;
		
		isSubmitting = true;
		errorMessage = null;
		successMessage = null;

		try {
			const payload = {
				node_ids: routeSelection.selectedNodeIds,
				dry_run: isDryRun
			};

			const response = await fetch('/api/v1/srv6/config/switcher_to_decap', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json'
				},
				body: JSON.stringify(payload)
			});
			const result = await response.json()
			if (!response.ok) {
				throw new Error(result.error || `HTTP Error ${response.status}`);
			}
			if (isDryRun) {
				successMessage = 'DryRunに成功しました。';
			} else {
				successMessage = '新たなSRv6パスの設定に成功しました。';
				routeSelection.clearSelection();
			}
		} catch (error: any) {
			console.error('Route apply failed:', error);
		let jpErrorMessage = null;
			if (error.message == "validation error: route must contain at least a converter and a decap node") {
				jpErrorMessage = "Decapノードへ到達する直前に、Converterノードを含める必要があります。";
			}
			if (error.message == "validation error: the last node in the route must be a decap node") {
				jpErrorMessage = "SRv6パスの最終ノードはDecapノードである必要があります。";
			}
			if (error.message == "validation error: a converter node must immediately precede the decap node") {
				jpErrorMessage = "Decapノードの直前にConverterノードを通過させる必要があります。";
			}
			if (jpErrorMessage != null) {
				errorMessage = '新たなSRv6パスの設定に失敗しました。\n' + jpErrorMessage;
			} else {
				errorMessage = '新たなSRv6パスの設定に失敗しました。\nエラー：\"' + error.message + "\"" || '新たなSRv6パスの設定に失敗しました。';
			}
		} finally {
			isSubmitting = false;
		}
	}
</script>
<div class="flex h-full w-full">
	<!-- 左側: トポロジマップ -->
	<div class="flex-grow relative h-full">
		<SvelteFlow
			nodes={displayNodes}
			edges={displayEdges}
			{nodeTypes}
			{edgeTypes}
			fitView
			colorMode={theme.isDark ? 'dark' : 'light'}
			nodesDraggable={false}
			nodesConnectable={false}
			elementsSelectable={false}
			onnodeclick={handleNodeClick}
			proOptions={{ hideAttribution: true }}
		>
		<Background variant={BackgroundVariant.Dots} gap={24} size={2} />
		<Controls
			showLock={false}
		/>
		</SvelteFlow>
	</div>

	<!-- 右側: オペレーションパネル -->
	<div class="w-80 bg-base-200 border-l border-base-300 p-4 flex flex-col gap-4 overflow-y-auto">
		<h2 class="text-xl font-bold">サービスパス設計</h2>
		
		<p class="text-sm text-base-content/70">
			マップ上のノードをクリックして、Switcher以降の新しいサービスパスを構成してください。
		</p>

		<!-- 選択されたノードのリスト -->
		<div class="flex flex-col gap-2 flex-grow">
			<h3 class="font-semibold text-sm">選択中の経路:</h3>
			{#if routeSelection.selectedNodeIds.length === 0}
				<div class="text-sm text-base-content/50 italic p-4 bg-base-100 rounded-lg border border-base-300 text-center">
					ノードが選択されていません
				</div>
			{:else}
				{#each routeSelection.selectedNodeIds as nodeId, index}
					<div class="flex items-center justify-between bg-base-100 p-2 rounded border border-primary/30">
						<div class="flex items-center gap-2 overflow-hidden">
							<span class="badge badge-primary badge-sm">{index + 1}</span>
							<span class="text-sm truncate" title={nodeId}>{nodeId}</span>
						</div>
						<button class="btn btn-ghost btn-xs text-error" onclick={() => handleRemove(nodeId)}>
							✕
						</button>
					</div>
					{#if index < routeSelection.selectedNodeIds.length - 1}
						<div class="flex justify-center text-primary">
							↓
						</div>
					{/if}
				{/each}
			{/if}
		</div>

		<!-- メッセージ表示エリア -->
		{#if errorMessage}
			<div class="alert alert-error text-sm p-2 rounded break-words overflow-wrap-break-word">
				{errorMessage}
			</div>
		{/if}
		{#if successMessage}
			<div class="alert alert-success text-sm p-2 rounded break-words overflow-wrap-break-word">
				{successMessage}
			</div>
		{/if}

		<!-- アクションボタン -->
		<div class="flex flex-col gap-2 mt-auto pt-4 border-t border-base-300">
			<button 
				class="btn btn-outline btn-info w-full" 
				disabled={routeSelection.selectedNodeIds.length === 0 || isSubmitting}
				onclick={() => applyRoute(true)}
			>
				検証 (Dry Run)
			</button>
			<button 
				class="btn btn-primary w-full" 
				disabled={routeSelection.selectedNodeIds.length === 0 || isSubmitting}
				onclick={() => applyRoute(false)}
			>
				{#if isSubmitting}
					<span class="loading loading-spinner"></span>
				{/if}
				経路を適用
			</button>
			<button 
				class="btn btn-ghost btn-sm w-full mt-2" 
				onclick={() => routeSelection.clearSelection()}
				disabled={routeSelection.selectedNodeIds.length === 0}
			>
				クリア
			</button>
		</div>
	</div>
</div>
