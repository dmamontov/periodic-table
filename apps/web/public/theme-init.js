;(function () {
  try {
    var stored = localStorage.getItem('periodic-table-theme')
    var dark =
      stored === 'dark' ||
      ((stored === 'auto' || !stored) && window.matchMedia('(prefers-color-scheme: dark)').matches)
    if (dark) {
      document.documentElement.dataset.theme = 'dark'
      // No apple-mobile-web-app-status-bar-style: iOS paints the opaque status bar from theme-color, so set it before first paint.
      var themeColor = document.querySelector('meta[name="theme-color"]')
      if (themeColor) themeColor.setAttribute('content', '#1a1a1a')
    }
  } catch (e) {}
})()
