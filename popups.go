package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func errorWindow(errorMsg string) {
	var w fyne.Window
	fyne.DoAndWait(func() { w = a.NewWindow("Error") })

	txt := canvas.NewText(errorMsg, textColor)
	txt.Alignment = fyne.TextAlignCenter
	closeBtn := widget.NewButton("Close", func() { w.Close() })
	closeBtnCont := container.NewGridWrap(fyne.NewSize(70, 35), closeBtn)
	spacer := container.New(layout.NewCustomPaddedLayout(8, 0, 0, 0), closeBtnCont)

	content := container.New(padded, container.NewVBox(
		txt,
		container.NewHBox(layout.NewSpacer(), spacer, layout.NewSpacer())))

	fyne.DoAndWait(func() { w.SetContent(content) })
	w.SetFixedSize(true)
	fyne.DoAndWait(func() { w.Show() })
}

func confirmationWindow(notif string) bool {
	rc := make(chan bool, 1)
	var w fyne.Window
	fyne.Do(func() { w = a.NewWindow("Are you sure?") })

	txt := canvas.NewText(notif, textColor)
	txt.Alignment = fyne.TextAlignCenter

	yesBtn := widget.NewButton("Yes", func() {
		w.Close()
		rc <- true
	})
	yesBtnCont := container.NewGridWrap(fyne.NewSize(70, 35), yesBtn)
	noBtn := widget.NewButton("No", func() {
		w.Close()
		rc <- false
	})
	noBtnCont := container.NewGridWrap(fyne.NewSize(70, 35), noBtn)

	btnCont := container.NewHBox(yesBtnCont, noBtnCont)
	spacer := container.New(layout.NewCustomPaddedLayout(8, 0, 0, 0), btnCont)

	content := container.New(padded, container.NewVBox(
		txt,
		container.NewHBox(layout.NewSpacer(), spacer, layout.NewSpacer())))

	fyne.Do(func() { w.SetContent(content) })
	fyne.Do(func() { w.SetFixedSize(true) })

	fyne.Do(func() {
		w.SetCloseIntercept(func() {
			w.Close()
			rc <- false
		})
	})

	fyne.Do(func() { w.Show() })
	return <-rc
}

func notificationWindow(notif string) {
	var w fyne.Window
	fyne.DoAndWait(func() { w = a.NewWindow("Notification") })

	txt := widget.NewLabel(notif)
	txt.Alignment = fyne.TextAlignCenter

	okBtn := widget.NewButton("OK", func() { w.Close() })
	okCont := container.NewGridWrap(fyne.NewSize(70, 35), okBtn)

	spacer := container.New(layout.NewCustomPaddedLayout(8, 0, 0, 0), okCont)

	content := container.New(padded, container.NewVBox(
		txt,
		container.NewHBox(layout.NewSpacer(), spacer, layout.NewSpacer())))

	fyne.DoAndWait(func() { w.SetContent(content) })
	w.SetFixedSize(true)
	fyne.DoAndWait(func() { w.Show() })
}
