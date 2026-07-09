package main

import (
	"log"

	"golang.design/x/hotkey"
)

// registerGlobalHotkeys binds Cmd+Shift+L (toggle window) and Cmd+Shift+K
// (clear feed) system-wide, like Ray. Carbon's RegisterEventHotKey needs no
// Accessibility permission (unlike hotkey >= v0.5, which switched to a
// CGEventTap — keep v0.4.x).
//
// Must run OFF the main thread: the library registers via dispatch_sync to
// the main queue, which traps as a deadlock when already on the main thread.
// From a goroutine it simply parks until wails.Run starts the NSApplication
// loop (which drains the main queue), then registers.
func registerGlobalHotkeys(app *App) {
	registerGlobalHotkey(hotkey.KeyL, app.ToggleWindow)
	registerGlobalHotkey(hotkey.KeyK, app.ClearPayloads)
}

func registerGlobalHotkey(key hotkey.Key, action func()) {
	hk := hotkey.New([]hotkey.Modifier{hotkey.ModCmd, hotkey.ModShift}, key)
	if err := hk.Register(); err != nil {
		log.Printf("[fanar] global hotkey unavailable: %v", err)
		return
	}
	go func() {
		for range hk.Keydown() {
			action()
		}
	}()
}
