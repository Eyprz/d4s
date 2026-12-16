import type { Node, Edge } from '@xyflow/svelte'
import type { components } from './api'

export type ApiNode = components['schemas']['Node']
export type VideoSrcApiNode = components['schemas']['VideoSrcNode']
export type Srv6ApiNode = components['schemas']['Srv6Node']
export type VideoDestApiNode = components['schemas']['VideoDestNode']
export type ApiLink = components['schemas']['Link']

export function isVideoSrcNode(node: unknown): node is VideoSrcApiNode {
  return (
    node !== null &&
    typeof node === 'object' &&
    'type' in node &&
    node.type === 'video_src'
  )
}
export function isSrv6Node(node: unknown): node is Srv6ApiNode {
  return (
    node !== null &&
    typeof node === 'object' &&
    'type' in node &&
    node.type === 'srv6'
  )
}
export function isVideoDestNode(node: unknown): node is VideoDestApiNode {
  return (
    node !== null &&
    typeof node === 'object' &&
    'type' in node &&
    node.type === 'video_dest'
  )
}

export interface NetworkNodeData extends Record<string, unknown> {
  name: string
  location?: string
  imageUrl?: string
  type: 'video_src' | 'srv6' | 'video_dest' | 'group'
  role?: 'encap' | 'decap' | 'switcher' | 'video_function' | 'final_function'
  sids?: string[] | null
  laneSettings?: {
    id: string
    name: string
    center: number
    dividerX: number | null
  }[]
}

export interface NetworkEdgeData extends Record<string, unknown> {
  active_streams?: number
  status?: string
  is_selected?: boolean
  speed?: string
  speedValue?: number
}

export type NetworkNode = Node<NetworkNodeData>
export type NetworkEdge = Edge<NetworkEdgeData>
