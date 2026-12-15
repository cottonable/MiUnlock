package main

import (
	hl "MiUnlock/helpers"
	"context"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/beevik/ntp"
)

func applyWindow() {
	var isOn bool
	var verName string
	var verCode string
	var stopBtn *widget.Button
	var startBtn *widget.Button
	var logsDisplay *widget.Entry
	var w fyne.Window
	beijing := time.FixedZone("CST", 8*60*60)

	applyCtx, cancelMain := context.WithCancel(ctx)

	fyne.Do(func() { w = a.NewWindow("Apply") })

	durationTxt := canvas.NewText("Waiting to start", textColor)
	durationTxt.Alignment = fyne.TextAlignCenter

	startBtn = widget.NewButton("Start", func() {
		go func() {
			isOn = true
			startBtnCtx, cancelS := context.WithCancel(applyCtx)
			defer cancelS()

			wg := sync.WaitGroup{}

			fyne.Do(func() {
				startBtn.Disable()
				stopBtn.Enable()
			})
			resp, err := ntp.Query("time.cloudflare.com:123")
			if err != nil {
				slog.Error(err.Error())
				errorWindow(err.Error())
				return
			}
			time1 := time.Now().Add(resp.ClockOffset)
			slog.Info("Current time: " + time1.In(beijing).Format(time.RFC3339Nano))

			loc, _ := time.LoadLocation("Asia/Shanghai")
			year, month, day := time.Now().In(loc).Date()
			startSpam := time.Date(year, month, day, 23, 59, 45, 0, loc).AddDate(0, 0, 0)

			waitTime := time.Until(startSpam)

			startTimer := time.NewTimer(5 * time.Second)
			//startTimer := time.NewTimer(waitTime*time.Second)
			defer startTimer.Stop()

			slog.Info("Wait time: " + waitTime.String())

			loopTimer := time.NewTimer(time.Second)
			defer loopTimer.Stop()
			slog.Info("start timer and loop")

		waitLoop:
			for {
				if startBtnCtx.Err() != nil {
					slog.Error(startBtnCtx.Err().Error())
					errorWindow(startBtnCtx.Err().Error())
					return
				}
				if isOn == false {
					fyne.Do(func() {
						startBtn.Enable()
						stopBtn.Disable()
						durationTxt.Text = "Operation cancelled"
						durationTxt.Refresh()
					})
					slog.Info("triggered cancellation")
					return
				}
				wt := time.Until(startSpam)
				fyne.Do(func() {
					durationTxt.Text = "Time left to activate: " + wt.Truncate(time.Second).String()
					durationTxt.Refresh()
				})
				if !loopTimer.Stop() {
					select {
					case <-loopTimer.C:
					default:
					}
				}
				loopTimer.Reset(time.Second)
				select {
				case <-startBtnCtx.Done():
					return
				case <-startTimer.C:
					break waitLoop
				case <-loopTimer.C:
				}
			}

			slog.Info("end timer and loop")

			var whichRequest int = 0
			for ra := 125; ra > 0; ra-- {
				if isOn == false {
					fyne.Do(func() {
						startBtn.Enable()
						stopBtn.Disable()
						durationTxt.Text = "Operation cancelled"
						durationTxt.Refresh()
					})
					return
				}
				fyne.Do(func() {
					durationTxt.Text = strconv.Itoa(ra) + " requests left"
				})
				wg.Add(1)
				go func() {
					hl.ApplyRequest(startBtnCtx, httpClient, verName, verCode, whichRequest, logsDisplay, &wg)
				}()
				whichRequest++
				time.Sleep(200 * time.Millisecond)
			}

			wg.Wait()

			slog.Info("finished sending all requests")
			fyne.Do(func() {
				durationTxt.Text = "Sending finished, watch logs for last requests"
				durationTxt.Refresh()
				startBtn.Enable()
				stopBtn.Disable()
			})
		}()
	})
	startBtnCont := container.NewGridWrap(fyne.NewSize(65, 40), startBtn)
	startBtn.Disable()

	stopBtn = widget.NewButton("Stop", func() {
		go func() {
			isOn = false
		}()
	})
	stopBtnCont := container.NewGridWrap(fyne.NewSize(65, 40), stopBtn)
	stopBtn.Disable()

	backBtn := widget.NewButton("Back", func() {
		go func() {
			isOn = false
			cancelMain()
			fyne.Do(func() { w.Close() })
			mw.Show()
			return
		}()
	})
	backBtnCont := container.NewGridWrap(fyne.NewSize(65, 40), backBtn)

	infoBtn := widget.NewButton("Info", func() {
		go func() {
			notificationWindow("How return logs work:\n" +
				"1st field - request number\n" +
				"2nd field - request duration\n" +
				"3rd field - will show 0 if everything is alright\n" +
				"4th field - apply result code\n\n" +
				"Apply result codes:\n" +
				"1 - success\n" +
				"2 or 4 - account error\n" +
				"3 - daily quota reached\n" +
				"5 - failed\n" +
				"6 - retry in a minute\n" +
				"7 - retry later")
		}()
	})
	infoBtnCont := container.NewGridWrap(fyne.NewSize(65, 40), infoBtn)

	logsDisplay = widget.NewMultiLineEntry()
	logsDisplay.MultiLine = true
	logsDisplay.PlaceHolder = "Here the requests will be printed"
	logsDisplay.Wrapping = fyne.TextWrapOff
	logsDisplayCont := container.NewGridWrap(fyne.NewSize(330, 200), logsDisplay)

	content := container.New(padded, container.NewVBox(
		durationTxt,
		container.NewHBox(layout.NewSpacer(), startBtnCont, stopBtnCont, backBtnCont, infoBtnCont, layout.NewSpacer()),
		container.NewHBox(layout.NewSpacer(), logsDisplayCont, layout.NewSpacer())))

	fyne.Do(func() { w.SetContent(content) })

	go func() {
		startCtx, cancelF := context.WithCancel(applyCtx)
		defer cancelF()

		fyne.Do(func() {
			durationTxt.Text = "Getting data from Xiaomi"
			durationTxt.Refresh()
		})

		err := hl.GetServiceToken(startCtx, httpClient)
		if err != nil {
			fyne.Do(func() {
				durationTxt.Text = "Failed :( check error msg"
				durationTxt.Refresh()
			})
			slog.Error(err.Error())
			errorWindow(err.Error())
			return
		}
		verName, verCode, err = hl.GetVer()
		if err != nil {
			fyne.Do(func() {
				durationTxt.Text = "Failed :( check error msg"
				durationTxt.Refresh()
			})
			slog.Error(err.Error())
			errorWindow(err.Error())
			return
		}

		fyne.Do(func() {
			durationTxt.Text = "Waiting to start"
			durationTxt.Refresh()
			startBtn.Enable()
		})
		return
	}()

	fyne.Do(func() {
		w.SetCloseIntercept(func() {
			cancelMain()
			fyne.Do(func() { w.Close() })
			mw.Show()
			return
		})
	})

	fyne.Do(func() { w.Show() })
}
