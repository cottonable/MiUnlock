package helpers

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

var (
	ParsedCookies cookies
)

type cookies struct {
	XiaomiCom struct {
		DeviceID struct {
			Name  string `json:"Name"`
			Value string `json:"Value"`
		} `json:"account.xiaomi.com;/;deviceId"`
		PassToken struct {
			Name  string `json:"Name"`
			Value string `json:"Value"`
		} `json:"account.xiaomi.com;/;passToken"`
		UserID struct {
			Name  string `json:"Name"`
			Value string `json:"Value"`
		} `json:"account.xiaomi.com;/;userId"`
	} `json:"xiaomi.com"`
}

func ParseXiaomiJson[T any](resp *http.Response) (T, error) {
	var out T
	if resp == nil || resp.Body == nil {
		return out, fmt.Errorf("nil response or body")
	}
	defer resp.Body.Close()

	respB, err := io.ReadAll(resp.Body)
	if err != nil {
		return out, err
	}

	respT := strings.TrimPrefix(string(respB), "&&&START&&&")
	fmt.Println(respT)
	if err = json.Unmarshal([]byte(respT), &out); err != nil {
		return out, err
	}

	return out, nil
}

func parseCookies() error {
	file, err := os.Open("session.json")
	if err != nil {
		return err
	}
	defer file.Close()
	fileRead, err := io.ReadAll(file)

	if err = json.Unmarshal(fileRead, &ParsedCookies); err != nil {
		return err
	}

	return nil
}
