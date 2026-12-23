package helpers

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type ApplyResp struct {
	Code   int            `json:"code"`
	Msg    string         `json:"msg"`
	Result ApplyReqResult `json:"data"`
}

type ApplyReqResult struct {
	Result int `json:"apply_result"`
}

type StatusCheckResp struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data StatusCheckData `json:"data"`
}

type StatusCheckData struct {
	IsPass      int    `json:"is_pass"`
	ButtonState int    `json:"button_state"`
	DeadlineF   string `json:"deadline_format"`
}

func ParseJson[T any](s string) (T, error) {
	var out T
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return out, err
	}

	return out, nil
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

func ParseApplyJson(resp *http.Response) (ApplyResp, error) {
	var out ApplyResp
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

func ParseStatusCheckJson(resp *http.Response) (StatusCheckResp, error) {
	var out StatusCheckResp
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
