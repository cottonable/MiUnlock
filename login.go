package main

import (
	hl "MiUnlock/helpers"
	"context"
	"fmt"
	"net/url"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/dariubs/percent"
)

func loginWindow(r accData) closeResult {
	c := make(chan closeResult, 1)
	var w fyne.Window
	fyne.DoAndWait(func() { w = a.NewWindow("Log in") })

	flowCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	qrimg, _ := fyne.LoadResourceFromURLString(r.QRUrl)
	loginLink, err := url.Parse(r.Url)
	if err != nil {
		cancel()
		fyne.Do(func() { w.Close() })
		return closeResult{false, "Couldn't parse URL"}
	}

	pBar := widget.NewProgressBar()
	pBar.Max = 100
	pBar.Min = 0

	topTxt := canvas.NewText("Use below options to log into your Xiaomi account", textColor)
	topTxt.Alignment = fyne.TextAlignCenter

	loginUrl := widget.NewHyperlink("Open in browser", loginLink)
	loginUrl.Alignment = fyne.TextAlignCenter

	orTxt := canvas.NewText("or", textColor)
	orTxt.Alignment = fyne.TextAlignCenter

	qrcode := canvas.NewImageFromResource(qrimg)
	qrcode.CornerRadius = 10
	qrcodeCont := container.New(layout.NewCustomPaddedLayout(15, 0, 0, 0), container.NewGridWrap(fyne.NewSize(256, 256), qrcode))

	content := container.New(padded, container.NewVBox(
		pBar,
		topTxt,
		loginUrl,
		orTxt,
		container.NewHBox(layout.NewSpacer(), qrcodeCont, layout.NewSpacer())),
	)

	fyne.DoAndWait(func() { w.SetContent(content) })

	go func() {
		err = hl.LongPollLogin(flowCtx, httpClient, r.LP, time.Duration(r.Timeout))
		if err != nil {
			cancel()
			fyne.Do(func() { w.Close() })
			c <- closeResult{OK: false, Error: err.Error()}
		} else {
			cancel()
			fyne.Do(func() { w.Close() })
			c <- closeResult{OK: true}
		}
	}()

	go func() {
		timer := time.NewTimer(time.Second)
		defer timer.Stop()

		for t := r.Timeout; t > 0; t-- {
			if flowCtx.Err() != nil {
				c <- closeResult{OK: false, Error: ctx.Err().Error()}
			}
			p := percent.PercentOf(t, r.Timeout)
			meow := fmt.Sprintf("%v seconds left until timeout", t)
			fyne.Do(func() {
				pBar.TextFormatter = func() string { return meow }
				pBar.SetValue(p)
			})
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(time.Second)
			select {
			case <-flowCtx.Done():
				return
			case <-timer.C:
			}
		}
	}()

	w.SetCloseIntercept(func() {
		fyne.Do(func() { w.Close() })
		c <- closeResult{OK: false, Error: "Log in operation cancelled by user"}
	})
	w.SetFixedSize(true)
	fyne.DoAndWait(func() { w.Show() })
	return <-c
}

func handleLogin() accData {
	flowCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	lDetails, err := hl.GetLoginUrl(flowCtx, httpClient)
	if err != nil {
		return accData{OK: false, Error: err}
	}

	return accData{Url: lDetails.LoginUrl, QRUrl: lDetails.QRUrl, LP: lDetails.LP, Timeout: lDetails.Timeout, OK: true}
}
