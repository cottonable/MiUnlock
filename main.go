package main

import (
	hl "MiUnlock/helpers"
	"bytes"
	"context"
	"net/http"
	"net/url"
	"time"

	// hl "MiUnlock/helpers"
	"fmt"
	"image/color"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/dariubs/percent"
	"github.com/thiagokokada/dark-mode-go"
)

var (
	version    = "dev"
	loggedIn   = false
	a          fyne.App
	httpClient *http.Client
	textColor  = color.White
	ctx        context.Context
	padded     = layout.CustomPaddedLayout{TopPadding: 10, BottomPadding: 10, LeftPadding: 10, RightPadding: 10}
)

type closeResult struct {
	OK    bool
	Error string
}
type accData struct {
	UID     string
	OK      bool
	Error   error
	Url     string
	QR      []byte
	LP      string
	Timeout int
}

func main() {
	// follow system theme
	textColor = color.White
	var theme string
	isDark, err := dark.IsDarkMode()
	if err != nil {
		fmt.Println(err)
	}
	switch isDark {
	case true:
		theme = "dark"
	case false:
		theme = "light"
	}
	if err = os.Setenv("FYNE_THEME", theme); err != nil {
		fmt.Println(err)
	}

	httpClient = &http.Client{}
	ctx = context.Background()
	a = app.New()
	w := a.NewWindow("MiUnlock")

	loginStatus := canvas.NewText("Logged out", textColor)
	loginStatus.Alignment = fyne.TextAlignCenter

	var loginButton *widget.Button
	loginButton = widget.NewButton(
		"Log into your Xiaomi account",
		func() {
			fyne.Do(func() {
				loginButton.SetText("Continue in pop-up")
				loginButton.Disable()
				loginStatus.Text = "Waiting..."
				loginStatus.Refresh()
			})
			lc := make(chan accData, 1)
			go func() {
				r := handleLogin1()
				if r.Error != nil {
					fmt.Println(r.Error)
					lc <- accData{OK: false, Error: r.Error}
					errorWindow(r.Error.Error())
				}
				lc <- r
			}()

			go func() {
				r := <-lc
				if !r.OK {
					fyne.Do(func() {
						loginStatus.Text = "Login failed, try again"
						loginStatus.Refresh()
						loginButton.SetText("Log into your Xiaomi account")
						loginButton.Enable()
					})
					return
				}
				lc <- r
			}()

			go func() {
				r := <-lc
				h := loginWindow(r)

				if !h.OK {
					errorWindow(h.Error)
					fyne.Do(func() {
						loginStatus.Text = "Login failed, try again"
						loginStatus.Refresh()
						loginButton.SetText("Log into your Xiaomi account")
						loginButton.Enable()
					})
				}
			}()
		},
	)
	loginButtonCont := container.NewGridWrap(fyne.NewSize(250, 35), loginButton)

	verText := canvas.NewText(version, textColor)
	verText.Alignment = fyne.TextAlignCenter

	content := container.New(padded, container.NewVBox(
		loginStatus,
		loginButtonCont,
		verText))

	w.SetContent(content)

	w.SetFixedSize(true)
	// TODO: check if already logged in, if yes then change loginStatus and loginButton to logoutButton

	w.ShowAndRun()
}

func loginWindow(r accData) closeResult {
	c := make(chan closeResult, 1)
	var w fyne.Window
	fyne.DoAndWait(func() { w = a.NewWindow("Log in") })

	loginLink, err := url.Parse(r.Url)
	if err != nil {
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
	qrcode := canvas.NewImageFromReader(bytes.NewReader(r.QR), "qrcode.png")
	qrcode.CornerRadius = 10
	qrcodeCont := container.New(layout.NewCustomPaddedLayout(15, 0, 0, 0), container.NewGridWrap(fyne.NewSize(256, 256), qrcode))

	content := container.New(padded, container.NewVBox(
		pBar,
		topTxt,
		loginUrl,
		orTxt,
		container.NewHBox(layout.NewSpacer(), qrcodeCont, layout.NewSpacer())))

	fyne.DoAndWait(func() { w.SetContent(content) })

	go func() {
		flowCtx, cancel := context.WithCancel(ctx)
		defer cancel()
		err = handleLogin2(flowCtx, r)
		if err != nil {
			c <- closeResult{OK: false, Error: err.Error()}
		}
		c <- closeResult{OK: true}
	}()

	go func() {
		for t := r.Timeout; t > 0; t-- {
			p := percent.PercentOf(t, r.Timeout)
			fyne.Do(func() { pBar.SetValue(p) })
			meow := fmt.Sprintf("You have %v seconds left until timeout", t)
			pBar.TextFormatter = func() string { return meow }
			time.Sleep(1 * time.Second)
		}
	}()

	w.SetOnClosed(func() {
		c <- closeResult{OK: false, Error: "Log in operation cancelled by user"}
	})

	w.SetFixedSize(true)

	fyne.DoAndWait(func() { w.Show() })

	return <-c
}

func errorWindow(errorMsg string) {
	var w fyne.Window
	fyne.DoAndWait(func() { w = a.NewWindow("Error") })

	txt := canvas.NewText(errorMsg, textColor)
	txt.Alignment = fyne.TextAlignCenter
	// txt2 := canvas.NewText("Please report this error to the developer", textColor)
	// txt2.Alignment = fyne.TextAlignCenter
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

// i wanna kill myself
func handleLogin1() accData {
	flowCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	lDetails, qr, err := hl.GetLoginUrl(flowCtx, httpClient)
	if err != nil {
		return accData{OK: false, Error: err}
	}

	return accData{Url: lDetails.LoginUrl, QR: qr, LP: lDetails.LP, Timeout: lDetails.Timeout, OK: true}
}

func handleLogin2(ctx context.Context, r accData) error {
	err := hl.LongPollLogin(ctx, httpClient, r.LP, time.Duration(r.Timeout))
	if err != nil {
		fmt.Println(err)
		return err
	}
	return nil
}
