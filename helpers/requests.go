package helpers

import (
	"context"
	"crypto/sha1"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2/widget"
	gps "github.com/kryuchenko/google-play-scraper"
)

type LoginParameters struct {
	SvParam   string `json:"serviceParam"`
	CB        string `json:"callback"`
	Sign      string `json:"_sign"`
	Qs        string `json:"qs"`
	Nonce     int    `json:"nonce"`
	Ssecurity string `json:"ssecurity"`
	Location  string `json:"location"`
}

type LoginResponse struct {
	LoginUrl string `json:"loginUrl"`
	QRUrl    string `json:"qr"`
	LP       string `json:"lp"`
	Timeout  int    `json:"timeout"`
}

var (
	loginParams LoginParameters
	major       int
	minor       int
	patch       int
)

func GetVer() (string, string, error) {
	a, err := gps.NewClient(gps.WithThrottle(200*time.Millisecond)).App(context.Background(), "com.mi.global.bbs", gps.AppOptions{})
	if err != nil {
		slog.Info("Defaulting to 5.4.41 / 500441")
		return "5.4.41", "500441", err
	}

	_, err = fmt.Sscanf(a.Version, "%d.%d.%d", &major, &minor, &patch)
	if err != nil {
		slog.Info("Defaulting to 5.4.41 / 500441")
		return "5.4.41", "500441", err
	}
	verCode := major*100000 + minor*100 + patch
	slog.Info(fmt.Sprintf("Got app version %s code %v", a.Version, verCode))
	return a.Version, strconv.Itoa(verCode), nil
}

func GetLoginUrl(ctx context.Context, client *http.Client) (LoginResponse, error) {
	err := parseLoginParameters(ctx, client, "18n_bbs_global", false, false)
	if err != nil {
		return LoginResponse{}, err
	}

	q := url.Values{}
	q.Set("sid", "18n_bbs_global")
	q.Set("_json", "False")
	q.Set("serviceParam", loginParams.SvParam)
	q.Set("qs", loginParams.Qs)
	q.Set("callback", loginParams.CB)
	q.Set("_sign", loginParams.Sign)

	endpoint := "https://account.xiaomi.com/longPolling/loginUrl?" + q.Encode()

	ctxWT, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	req, err := http.NewRequestWithContext(ctxWT, "GET", endpoint, nil)
	if err != nil {
		return LoginResponse{LoginUrl: "nope"}, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return LoginResponse{LoginUrl: "nope"}, err
	}

	lDetails, err := ParseXiaomiJson[LoginResponse](resp)
	if err != nil {
		return LoginResponse{LoginUrl: "nope"}, err
	}

	err = AddCookiesToMap(resp)
	if err != nil {
		return LoginResponse{LoginUrl: "nope"}, err
	}

	return lDetails, err
}

func parseLoginParameters(ctx context.Context, client *http.Client, sid string, csa bool, ifCookies bool) error {
	ctxWT, cancel := context.WithTimeout(ctx, time.Second*15)
	defer cancel()

	q := url.Values{}
	q.Set("sid", sid)
	q.Set("_json", "True")
	if csa == true {
		q.Set("checkSafeAddress", "True")
	}

	endpoint := "https://account.xiaomi.com/pass/serviceLogin?" + q.Encode()

	req, err := http.NewRequestWithContext(ctxWT, "GET", endpoint, nil)
	if err != nil {
		return err
	}

	if ifCookies == true {
		req.AddCookie(&http.Cookie{Name: "deviceId", Value: JarMap["deviceId"]})
		req.AddCookie(&http.Cookie{Name: "userId", Value: JarMap["userId"]})
		req.AddCookie(&http.Cookie{Name: "passToken", Value: JarMap["passToken"]})
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}

	loginParams, err = ParseXiaomiJson[LoginParameters](resp)
	if err != nil {
		return err
	}

	err = AddCookiesToMap(resp)
	if err != nil {
		return err
	}

	return nil
}

func LongPollLogin(ctx context.Context, client *http.Client, lpUrl string, timeout time.Duration) error {
	ctxWT, cancel := context.WithTimeout(ctx, timeout*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctxWT, "GET", lpUrl, nil)

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return err
	}

	err = AddCookiesToMap(resp)
	if err != nil {
		return err
	}

	return nil
}

func GetServiceToken(ctx context.Context, client *http.Client) error {
	err := parseLoginParameters(ctx, client, "18n_bbs_global", false, true)
	if err != nil {
		return err
	}

	toComp := fmt.Sprintf("nonce=%s&%s", strconv.Itoa(loginParams.Nonce), loginParams.Ssecurity)
	h := sha1.New()
	h.Write([]byte(toComp))
	sum := h.Sum(nil)
	b64 := base64.StdEncoding.EncodeToString(sum)

	q := url.Values{}
	q.Set("clientSign", b64)

	endpoint := loginParams.Location + "&" + q.Encode()

	ctxWT, cancel := context.WithTimeout(ctx, time.Second*30)
	defer cancel()
	req, err := http.NewRequestWithContext(ctxWT, "GET", endpoint, nil)
	if err != nil {
		return err
	}

	req.AddCookie(&http.Cookie{Name: "deviceId", Value: JarMap["deviceId"]})
	req.AddCookie(&http.Cookie{Name: "userId", Value: JarMap["userId"]})
	req.AddCookie(&http.Cookie{Name: "passToken", Value: JarMap["passToken"]})

	resp, err := client.Do(req)
	if err != nil {
		return err
	}

	err = AddCookiesToMap(resp)
	if err != nil {
		return err
	}

	return nil
}

func ApplyRequest(ctx context.Context, client *http.Client, verName string, verCode string, reqNum int, logsDisplay *widget.Entry, wg *sync.WaitGroup) {
	defer wg.Done()
	startTime := time.Now()

	ctxWT, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctxWT, "POST", "https://sgp-api.buy.mi.com/bbs/api/global/apply/bl-auth", strings.NewReader("{\"is_retry\": true}"))

	req.AddCookie(&http.Cookie{Name: "new_bbs_serviceToken", Value: JarMap["new_bbs_serviceToken"]})
	req.AddCookie(&http.Cookie{Name: "versionCode", Value: verCode})
	req.AddCookie(&http.Cookie{Name: "versionName", Value: verName})
	req.AddCookie(&http.Cookie{Name: "deviceId", Value: JarMap["deviceId"]})

	resp, err := client.Do(req)
	if err != nil {
		slog.Error(err.Error())
		AppendAndScroll(logsDisplay, err.Error()+"\n")
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		slog.Error(err.Error())
		AppendAndScroll(logsDisplay, err.Error()+"\n")
		return
	}

	ar, err := ParseApplyJson(resp)
	if err != nil {
		slog.Error(err.Error())
		AppendAndScroll(logsDisplay, err.Error()+"\n")
		return
	}

	if ar.Code != 0 {
		endTime := time.Now()
		errorString := fmt.Sprint(reqNum, " | ", endTime.Sub(startTime).Truncate(time.Millisecond), " | ", ar.Code, ar.Msg)
		slog.Error(errorString)
		AppendAndScroll(logsDisplay, errorString+"\n")
		return
	}

	endTime := time.Now()
	resultString := fmt.Sprint(reqNum, " | ", endTime.Sub(startTime).Truncate(time.Millisecond), " | ", ar.Code, " | ", ar.Result)
	slog.Info(resultString)
	AppendAndScroll(logsDisplay, resultString+"\n")
	return
}

func CheckAccess(ctx context.Context, client *http.Client, verName string, verCode string) (StatusCheckResp, error) {
	ctxWT, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctxWT, "GET", "https://sgp-api.buy.mi.com/bbs/api/global/user/bl-switch/state", nil)

	req.AddCookie(&http.Cookie{Name: "new_bbs_serviceToken", Value: JarMap["new_bbs_serviceToken"]})
	req.AddCookie(&http.Cookie{Name: "versionCode", Value: verCode})
	req.AddCookie(&http.Cookie{Name: "versionName", Value: verName})
	req.AddCookie(&http.Cookie{Name: "deviceId", Value: JarMap["deviceId"]})

	resp, err := client.Do(req)
	if err != nil {
		return StatusCheckResp{}, err
	}
	defer resp.Body.Close()

	s, err := ParseStatusCheckJson(resp)
	if err != nil {
		return StatusCheckResp{}, err
	}

	return s, nil
}

func GetRegion(ctx context.Context, client *http.Client) (string, error) {
	type RespRegion struct {
		Region string `json:"region"`
	}
	type Resp struct {
		Code   int        `json:"code"`
		Result string     `json:"result"`
		Data   RespRegion `json:"data"`
	}
	type RegCfg struct {
		RegionConfig struct {
			Singapore struct {
				RegionCodes []string `json:"region.codes"`
			} `json:"Singapore"`
			China struct {
				RegionCodes []string `json:"region.codes"`
			} `json:"China"`
			Europe struct {
				RegionCodes []string `json:"region.codes"`
			} `json:"Europe"`
			Russia struct {
				RegionCodes []string `json:"region.codes"`
			} `json:"Russia"`
			India struct {
				RegionCodes []string `json:"region.codes"`
			} `json:"India"`
		} `json:"regionConfig"`
	}

	ctxWT, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctxWT, "GET", "https://account.xiaomi.com/pass/user/login/region", nil)

	req.AddCookie(&http.Cookie{Name: "deviceId", Value: JarMap["deviceId"]})
	req.AddCookie(&http.Cookie{Name: "userId", Value: JarMap["userId"]})
	req.AddCookie(&http.Cookie{Name: "passToken", Value: JarMap["passToken"]})

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	stResp, err := ParseXiaomiJson[Resp](resp)
	if err != nil {
		return "", err
	}

	ctxWT2, cancel2 := context.WithTimeout(ctx, 15*time.Second)
	defer cancel2()
	req2, err := http.NewRequestWithContext(ctxWT2, "GET", "https://account.xiaomi.com/pass2/config?key=regionConfig", nil)

	resp2, err := client.Do(req2)
	if err != nil {
		return "", err
	}
	defer resp2.Body.Close()

	ndResp, err := ParseXiaomiJson[RegCfg](resp2)
	if err != nil {
		return "", err
	}

	if stResp.Code != 0 {
		return "", errors.New(stResp.Result)
	} else if stResp.Code == 0 {
		if slices.Contains(ndResp.RegionConfig.Singapore.RegionCodes, stResp.Data.Region) {
			return "Singapore", nil
		}
		if slices.Contains(ndResp.RegionConfig.Europe.RegionCodes, stResp.Data.Region) {
			return "Europe", nil
		}
		if slices.Contains(ndResp.RegionConfig.China.RegionCodes, stResp.Data.Region) {
			return "China", nil
		}
		if slices.Contains(ndResp.RegionConfig.India.RegionCodes, stResp.Data.Region) {
			return "India", nil
		}
		if slices.Contains(ndResp.RegionConfig.Russia.RegionCodes, stResp.Data.Region) {
			return "Russia", nil
		}
		// should never happen !!
		slog.Error("No fucking idea what happened here")
	}

	// defaulting to the datacenter with the most countries
	return "Singapore", nil
}
