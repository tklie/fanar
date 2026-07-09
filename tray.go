//go:build !linux

package main

import (
	"os"
	"runtime"

	"github.com/energye/systray"
)

func shouldPreventClose() bool { return true }

// startTray wires up the system tray and returns immediately.
//
// On macOS, AppKit may only be driven from the main thread, and Wails owns the
// NSApplication run loop — running systray.Run on a goroutine spins a second
// event loop off the main thread and crashes with SIGTRAP before any UI
// appears. Instead the tray registers into Wails' loop via RunWithExternalLoop;
// start() must be called on the main thread before wails.Run (the Wails darwin
// frontend locks the main goroutine to the main OS thread at init).
//
// On Windows the tray keeps its own message loop on a background thread.
func startTray(app *App) {
	onReady := func() {
		systray.SetTitle("⬢ Fanar")
		systray.SetTooltip("Fanar — Universal Debug Receiver")

		mOpen := systray.AddMenuItem("Open Fanar", "Show the Fanar window")
		systray.AddSeparator()
		mQuit := systray.AddMenuItem("Quit Fanar", "")

		mOpen.Click(func() { app.Show() })
		mQuit.Click(func() {
			systray.Quit()
			os.Exit(0)
		})
	}

	if runtime.GOOS == "darwin" {
		start, _ := systray.RunWithExternalLoop(onReady, nil)
		start()
		return
	}
	go systray.Run(onReady, nil)
}
