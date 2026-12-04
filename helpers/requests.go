package helpers

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"

	gps "github.com/kryuchenko/google-play-scraper"
)

type LoginParameters struct {
	SvParam string `json:"serviceParam"`
	CB      string `json:"callback"`
	Sign    string `json:"_sign"`
	Qs      string `json:"qs"`
}

type LoginResponse struct {
	LoginUrl string `json:"loginUrl"`
	QRUrl    string `json:"qr"`
	LP       string `json:"lp"`
	Timeout  int    `json:"timeout"`
}

var (
	loginParams LoginParameters
)

func GetVer() string {
	a, err := gps.NewClient(gps.WithThrottle(200*time.Millisecond)).App(context.Background(), "com.mi.global.bbs", gps.AppOptions{})
	if err != nil {
		log.Fatal(err)
		return "5.4.11"
	}
	fmt.Println("Got app version:", a.Version)

	return a.Version
}

func GetLoginUrl(ctx context.Context, client *http.Client) (LoginResponse, error) {
	err := parseLoginParameters(ctx, client)
	if err != nil {
		return LoginResponse{}, err
	}

	q := url.Values{}
	q.Set("sid", "18n_bbs_global")
	q.Set("_json", "false")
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

	return lDetails, err
}

func parseLoginParameters(ctx context.Context, client *http.Client) error {
	ctxWT, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()
	req, err := http.NewRequestWithContext(ctxWT, "GET", "https://account.xiaomi.com/pass/serviceLogin?sid=18n_bbs_global&_json=true", nil)
	if err != nil {
		fmt.Println(err)
		return err
	}

	resp, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return err
	}

	loginParams, err = ParseXiaomiJson[LoginParameters](resp)
	if err != nil {
		fmt.Println(err)
		return err
	}
	return nil
}

func LongPollLogin(ctx context.Context, client *http.Client, lpUrl string, timeout time.Duration) (string, string) {
	ctxWT, cancel := context.WithTimeout(ctx, timeout*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctxWT, "GET", lpUrl, nil)

	resp, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return "", err.Error()
	}
	defer resp.Body.Close()
	if resp.StatusCode == 204 {
		return "204", ""
	}
	if resp.StatusCode != 200 {
		return fmt.Sprintf("Xiaomi responded with an unexpected status: %s, try again later", resp.Status), ""
	}

	return "placeholder", "nil"
}

func TestGETReq(client *http.Client, url string) {
	os.Remove("./response")

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Println(err)
		return
	}

	resp, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
	}

	dst, err := os.Create("./response")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer dst.Close()

	if _, err = io.Copy(dst, resp.Body); err != nil {
		fmt.Println(err)
		return
	}
}
