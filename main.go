package main

import (
	hl "MiUnlock/helpers"
	"net/url"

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
	version   = "dev"
	a         fyne.App
	textColor color.Color
)

func main() {
	// follow system theme
	var theme string
	isDark, err := dark.IsDarkMode()
	if err != nil {
		fmt.Println(err)
	}
	switch isDark {
	case true:
		theme = "dark"
		textColor = color.White
	case false:
		theme = "light"
		textColor = color.Black
	}
	if err = os.Setenv("FYNE_THEME", theme); err != nil {
		fmt.Println(err)
	}

	a = app.New()
	w := a.NewWindow("MiUnlock")

	loginStatus := canvas.NewText("Logged out", color.White)
	loginStatus.Alignment = fyne.TextAlignCenter

	var logoutButton *widget.Button
	var loginButton *widget.Button
	loginButton = widget.NewButton(
		"Log into your Xiaomi account",
		func() {
			loginButton.SetText("Continue in pop-up")
			loginButton.Disable()
			loginStatus.Text = "Waiting..."
			loginStatus.Refresh()

			go func() {
				uid, ok, reason := loginWindow()

				fyne.Do(func() {
					if ok {
						loginStatus.Text = "Logged in as:" + uid
						loginStatus.Refresh()
						loginButton.Hide()
						logoutButton.Show()
					} else {
						loginStatus.Text = "Logged out"
						loginStatus.Refresh()
					}
				})

				if !ok {
					errorWindow(reason)
				}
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

func loginWindow() (string, bool, string) {
	w := a.NewWindow("Log in")
	type reqResult struct {
		UID     string
		OK      bool
		Reason  string
		Url     string
		QRUrl   string
		LP      string
		Timeout int
	}
	c := make(chan reqResult, 1)

	var loginLink *url.URL
	topTxt := canvas.NewText("Getting info from Xiaomi...", textColor)
	spinner := widget.NewActivity()
	loginUrl := widget.NewHyperlink("Click this link to login thru the browser", loginLink)
	orTxt := canvas.NewText("or", textColor)
	// TODO: QR Code display here
	spinner.Start()
	loginUrl.Hide()
	orTxt.Hide()

	content := container.NewVBox(
		topTxt,
		loginUrl,
		orTxt)

	w.SetContent(content)

	go func() {
		lDetails, err := hl.GetLoginUrl()
		if err != nil {
			c <- reqResult{UID: "", OK: false, Reason: err.Error()}
		}
		c <- reqResult{Url: lDetails.LoginUrl, QRUrl: lDetails.QRUrl, LP: lDetails.LP, Timeout: lDetails.Timeout}
	}()

	r := <-c

	if r.OK {
		go func() {
			// TODO: long polling
		}()
	}

	w.SetOnClosed(func() {
		select {
		case c <- reqResult{UID: "", OK: false, Reason: ""}:
		default:
		}
	})

	w.Show()

	return r.UID, r.OK, r.Reason
}

func errorWindow(errorMsg string) {
	w := a.NewWindow("Error")

	txt := canvas.NewText(errorMsg, textColor)
	txt.Alignment = fyne.TextAlignCenter
	txt2 := canvas.NewText("Please report this error to the developer", textColor)
	txt2.Alignment = fyne.TextAlignCenter
	closeBtn := widget.NewButton("Close", func() {})
	closeBtnCont := container.NewGridWrap(fyne.NewSize(70, 35), closeBtn)

	content := container.NewVBox(
		txt,
		txt2,
		closeBtnCont)

	w.SetContent(content)
	w.Show()
}
