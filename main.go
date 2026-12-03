package main

import (
	hl "MiUnlock/helpers"
	"fmt"
	"image/color"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	dark "github.com/thiagokokada/dark-mode-go"
)

var (
	version   string = "dev"
	a         fyne.App
	textColor color.Color
)

func main() {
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

	hl.GetVer()
	request := hl.GetLoginUrl()
	hl.TestGETResp(request)

	loginStatus := canvas.NewText("Logged out", color.White)
	loginStatus.Alignment = fyne.TextAlignCenter

	var loginButton *widget.Button
	loginButton = widget.NewButton(
		"Log into your Xiaomi account",
		func() {
			loginButton.SetText("Continue in pop-up")
			loginButton.Disable()
			loginStatus.Text = "Waiting..."
			loginStatus.Refresh()

			go func() {
				uid, ok := hl.Login()
			}()
		},
	)
	loginButtonCont := container.NewGridWrap(fyne.NewSize(220, 50), loginButton)

	verText := canvas.NewText(version, color.White)
	verText.Alignment = fyne.TextAlignCenter

	content := container.NewVBox(
		loginStatus,
		loginButtonCont,
		verText)

	w.SetContent(content)

	w.ShowAndRun()
}

func loginWindow() (string, bool) {
	w := a.NewWindow("Log in")

	hl.GetLoginUrl()

	topTxt := canvas.NewText("Getting info from Xiaomi...", textColor)

	content := container.NewVBox(
		topTxt,
		loginUrl,
		orTxt,
		qrCodeImg)

	w.SetContent(content)

	w.ShowAndRun()
}
