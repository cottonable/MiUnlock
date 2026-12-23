package main

import (
	hl "MiUnlock/helpers"
	"context"
	"fmt"
	"image/color"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/thiagokokada/dark-mode-go"
)

const version string = "v0.1.0"

var (
	err            error
	saveMethod     string
	theme          string
	loggedIn       = false
	a              fyne.App
	textColor      color.Color
	mw             fyne.Window
	httpClient     *http.Client
	exitButton     *widget.Button
	loginButton    *widget.Button
	applyButton    *widget.Button
	unlockButton   *widget.Button
	settingsButton *widget.Button
	ctx            context.Context
	padded         = layout.CustomPaddedLayout{TopPadding: 10, BottomPadding: 10, LeftPadding: 10, RightPadding: 10}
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

func main() {
	// TODO: move logs to xdg.DataHome
	err = os.MkdirAll("./logs", 0755)
	if err != nil {
		panic(err)
	}
	logTS := time.Now().Format("02012006_150405")
	f, err := os.OpenFile(fmt.Sprintf("./logs/miunlock-%s.log", logTS), os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		panic(err)
	}

	multiWriter := io.MultiWriter(os.Stdout, f)
	logger := slog.New(slog.NewTextHandler(multiWriter, nil))
	slog.SetDefault(logger)

	// ascii art print
	fmt.Fprintln(multiWriter, `             __  __           ___                   __         `)
	fmt.Fprintln(multiWriter, ` /'\_/`+"`"+`\  __/\ \/\ \         /\_ \                 /\ \        `)
	fmt.Fprintln(multiWriter, `/\      \/\_\ \ \ \ \    ___ \//\ \     ___     ___\ \ \/'\    `)
	fmt.Fprintln(multiWriter, `\ \ \__\ \/\ \ \ \ \ \ /' _ `+"`"+`\ \ \ \   / __`+"`"+`\  /'___\ \ , <    `)
	fmt.Fprintln(multiWriter, ` \ \ \_/\ \ \ \ \ \_\ \/\ \/\ \ \_\ \_/\ \L\ \/\ \__/\ \ \\`+"`"+`\  `)
	fmt.Fprintln(multiWriter, `  \ \_\\ \_\ \_\ \_____\ \_\ \_\/\____\ \____/\ \____\\ \_\ \_\`)
	fmt.Fprintln(multiWriter, `   \/_/ \/_/\/_/\/_____/\/_/\/_/\/____/\/___/  \/____/ \/_/\/_/ - `+version)
	fmt.Fprintln(multiWriter, "    made by cottonable (ctn.sh) // github.com/cottonable/MiUnlock")
	fmt.Fprintln(multiWriter, "")

	theme = getSystemTheme()
	if err = os.Setenv("FYNE_THEME", theme); err != nil {
		slog.Error(err.Error())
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
						slog.Error(r.Error.Error())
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
				go func() {
					conf := confirmationWindow("Are you sure you want to log out?")
					if conf == true {
						hl.ClearCookiesMap()
						err = hl.ClearCookiesInKeyring()
						if err != nil {
							slog.Error(err.Error())
						}

						fyne.Do(func() {
							loginStatus.Text = "Logged out"
							loginStatus.Refresh()
							loginButton.Text = "Log into your Xiaomi account"
							loginButton.Refresh()
						})
						loggedIn = false
						manageUiButtons(true)
					} else if conf == false {
						return
					}
				}()
			}
		},
	)

	applyButton = widget.NewButton("Apply for Bootloader Unlock", func() {
		go func() {
			manageUiButtons(false)
			fyne.Do(func() {
				applyButton.Text = "Checking eligibility..."
				applyButton.Refresh()
			})
			checkCtx, cancel := context.WithCancel(ctx)
			defer cancel()

			var vn, vc string
			vn, vc, err = hl.GetVer()
			if err != nil {
				slog.Error(err.Error())
				errorWindow(err.Error())
			}

			err := hl.GetServiceToken(checkCtx, httpClient)
			if err != nil {
				applyIfs(err.Error(), 1)
				return
			}

			resp, err := hl.CheckAccess(checkCtx, httpClient, vn, vc)
			if err != nil {
				applyIfs(err.Error(), 1)
				return
			}

			slog.Info(fmt.Sprintf("Check result: %v", resp))

			if resp.Code != 0 {
				applyIfs("Unexpected error: "+strconv.Itoa(resp.Code)+" "+resp.Msg, 1)
				return
			} else if resp.Code == 0 {
				if resp.Data.IsPass == 1 {
					applyIfs(fmt.Sprintf("You have been granted access to unlock until Beijing time %s (mm/dd/yyyy)", resp.Data.DeadlineF), 0)
					return
				} else if resp.Data.IsPass != 1 {
					slog.Info("apply check: all good can pass")
					manageUiButtons(true)
					fyne.Do(func() {
						applyButton.Text = "Apply for Bootloader Unlock"
						applyButton.Refresh()
					})
					if resp.Data.ButtonState == 1 {
					} else if resp.Data.ButtonState == 2 {
						applyIfs(fmt.Sprintf("Account Error Please try again after %s (mm/dd)", resp.Data.DeadlineF), 1)
						return
					} else if resp.Data.ButtonState != 1 || resp.Data.ButtonState != 2 {
						applyIfs("Account must be registered over 30 days", 1)
						return
					}
				}
			}

			applyWindow(vn, vc)
			fyne.Do(func() {
				mw.Hide()
			})
		}()
	},
	)

	unlockButton = widget.NewButton("Unlock the Bootloader", func() {
		go func() {
			fyne.Do(func() {
				mw.Hide()
			})
			unlockWindow()
		}()
	},
	)

	settingsButton = widget.NewButton("Settings", func() {
		go func() {

		}()
	},
	)

	exitButton = widget.NewButton("Exit", func() {
		go func() {
			fyne.Do(func() {
				a.Quit()
			})
		}()
	},
	)

	verText := canvas.NewText(version, textColor)
	verText.Alignment = fyne.TextAlignCenter

	content := container.New(padded, container.NewVBox(
		loginStatus,
		container.NewGridWrap(fyne.NewSize(250, 35), loginButton),
		container.NewGridWrap(fyne.NewSize(250, 35), applyButton),
		container.NewGridWrap(fyne.NewSize(250, 35), unlockButton),
		container.NewGridWrap(fyne.NewSize(250, 35), settingsButton),
		container.NewGridWrap(fyne.NewSize(250, 35), exitButton),
		verText))

	manageUiButtons(true)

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
			manageUiButtons(true)
		}
		return
	}()

	mw.ShowAndRun()
}

func getSystemTheme() string {
	isDark, err := dark.IsDarkMode()
	if err != nil {
		slog.Error(err.Error())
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
	slog.Error("Cookies couldn't be loaded from keyring")
	slog.Error(err.Error())

	err = hl.LoadCookiesFromJson()
	if err == nil {
		saveMethod = "json"
		loggedIn = true
		return
	}
	slog.Error("Cookies couldn't be loaded from JSON")
	slog.Error(err.Error())
	slog.Error("No cookies found, proceeding logged out")
	return
}

func manageUiButtons(state bool) {
	switch state {
	case true:
		switch loggedIn {
		case true:
			fyne.Do(func() {
				loginButton.Enable()
				applyButton.Enable()
				unlockButton.Enable()
			})
		case false:
			fyne.Do(func() {
				loginButton.Enable()
				applyButton.Disable()
				unlockButton.Disable()
			})
		}
	case false:
		fyne.Do(func() {
			loginButton.Disable()
			applyButton.Disable()
			unlockButton.Disable()
		})
	}
	return
}

func applyIfs(msg string, status int) {
	if status == 0 {
		slog.Info(msg)
	} else if status == 1 {
		slog.Error(msg)
	}
	notificationWindow(msg)
	manageUiButtons(true)
	fyne.Do(func() {
		applyButton.Text = "Apply for Bootloader Unlock"
		applyButton.Refresh()
	})
}
