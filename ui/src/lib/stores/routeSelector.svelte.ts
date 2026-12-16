export class RouteSelection {
  selectedNodeIds = $state<string[]>([])
  addNode(nodeId: string) {
    if (!this.selectedNodeIds.includes(nodeId)) {
      this.selectedNodeIds.push(nodeId)
    }
  }

  removeNode(nodeId: string) {
    this.selectedNodeIds = this.selectedNodeIds.filter((id) => id !== nodeId)
  }
  clearSelection() {
    this.selectedNodeIds = []
  }
}

export const routeSelection = new RouteSelection()
