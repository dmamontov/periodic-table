;(function () {
  try {
    var standalone =
      window.matchMedia('(display-mode: standalone)').matches || window.navigator.standalone
    if (!standalone) return
    document.documentElement.classList.add('pwa-standalone')
    var iosStandalone = !!window.navigator.standalone
    var iphoneStandalone = iosStandalone && /iPhone/.test(window.navigator.userAgent)
    if (iphoneStandalone) {
      document.documentElement.classList.add('pwa-iphone')
      var orientation = window.screen.orientation
      var landscape = window.matchMedia('(orientation: landscape)')
      var updateCameraSide = function () {
        var angle = typeof window.orientation === 'number' ? window.orientation : orientation && orientation.angle
        if (typeof angle !== 'number') return
        var side = angle === 90 ? 'left' : angle === -90 || angle === 270 ? 'right' : null
        var root = document.documentElement
        if (landscape.matches !== !!side) return
        root.dataset.cameraSide = side || 'portrait'
      }
      updateCameraSide()
      window.addEventListener('orientationchange', updateCameraSide)
      window.addEventListener('pageshow', updateCameraSide)
      landscape.addEventListener('change', updateCameraSide)
      if (orientation) orientation.addEventListener('change', updateCameraSide)
    }
    if (!iosStandalone) {
      var meta = document.querySelector('meta[name="viewport"]')
      if (meta) {
        var keys = meta.content.split(',').map(function (part) {
          return part.trim().toLowerCase()
        })
        var has = function (key) {
          for (var i = 0; i < keys.length; i++) {
            if (keys[i] === key || keys[i].indexOf(key + '=') === 0) return true
          }
          return false
        }
        if (!has('user-scalable')) keys.push('user-scalable=no')
        if (!has('maximum-scale')) keys.push('maximum-scale=1')
        meta.content = keys.join(', ')
      }
    }
    var stop = function (e) {
      e.preventDefault()
    }
    var lastTouch = null
    var moveStart = null
    var dragged = false
    var multi = false
    var onTouchStart = function (e) {
      if (e.touches.length > 1) {
        multi = true
        return
      }
      var touch = e.touches[0]
      if (!touch) return
      moveStart = { x: touch.clientX, y: touch.clientY }
      dragged = false
    }
    var onTouchMove = function (e) {
      if (e.touches.length > 1) {
        e.preventDefault()
        lastTouch = null
        multi = true
        return
      }
      var touch = e.touches[0]
      if (!touch || !moveStart || dragged) return
      var dx = touch.clientX - moveStart.x
      var dy = touch.clientY - moveStart.y
      if (dx * dx + dy * dy > 100) {
        dragged = true
        lastTouch = null
      }
    }
    var onTouchEnd = function (e) {
      var touch = e.changedTouches[0]
      if (!touch) return
      if (multi) {
        if (e.touches.length === 0) {
          multi = false
          lastTouch = null
        }
        return
      }
      if (dragged) return
      if (iphoneStandalone && e.target.closest && e.target.closest('button, a[href], input, select, textarea, [role="button"]')) {
        lastTouch = null
        return
      }
      var now = Date.now()
      if (lastTouch && now - lastTouch.time <= 300) {
        var dx = touch.clientX - lastTouch.x
        var dy = touch.clientY - lastTouch.y
        if (dx * dx + dy * dy <= 1600) {
          e.preventDefault()
          lastTouch = null
          return
        }
      }
      lastTouch = { time: now, x: touch.clientX, y: touch.clientY }
    }
    document.addEventListener('gesturestart', stop, { passive: false })
    document.addEventListener('gesturechange', stop, { passive: false })
    document.addEventListener('gestureend', stop, { passive: false })
    document.addEventListener('touchstart', onTouchStart, { passive: true })
    document.addEventListener('touchmove', onTouchMove, { passive: false })
    document.addEventListener('touchend', onTouchEnd, { passive: false })
  } catch (e) {}
})()
