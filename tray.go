package main

import (
    "github.com/getlantern/systray"
)

func runTray(quit chan struct{}) {
    systray.Run(func() {
        systray.SetTitle("Desktop Pet")
        systray.SetTooltip("Your Desktop Cat 🐱")

        mShow := systray.AddMenuItem("Show", "Show the pet")
        mHide := systray.AddMenuItem("Hide", "Hide the pet")
        systray.AddSeparator()
        mQuit := systray.AddMenuItem("Quit", "Quit the app")

        go func() {
            for {
                select {
                case <-mShow.ClickedCh:
                    // we'll hook this up next
                case <-mHide.ClickedCh:
                    // we'll hook this up next
                case <-mQuit.ClickedCh:
                    systray.Quit()
                    close(quit)
                    return
                }
            }
        }()
    }, func() {})
}