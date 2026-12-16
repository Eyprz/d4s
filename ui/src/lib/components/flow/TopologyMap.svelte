<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { writable } from 'svelte/store';
	import { theme } from '$lib/stores/theme.svelte';
	import {
		SvelteFlow,
		Controls,
		Background,
		BackgroundVariant,
	} from '@xyflow/svelte';
	import { nodesStore, edgesStore, loadTopology, connectTopologyWebSocket } from '$lib/stores/topologyStore';
	import type { NetworkNode } from '$lib/types/topology';
	import NetworkCustomNode from './NetworkCustomNode.svelte';
	import NetworkGroupNode from './NetworkGroupNode.svelte';
	import NetworkCustomEdge from './NetworkCustomEdge.svelte';
	const nodeTypes = {
		networkCustomNode: NetworkCustomNode,
		networkGroupNode: NetworkGroupNode
	};
	const edgeTypes = {
		detour: NetworkCustomEdge,
	};

	let wsConnection: WebSocket;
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
	
	let selectedNode : NetworkNode | null = $state(null);
	let encapSegmentList: any = $state(null);
	let isLoadingSegmentList: boolean = $state(false);
	const handleNodeClick = async (e: any) => {
		if (e && e.event) {
			e.event.stopPropagation();
		}
		if (e && e.node) {
			selectedNode = e.node;

			encapSegmentList = null;
			isLoadingSegmentList = false;

			if (selectedNode?.data?.role === 'encap') {
				isLoadingSegmentList = true;
				try {
					const res = await fetch(`api/v1/srv6/encap_segmentlist/${selectedNode.id}`);
					if (res.ok) {
						const data = await res.json();
						encapSegmentList = data.SegmentList || [];
					} else {
						console.error('Failed to fetch encap segment list:', res.status);
					}
				} catch (err) {
					console.error('Error fetching encap segment list:', err);
				} finally {
					isLoadingSegmentList = false;
				}
			}
		} else {
			selectedNode = null;
		}
	}
	function handlePaneClick() {
	selectedNode = null;
	}
	function closePanel() {
	selectedNode = null;
	}

	/*
	let nodes = $state([
		{
			id: 'router-1',
			type: 'input',
			position: { x: 300, y: 50 },
			data: { label: 'R1' },
			class: 'bg-surface text-main border border-line rounded-md shadow-lg p-3 min-w-15 text-center'
		},
		{
			id: 'router-2',
			type: 'input',
			position: { x: 300, y: 150 },
			data: { label: 'R2' },
			class: 'bg-surface text-main border border-line rounded-md shadow-lg p-3 min-w-15 text-center'
		}
	]);
	*/
</script>

<div class="relative h-full w-full overflow-hidden">
	<SvelteFlow
		nodes={$nodesStore}
		edges={$edgesStore}
		{nodeTypes}
		{edgeTypes}
		onnodeclick={handleNodeClick}
		onpaneclick={handlePaneClick}
		fitView
		colorMode={theme.isDark ? 'dark' : 'light'}
		nodesDraggable={false}
		nodesConnectable={false}
		elementsSelectable={false}
		proOptions={{ hideAttribution: true }}
	>
		<Background variant={BackgroundVariant.Dots} gap={24} size={2} />
		<Controls
			showLock={false}
		/>
	</SvelteFlow>
	{#if selectedNode}
		<!-- 背景の半透明マスク (クリックするとパネルを閉じる) -->
		<!-- svelte-ignore a11y_click_events_have_key_events -->
		<!-- svelte-ignore a11y_no_static_element_interactions -->

		<!-- 詳細サイドパネル -->
		<div
			class="absolute bottom-0 bg-surface right-0 top-0 z-50 w-96 border-l border-base-300 bg-base-100 p-6 shadow-2xl overflow-y-auto"
		>
			<div class="flex items-center justify-between border-b border-base-200 pb-4">
				<h2 class="text-3xl font-bold text-base-content">SRv6 ノード情報</h2>
				<button class="btn btn-circle btn-ghost btn-sm" onclick={closePanel}>
					✕
				</button>
			</div>

			<div class="mt-6 flex flex-col gap-4">
				<!-- ノードID
				<div>
					<span class="text-xs font-bold uppercase text-base-content/50">ID</span>
					<p class="font-mono text-sm text-base-content break-all">{selectedNode.id}</p>
				</div>
				-->

				<!-- 表示名 -->
				{#if selectedNode.data?.name}
					<div>
						<span class="text-2xl font-bold uppercase text-base-content/50">Name</span>
						<p class="text-xl text-base-content">{selectedNode.data.name}</p>
					</div>
				{/if}

				<!-- 役割 (Role) 
				{#if selectedNode.data?.role}
					<div>
						<span class="text-xs font-bold uppercase text-base-content/50">Role</span>
						<div class="mt-1">
							<span class="badge {selectedNode.data.role === 'switcher' ? 'badge-secondary' : 'badge-primary'}">
								{selectedNode.data.role}
							</span>
						</div>
					</div>
				{/if}
				-->

				<!-- セグメントリスト (SIDs) -->
				{#if selectedNode.data?.sids && Array.isArray(selectedNode.data.sids) && selectedNode.data.sids.length > 0}
					<div>
						<span class="text-2xl font-bold uppercase text-base-content/50">SIDs</span>
						<ul class="mt-2 flex flex-col gap-1">
							{#each selectedNode.data.sids as sid}
								<li class="rounded bg-base-200 px-2 py-1 font-mono text-xl font leading-none text-base-content break-all">
									- {sid}
								</li>
							{/each}
						</ul>
					</div>
				{/if}

				{#if selectedNode.data?.role === 'encap'}
					<div>
						<span class="text-2xl font-bold uppercase text-base-content/50">Encap Segment List</span>
						
						{#if isLoadingSegmentList}
							<div class="mt-2 text-sm text-base-content/70 flex items-center gap-2">
								<span class="loading loading-spinner loading-sm"></span>
								Loading...
							</div>
						{:else if encapSegmentList}
							{#if Array.isArray(encapSegmentList)}
								<ul class="mt-2 flex flex-col gap-1">
									{#each encapSegmentList as segment}
										<li class="rounded bg-base-200 px-2 py-1 font-mono text-xl leading-none text-base-content break-all">
											- {segment}
										</li>
									{/each}
								</ul>
							{:else}
								<pre class="mt-2 overflow-x-auto rounded-lg bg-base-200 p-3 text-sm text-base-content/70"><code>{JSON.stringify(encapSegmentList, null, 2)}</code></pre>
							{/if}
						{:else}
							<p class="mt-2 text-sm text-base-content/70">No segment list available.</p>
						{/if}
					</div>
				{/if}

				<!-- デバッグ用 Raw Data -->
				<div class="mt-4 rounded-lg bg-base-200 p-3">
					<span class="text-2xl font-bold uppercase text-base-content/50">Raw Data</span>
					<pre class="mt-2 overflow-x-auto text-sm text-base-content/70"><code>{JSON.stringify(selectedNode.data, null, 2)}</code></pre>
				</div>
			</div>
		</div>
	{/if}
</div>
