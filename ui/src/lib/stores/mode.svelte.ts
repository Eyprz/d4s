class ModeState {
  isDebugMode = $state(false)
  init() {
    const savedMode = localStorage.getItem('mode')
    if (savedMode === 'normal' || !savedMode) {
      this.isDebugMode = false
      document.documentElement.classList.remove('debug')
    } else {
      this.isDebugMode = true
      document.documentElement.classList.add('debug')
    }
  }
  toggle() {
    this.isDebugMode = !this.isDebugMode
    const html = document.documentElement

    if (this.isDebugMode) {
      html.classList.add('debug')
      localStorage.setItem('mode', 'debug')
    } else {
      html.classList.remove('debug')
      localStorage.setItem('mode', 'normal')
    }
  }
}

export const mode = new ModeState()
