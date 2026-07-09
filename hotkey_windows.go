package main

import (
	"log"

	"golang.design/x/hotkey"
)

// registerGlobalHotkeys binds Ctrl+Shift+L (toggle window) and Ctrl+Shift+K
// (clear feed) system-wide, like Ray.
func registerGlobalHotkeys(app *App) {
	registerGlobalHotkey(hotkey.KeyL, app.ToggleWindow)
	registerGlobalHotkey(hotkey.KeyK, app.ClearPayloads)
}

func registerGlobalHotkey(key hotkey.Key, action func()) {
	hk := hotkey.New([]hotkey.Modifier{hotkey.ModCtrl, hotkey.ModShift}, key)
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
