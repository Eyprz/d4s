import {
  type ApiNode,
  type ApiLink,
  type NetworkNode,
  type NetworkEdge,
  isVideoSrcNode,
  isSrv6Node,
  isVideoDestNode,
} from '$lib/types/topology'

type Lane =
  | 'source'
  | 'encap'
  | 'switch'
  | 'processing'
  | 'finalf'
  | 'decap'
  | 'destination'

const NODE_WIDTH = 120
const NODE_HALF = NODE_WIDTH / 2
const VVF_SPREAD = 0

const EDGE_STYLE = 'stroke-width: 6px; stroke: currentColor;'
const EDGE_CLASS = 'text-muted transition-colors duration-200'

const ACTIVE_EDGE_STYLE = 'stroke-width: 15px; stroke: currentColor;'
const ACTIVE_EDGE_CLASS =
  'text-red-600 transition-all duration-300 drop-shadow-md'

const EDGE_PATH_OPTIONS = {
  curvature: 0.9,
}

const LANE_CONFIG = [
  { role: 'source', name: 'Source', width: 250 },
  { role: 'encap', name: 'Encap', width: 250 },
  { role: 'switcher', name: 'Switcher', width: 200 },
  { role: 'video_function', name: 'Video Function', width: 200 },
  { role: 'final_function', name: 'Final Function', width: 200 },
  { role: 'decap', name: 'Decap', width: 250 },
] as const

export function transformToSvelteFlow(
  apiNodes: ApiNode[],
  apiLinks: ApiLink[]
): { nodes: NetworkNode[]; edges: NetworkEdge[] } {
  const nodes: NetworkNode[] = []
  const edges: NetworkEdge[] = []

  const laneCounts: Record<Lane, number> = {
    source: 0,
    encap: 0,
    switch: 0,
    processing: 0,
    finalf: 0,
    decap: 0,
    destination: 0,
  }

  const activeEncapIds = new Set(
    apiLinks.filter((l) => l.is_selected).map((l) => l.source)
  )
  const activeDecapIds = new Set(
    apiLinks.filter((l) => l.is_selected).map((l) => l.target)
  )

  const srv6Nodes = apiNodes.filter(isSrv6Node)
  const encapNodesCount = srv6Nodes.filter(
    (node) => node.role === 'encap'
  ).length
  const decapNodesCount = srv6Nodes.filter(
    (node) => node.role === 'decap'
  ).length
  const switcherNodesCount = srv6Nodes.filter(
    (node) => node.role === 'switcher'
  ).length
  const vfNodesCount = srv6Nodes.filter(
    (node) => node.role === 'video_function'
  ).length
  const finalFunctionNodesCount = srv6Nodes.filter(
    (node) => node.role === 'final_function'
  ).length
  const maxGroupNodes = Math.max(
    encapNodesCount,
    decapNodesCount,
    switcherNodesCount,
    vfNodesCount,
    finalFunctionNodesCount
  )
  const groupHeight = Math.max(maxGroupNodes * 180 + 80, 500)

  const absX = {} as Record<string, number>
  let currentX = 0

  LANE_CONFIG.forEach((lane) => {
    absX[lane.role] = currentX
    currentX += lane.width
  })
  absX['destination'] = currentX
  const groupAbsoluteX = absX.encap
  const groupWidth = absX.decap - absX.encap

  const uiLanes = LANE_CONFIG.filter((lane) => lane.role !== 'source')

  const laneSettings = uiLanes.map((lane, index) => {
    const spread = lane.role === 'video_function' ? VVF_SPREAD : 0
    const center = absX[lane.role] - groupAbsoluteX
    const currentMaxX = center + NODE_HALF + spread
    let dividerX = null
    if (index < uiLanes.length - 1) {
      const nextLane = uiLanes[index + 1]
      const nextSpread = nextLane.role === 'video_function' ? VVF_SPREAD : 0
      const nextCenter = absX[nextLane.role] - groupAbsoluteX
      const nextMinX = nextCenter - NODE_HALF - nextSpread
      dividerX = (currentMaxX + nextMinX) / 2
    }
    return { id: lane.role, name: lane.name, center, dividerX }
  })

  nodes.push({
    id: 'srv6-domain',
    type: 'networkGroupNode',
    position: { x: groupAbsoluteX, y: -50 },
    style: `width: ${groupWidth}px; height: ${groupHeight}px `,
    data: {
      name: 'SRv6 Domain',
      type: 'group',
      laneSettings: laneSettings,
    },
    zIndex: -1,
  })

  apiNodes.forEach((apiNode: ApiNode) => {
    let role:
      | 'encap'
      | 'decap'
      | 'switcher'
      | 'video_function'
      | 'final_function'
      | undefined = undefined
    let nodeType: 'video_src' | 'srv6' | 'video_dest'
    let sids: string[] | null | undefined = undefined

    let finalX = 0
    let finalY = 0
    let parentId: string | undefined = undefined
    let extent: 'parent' | undefined = undefined

    if (isVideoSrcNode(apiNode)) {
      nodeType = 'video_src'
      finalX = absX.source - NODE_HALF
      finalY = laneCounts.source * 180 + 50
      laneCounts.source++
      if (apiNode.encap_node_id) {
        const isSelected = activeEncapIds.has(apiNode.encap_node_id)
        if (isSelected) {
          nodes.push({
            id: `${apiNode.id}-active-glow`,
            type: 'group',
            position: { x: finalX - 15, y: finalY - 15 },
            style: `width: ${NODE_WIDTH + 50}px; height: 110px; border: none; background-color: rgba(239, 68, 68, 0.8); pointer-events: none; border-radius: 1rem; filter: blur(4px);`,
            class: 'animate-pulse',
            zIndex: -1,
            selectable: false,
            draggable: false,
            data: { label: '' },
          } as unknown as NetworkNode)
        }
        edges.push({
          id: `edge-${apiNode.id}-to-${apiNode.encap_node_id}`,
          source: apiNode.id,
          target: apiNode.encap_node_id,
          type: 'detour',
          animated: true,
          class: isSelected ? ACTIVE_EDGE_CLASS : EDGE_CLASS,
          style: isSelected ? ACTIVE_EDGE_STYLE : EDGE_STYLE,
          data: {
            speed: '25.6 Gbps',
            speedValue: 25.6,
          },
        })
      }
    } else if (isVideoDestNode(apiNode)) {
      nodeType = 'video_dest'
      finalX = absX.destination - NODE_HALF
      finalY = laneCounts.destination * 160 + 50
      laneCounts.destination++
      if (apiNode.decap_node_id) {
        const isSelected = activeDecapIds.has(apiNode.decap_node_id)
        edges.push({
          id: `edge-${apiNode.decap_node_id}-to-${apiNode.id}`,
          source: apiNode.decap_node_id,
          target: apiNode.id,
          type: 'detour',
          animated: true,
          class: isSelected ? ACTIVE_EDGE_CLASS : EDGE_CLASS,
          style: isSelected ? ACTIVE_EDGE_STYLE : EDGE_STYLE,
          data: {
            speed: '51.2Gbps',
            speedValue: 51.2,
          },
        })
      }
    } else if (isSrv6Node(apiNode)) {
      nodeType = 'srv6'
      role = apiNode.role
      sids = apiNode.sids
      parentId = 'srv6-domain'
      if (role) {
        let count = 0
        let ySpacing = 180
        if (role === 'encap') count = laneCounts.encap++
        else if (role === 'switcher') count = laneCounts.switch++
        else if (role === 'video_function') {
          count = laneCounts.processing++
          ySpacing = 180
        } else if (role === 'final_function') {
          count = laneCounts.finalf++
          ySpacing = 180
        } else if (role === 'decap') count = laneCounts.decap++

        const spread = role === 'video_function' ? VVF_SPREAD : 0
        let xOffset = 0
        if (spread > 0) {
          const goldenAngle = 137.508
          const angleRed = count * goldenAngle * (Math.PI / 180)
          xOffset = (Math.sin(angleRed) * spread) / 2
        }
        const relativeCenter = absX[role] - groupAbsoluteX
        finalX = relativeCenter - NODE_HALF + xOffset
        finalY = count * ySpacing + 80
      }
    } else {
      return
    }

    nodes.push({
      id: apiNode.id,
      type: 'networkCustomNode',
      ...(parentId ? { parentId } : {}),
      ...(extent ? { extent } : {}),
      position: {
        x: finalX,
        y: finalY,
      },
      data: {
        name: apiNode.name,
        location: apiNode.location,
        type: nodeType,
        role: role,
        sids: sids,
        imageUrl: apiNode.image_url,
      },
    })
  })
  apiLinks.forEach((link: ApiLink) => {
    console.log(link)
    edges.push({
      id: link.id,
      source: link.source,
      target: link.target,
      type: 'detour',
      animated: true,
      class: link.is_selected ? ACTIVE_EDGE_CLASS : EDGE_CLASS,
      style: link.is_selected ? ACTIVE_EDGE_STYLE : EDGE_STYLE,
      zIndex: link.is_selected ? 1 : 0,
      data: {
        active_streams: link.active_streams,
        status: link.status,
        is_selected: link.is_selected,
        //speed: '25.6Gbps',
        //speedValue: 25.6
      },
    } as NetworkEdge)
  })
  return { nodes, edges }
}
