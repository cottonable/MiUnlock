package helpers

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type config struct {
	Ver string `json:"mi_version"`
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
