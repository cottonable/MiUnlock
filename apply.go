package main

import (
	hl "MiUnlock/helpers"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
)

func applyWindow() {
	var w fyne.Window
	fyne.Do(func() { w = a.NewWindow(" Apply") })

	//flowCtx, cancel := context.WithCancel(ctx)
	//defer cancel()

	tipTxt := canvas.NewText("1000ms = 1s", textColor)
	tipTxt.Alignment = fyne.TextAlignCenter

	txt1 := canvas.NewText("Send an apply request every", textColor)
	txt2 := canvas.NewText("ms", textColor)
	txt3 := canvas.NewText("starting", textColor)
	txt4 := canvas.NewText("ms before,", textColor)
	txt5 := canvas.NewText("and ending", textColor)
	txt6 := canvas.NewText("ms after 00:00 UTC+8", textColor)

	// for some reason the default size IS 35
	// but when it's set to 35 there's a scrollbar on the left
	// adding .1 at the end makes it have basically the same size just without the scrollbar
	e1 := hl.NewNumericalEntry()
	entry1 := container.NewGridWrap(fyne.NewSize(64.1, 35.1), e1)
	e1.SetPlaceHolder("200")
	e2 := hl.NewNumericalEntry()
	entry2 := container.NewGridWrap(fyne.NewSize(64.1, 35.1), e2)
	e2.SetPlaceHolder("15000")
	e3 := hl.NewNumericalEntry()
	entry3 := container.NewGridWrap(fyne.NewSize(64.1, 35.1), e3)
	e3.SetPlaceHolder("5000")

	content := container.New(padded, container.NewVBox(
		tipTxt,
		container.NewHBox(layout.NewSpacer(), txt1, entry1, txt2, layout.NewSpacer()),
		container.NewHBox(layout.NewSpacer(), txt3, entry2, txt4, layout.NewSpacer()),
		container.NewHBox(txt5, entry3, txt6),
	))

	fyne.Do(func() { w.SetContent(content) })

	fyne.Do(func() {
		w.SetCloseIntercept(func() {
			fyne.Do(func() {
				w.Close()
				manageUiButtons(true)
				mw.Show()
			})
		})
	})

	fyne.Do(func() { w.SetFixedSize(true) })
	fyne.Do(func() { w.Show() })
}
