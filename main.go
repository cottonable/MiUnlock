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
	"fyne.io/fyne/v2/widget"
	"github.com/thiagokokada/dark-mode-go"
)

var (
	version    = "dev"
	a          fyne.App
	textColor  color.Color
	httpClient *http.Client
	ctx        context.Context
)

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

	loginStatus := canvas.NewText("Logged out", color.White)
	loginStatus.Alignment = fyne.TextAlignCenter

	var logoutButton *widget.Button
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
				uid, ok, reason := loginWindow(r)

				if ok != true {
					errorWindow(reason)
				}

				fyne.Do(func() {
					if ok {
						loginStatus.Text = "Logged in as:" + uid
						loginStatus.Refresh()
						loginButton.Hide()
						logoutButton.Show()
					} else {
						loginStatus.Text = "Logged out"
						loginStatus.Refresh()
						loginButton.Show()
					}
				})
			}()
		},
	)
	loginButtonCont := container.NewGridWrap(fyne.NewSize(220, 50), loginButton)

	logoutButton = widget.NewButton(
		"Log out",
		func() {},
	)
	logoutButtonCont := container.NewGridWrap(fyne.NewSize(220, 50), logoutButton)
	logoutButton.Hide()

	verText := canvas.NewText(version, color.White)
	verText.Alignment = fyne.TextAlignCenter

	content := container.NewVBox(
		loginStatus,
		loginButtonCont,
		logoutButtonCont,
		verText)

	w.SetContent(content)

	// TODO: check if already logged in, if yes then change loginStatus and loginButton to logoutButton

	w.ShowAndRun()
}

func loginWindow(r accData) (string, bool, string) {
	var w fyne.Window
	fyne.DoAndWait(func() { w = a.NewWindow("Log in") })

	timeoutMsg := fmt.Sprintf("300 seconds until timeout") // TODO: replace this with the for loop
	loginLink, err := url.Parse(r.Url)
	if err != nil {
		return "", false, err.Error()
	}

	tmTxt := canvas.NewText(timeoutMsg, textColor)
	tmTxt.Alignment = fyne.TextAlignCenter
	pBar := widget.NewProgressBar()
	topTxt := canvas.NewText("Use below options to log into your Xiaomi account", textColor)
	topTxt.Alignment = fyne.TextAlignCenter
	loginUrl := widget.NewHyperlink("Open in browser", loginLink)
	loginUrl.Alignment = fyne.TextAlignCenter
	orTxt := canvas.NewText("or", textColor)
	orTxt.Alignment = fyne.TextAlignCenter
	qrcode := canvas.NewImageFromReader(bytes.NewReader(r.QR), "qrcode.png")
	qrcode.CornerRadius = 0.4

	content := container.NewVBox(
		tmTxt,
		pBar,
		topTxt,
		loginUrl,
		orTxt,
		qrcode)

	fyne.DoAndWait(func() { w.SetContent(content) })

	c := make(chan bool, 1)
	go func() {
		ok := handleLogin2(r)
		if !ok {
			return
		}
		c <- ok
	}()

	fyne.DoAndWait(func() { w.Show() })

	return "", false, ""
	// return r.UID, r.OK, r.Reason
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

	content := container.NewVBox(
		txt,
		closeBtnCont)

	fyne.DoAndWait(func() { w.SetContent(content) })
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

func handleLogin2(r accData) bool {
	flowCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	err := hl.LongPollLogin(flowCtx, httpClient, r.LP, time.Duration(r.Timeout))
	if err != nil {
		fmt.Println(err)
		errorWindow(err.Error())
		return false
	}
	return true
}
