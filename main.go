package main

import (
	hl "MiUnlock/helpers"
	"context"
	"net/http"
	"net/url"
	"time"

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

const version string = "dev"

var (
	saveMethod   string
	theme        string
	loggedIn     = false
	a            fyne.App
	textColor    color.Color
	mw           fyne.Window
	httpClient   *http.Client
	loginButton  *widget.Button
	applyButton  *widget.Button
	unlockButton *widget.Button
	ctx          context.Context
	padded       = layout.CustomPaddedLayout{TopPadding: 10, BottomPadding: 10, LeftPadding: 10, RightPadding: 10}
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
	QRUrl   string
	LP      string
	Timeout int
}

// TODO: make logging into a file so that you can see where 12 year olds fail in here

func main() {
	theme = getSystemTheme()
	if err := os.Setenv("FYNE_THEME", theme); err != nil {
		fmt.Println(err)
	}

	httpClient = &http.Client{}
	ctx = context.Background()
	a = app.New()
	mw = a.NewWindow("MiUnlock")

	loginStatus := canvas.NewText("Logged out", textColor)
	loginStatus.Alignment = fyne.TextAlignCenter

	loginButton = widget.NewButton(
		"Log into your Xiaomi account",
		func() {
			if loggedIn == false {
				fyne.Do(func() {
					loginButton.SetText("Continue in pop-up")
					manageUiButtons(false)
					loginStatus.Text = "Waiting..."
					loginStatus.Refresh()
				})
				lc := make(chan accData, 1)
				go func() {
					r := handleLogin()
					if r.Error != nil {
						fmt.Println(r.Error)
						lc <- accData{OK: false, Error: r.Error}
						errorWindow(r.Error.Error())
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
							manageUiButtons(true)
						})
						return
					}
					uid := hl.GetCookieFromMap("userId")
					err := hl.SaveCookiesLocally()
					if err != nil {
						errorWindow(err.Error())
						return
					}
					loggedIn = true
					fyne.Do(func() {
						loginStatus.Text = "Logged in as: " + uid
						loginStatus.Refresh()
						loginButton.SetText("Log out")
						manageUiButtons(true)
					})
				}()
			} else if loggedIn == true {
				hl.ClearCookiesMap()
				err := hl.ClearCookiesInKeyring()
				if err != nil {
					fmt.Println(err)
				}

				fyne.Do(func() {
					loginStatus.Text = "Logged out"
					loginStatus.Refresh()
					loginButton.Text = "Log into your Xiaomi account"
					loginButton.Refresh()
				})
				loggedIn = false
			}
		},
	)

	applyButton = widget.NewButton("Apply for Bootloader Unlock", func() {
		fyne.Do(func() {
			manageUiButtons(false)
			mw.Hide()
		})
	},
	)

	unlockButton = widget.NewButton("Unlock the Bootloader", func() {
		fyne.Do(func() {
			manageUiButtons(false)
			mw.Hide()
		})
	},
	)

	verText := canvas.NewText(version, textColor)
	verText.Alignment = fyne.TextAlignCenter

	content := container.New(padded, container.NewVBox(
		loginStatus,
		container.NewGridWrap(fyne.NewSize(250, 35), loginButton),
		container.NewGridWrap(fyne.NewSize(250, 35), applyButton),
		container.NewGridWrap(fyne.NewSize(250, 35), unlockButton),
		verText))

	mw.SetContent(content)
	mw.SetFixedSize(true)

	go func() {
		initCookies()
		if loggedIn == true {
			uid := hl.GetCookieFromMap("userId")
			fyne.Do(func() {
				loginStatus.Text = "Logged in as: " + uid
				loginStatus.Refresh()
				loginButton.Text = "Log out"
				loginButton.Refresh()
			})
		}
		return
	}()

	// TODO: check if already logged in, if yes then change loginStatus and make loginButton log you out

	mw.ShowAndRun()
}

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

func handleLogin() accData {
	flowCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	lDetails, err := hl.GetLoginUrl(flowCtx, httpClient)
	if err != nil {
		return accData{OK: false, Error: err}
	}

	return accData{Url: lDetails.LoginUrl, QRUrl: lDetails.QRUrl, LP: lDetails.LP, Timeout: lDetails.Timeout, OK: true}
}

func getSystemTheme() string {
	isDark, err := dark.IsDarkMode()
	if err != nil {
		fmt.Println(err)
	}
	switch isDark {
	case true:
		textColor = color.White
		return "dark"
	case false:
		textColor = color.Black
		return "light"
	}
	return "dark"
}

func initCookies() {
	err := hl.LoadCookiesFromKeyring()
	if err == nil {
		saveMethod = "keyring"
		loggedIn = true
		return
	}
	fmt.Println("Cookies couldn't be loaded from keyring")
	fmt.Println(err)

	err = hl.LoadCookiesFromJson()
	if err == nil {
		saveMethod = "json"
		loggedIn = true
		return
	}
	fmt.Println("Cookies couldn't be loaded from JSON")
	fmt.Println(err)
	return
}

func manageUiButtons(state bool) {
	switch state {
	case true:
		fyne.Do(func() {
			loginButton.Enable()
			applyButton.Enable()
			unlockButton.Enable()
		})
	case false:
		fyne.Do(func() {
			loginButton.Disable()
			applyButton.Disable()
			unlockButton.Disable()
		})
	}
	return
}
