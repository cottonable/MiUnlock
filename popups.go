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
