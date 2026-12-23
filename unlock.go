package main

import (
	hl "MiUnlock/helpers"
	"context"
	"fmt"
	"log/slog"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func unlockWindow() {
	// will be used later for custom data center choosing
	var chosenDC string
	URLMap := make(map[string]string)
	URLMap["Global"] = "https://unlock.update.intl.miui.com"
	URLMap["Europe"] = "https://eu-unlock.update.intl.miui.com"
	URLMap["China"] = "https://unlock.update.miui.com"
	URLMap["India"] = "https://in-unlock.update.intl.miui.com"
	URLMap["Russia"] = "https://ru-unlock.update.intl.miui.com"

	var w fyne.Window

	fyne.Do(func() { w = a.NewWindow("Unlock") })

	regionDisplay := canvas.NewText("Getting region from Xiaomi...", textColor)
	regionDisplay.Alignment = fyne.TextAlignCenter

	unlockBtn := widget.NewButton("Unlock", func() {
		slog.Info(fmt.Sprintf("Unlocking starting using %s", URLMap[chosenDC]))
	})

	content := container.New(padded, container.NewVBox(
		regionDisplay,
		container.NewHBox(layout.NewSpacer(), container.NewGridWrap(fyne.NewSize(65, 40), unlockBtn), layout.NewSpacer())))

	fyne.Do(func() { w.SetContent(content) })

	go func() {
		regionCtx, cancel := context.WithCancel(ctx)
		defer cancel()
		r, err := hl.GetRegion(regionCtx, httpClient)
		if err != nil {
			slog.Error(err.Error())
			errorWindow(err.Error())
		}
		chosenDC = r
		fyne.Do(func() {
			regionDisplay.Text = "Ready to unlock"
			regionDisplay.Refresh()
		})
		slog.Info(fmt.Sprintf("got region"), r)
	}()

	fyne.Do(func() {
		w.SetCloseIntercept(func() {
			fyne.Do(func() { w.Close() })
			mw.Show()
			return
		})
	})

	fyne.Do(func() { w.Show() })
}
