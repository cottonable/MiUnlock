package helpers

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type ApplyThing struct {
	Code   int         `json:"code"`
	Msg    string      `json:"msg"`
	Result ResultThing `json:"data"`
}

type ResultThing struct {
	Result int `json:"apply_result"`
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
	if err = json.Unmarshal([]byte(respT), &out); err != nil {
		return out, err
	}

	return out, nil
}

func ParseApplyJson(resp *http.Response) (ApplyThing, error) {
	var out ApplyThing
	if resp == nil || resp.Body == nil {
		return out, fmt.Errorf("nil response or body")
	}
	defer resp.Body.Close()

	respB, err := io.ReadAll(resp.Body)
	if err != nil {
		return out, err
	}

	if err = json.Unmarshal(respB, &out); err != nil {
		return out, err
	}

	return out, nil
}
