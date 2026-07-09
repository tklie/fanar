package main

// Global hotkeys are not wired up on Linux: golang.design/x/hotkey needs X11
// headers at build time and does not support Wayland. The in-app Ctrl+Shift+K
// handler in the frontend covers feed clearing there.
func registerGlobalHotkeys(_ *App) {}
