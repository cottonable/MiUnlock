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

type loginRequest struct {
	SvParam string `json:"serviceParam"`
	CB      string `json:"callback"`
	Sign    string `json:"_sign"`
	Qs      string `json:"qs"`
}

var (
	regionMap   map[string]string
	loginParams loginRequest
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

func GetLoginUrl() string {
	request := fmt.Sprintf("https://account.xiaomi.com/longPolling/loginUrl?sid=18n_bbs_global&_json=false&serviceParam=%v&qs=%v&callback=%v&_sign=%v", loginParams.SvParam, loginParams.Qs, loginParams.CB, loginParams.Sign)
	return request
}

func parseLoginParameters() {
	resp, err := http.Get("https://account.xiaomi.com/pass/serviceLogin?sid=18n_bbs_global&_json=true")
	if err != nil {
		fmt.Println(err)
		return
	}

	loginParams, err = ParseXiaomiJson[loginRequest](resp)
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

func Login() (string, bool) {
	return "1", true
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
