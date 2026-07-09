// Wails event bridge — wires Go events to UI state
window.addEventListener('load', () => {
  if (!window.runtime) return

  window.runtime.EventsOn('payload:new', payload => {
    if (State.paused) {
      State.pending.push(payload)
      if (typeof updatePauseOverlay === 'function') updatePauseOverlay()
      return
    }
    State.payloads.push(payload)
    Feed.append(payload, State)
  })

  window.runtime.EventsOn('payload:cleared', () => {
    State.payloads = []
    State.pending = []
    render()
  })

  // Keep the Go-side visibility flag (used by the global toggle hotkey)
  // correct for hides that never pass through Go: native hide-on-close,
  // Cmd+H, minimise. The webview fires visibilitychange for all of them.
  document.addEventListener('visibilitychange', () => {
    if (window.go) {
      window.go.main.App.SetWindowVisible(document.visibilityState === 'visible')
    }
  })
})
