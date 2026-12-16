class ThemeState {
  isDark = $state(true)
  init() {
    const savedTheme = localStorage.getItem('theme')
    if (
      savedTheme === 'light' ||
      (!savedTheme &&
        !window.matchMedia('(prefers-color-scheme: dark)').matches)
    ) {
      this.isDark = false
      document.documentElement.classList.remove('dark')
    } else {
      this.isDark = true
      document.documentElement.classList.add('dark')
    }
  }
  toggle() {
    this.isDark = !this.isDark
    const html = document.documentElement

    if (this.isDark) {
      html.classList.add('dark')
      localStorage.setItem('theme', 'dark')
    } else {
      html.classList.remove('dark')
      localStorage.setItem('theme', 'light')
    }
  }
}

export const theme = new ThemeState()
