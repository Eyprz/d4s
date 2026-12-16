import { writable } from 'svelte/store'
import { transformToSvelteFlow } from '$lib/adapters/topologyAdapter'
import type {
  NetworkNode,
  NetworkEdge,
  ApiNode,
  ApiLink,
} from '$lib/types/topology'

export const nodesStore = writable<NetworkNode[]>([])
export const edgesStore = writable<NetworkEdge[]>([])

export async function loadTopology() {
  try {
    const res = await fetch('/api/v1/topology')
    if (!res.ok) {
      throw new Error(`API fetch failed: ${res.status} ${res.statusText}`)
    }
    const rawData = await res.json()
    const apiNodes: ApiNode[] = Array.isArray(rawData)
      ? rawData
      : rawData.nodes || []
    const apiLinks = Array.isArray(rawData) ? [] : rawData.links || []
    if (apiNodes.length === 0) {
      console.warn('The nodes array is empty. Please check the API response.')
    }
    console.log(apiNodes)
    const { nodes, edges } = transformToSvelteFlow(apiNodes, apiLinks)
    nodesStore.set(nodes)
    edgesStore.set(edges)
  } catch (error) {
    console.error('Topology loading error:', error)
  }
}

export function connectTopologyWebSocket() {
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const host = window.location.host

  const wsUrl = `${protocol}//${host}/api/v1/ws/stream`
  const ws = new WebSocket(wsUrl)

  ws.onopen = () => {
    console.log('WebSocket connected to topology stream: ', wsUrl)
  }

  ws.onmessage = (event) => {
    try {
      const messageEvent = event as MessageEvent
      const rawData = JSON.parse(messageEvent.data)
      const apiNodes: ApiNode[] = Array.isArray(rawData)
        ? rawData
        : rawData.data.nodes || []
      const apiLinks: ApiLink[] = Array.isArray(rawData)
        ? []
        : rawData.data.links || []

      if (apiNodes.length === 0) {
        console.warn('WebSocket: Received empty nodes array.')
      }
      const { nodes, edges } = transformToSvelteFlow(apiNodes, apiLinks)
      nodesStore.set(nodes)
      edgesStore.set(edges)
      console.log('WebSocket message received and processed successfully.')
    } catch (error) {
      console.error('WebSocket message parsing error:', error)
    }
  }

  ws.onerror = (error) => {
    console.error('WebSocket error:', error)
  }

  ws.onclose = (event) => {
    const closeEvent = event as CloseEvent
    console.warn('WebSocket connection closed.', closeEvent.reason)
    setTimeout(() => {
      console.log('Attempting to reconnect WebSocket...')
      connectTopologyWebSocket()
    }, 5000)
  }
  return ws
}
