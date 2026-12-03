package helpers

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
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
	regionMap   map[string]string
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

func GetLoginUrl() (LoginResponse, error) {
	request := fmt.Sprintf("https://account.xiaomi.com/longPolling/loginUrl?sid=18n_bbs_global&_json=false&serviceParam=%v&qs=%v&callback=%v&_sign=%v", loginParams.SvParam, loginParams.Qs, loginParams.CB, loginParams.Sign)
	resp, err := http.Get(request)
	if err != nil {
		return LoginResponse{LoginUrl: "nope"}, err
	}

	lDetails, err := ParseXiaomiJson[LoginResponse](resp)
	if err != nil {
		return LoginResponse{LoginUrl: "nope"}, err
	}

	return lDetails, err
}

func parseLoginParameters() {
	resp, err := http.Get("https://account.xiaomi.com/pass/serviceLogin?sid=18n_bbs_global&_json=true")
	if err != nil {
		fmt.Println(err)
		return
	}

	loginParams, err = ParseXiaomiJson[LoginParameters](resp)
	if err != nil {
		fmt.Println(err)
		return
	}
}

func createRegionMap() {
	type AreaConfig struct {
		B string `json:"B"`
		C string `json:"C"`
		N string `json:"N"`
	}
	type RegionResp struct {
		Regions []AreaConfig `json:"areaConfig"`
	}

	resp, err := http.Get("https://account.xiaomi.com/pass2/config?key=areaConfig")
	if err != nil {
		fmt.Println(err)
		return
	}

	regionS, err := ParseXiaomiJson[RegionResp](resp)
	if err != nil {
		fmt.Println(err)
		return
	}

	regionMap = make(map[string]string)
	for _, region := range regionS.Regions {
		regionMap[region.B] = region.N
	}
}

func LongPollLogin(lpUrl string) (string, bool) {
	return "placeholder", false
}

func TestGETResp(url string) {
	os.Remove("./response")

	resp, err := http.Get(url)
	if err != nil {
		fmt.Println(err)
		return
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
