package helpers

import (
	"encoding/json/v2"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/zalando/go-keyring"
)

var (
	JarMap map[string]string
)

func SaveCookiesLocally() error {
	err := keyring.Set("MiUnlock", "test", "1234")
	if err != nil {
		return err
	}

	err = keyring.Delete("MiUnlock", "test")
	if err != nil {
		return err
	}

	var success bool
	for k, v := range JarMap {
		err = keyring.Set("MiUnlock", k, v)
		if err != nil {
			success = false
			break
		}
		slog.Info(fmt.Sprintf("Attempted to add %s to keyring", k))
		success = true
	}

	if success == false {
		slog.Error("Failed to add to keyring, falling back to JSON")
		err = saveCookiesToJson()
		if err != nil {
			slog.Error("Failed to save cookies to JSON")
		}
	} else {
		slog.Info("Successfully saved cookies to keyring")
	}

	return nil
}

// MAP MAP MAP MAP MAP MAP MAP MAP MAP MAP MAP MAP MAP MAP MAP MAP MAP MAP MAP MAP MAP

func AddCookiesToMap(r *http.Response) error {
	var cs []string
	if JarMap == nil {
		JarMap = make(map[string]string)
	}

	for _, c := range r.Cookies() {
		switch c.Name {
		case "deviceId", "userId", "passToken", "new_bbs_serviceToken", "unlockApi_slh", "unlockApi_ph", "serviceToken":
			JarMap[c.Name] = c.Value
			cs = append(cs, c.Name)
		default:
		}
	}
	if cs != nil {
		slog.Info(fmt.Sprintf("Added or changed cookies: %s", cs))
	} else {
		slog.Info("No cookies added or changed")
	}
	return nil
}

func GetCookieFromMap(key string) string {
	value := JarMap[key]
	return value
}

func ClearCookiesMap() {
	clear(JarMap)
}

// KEYRING KEYRING KEYRING KEYRING KEYRING KEYRING KEYRING KEYRING KEYRING KEYRING

func saveCookiesToKeyring() error {
	for key, value := range JarMap {
		err := keyring.Set("MiUnlock", key, value)
		if err != nil {
			return err
		}
	}
	slog.Info("Successfully saved cookies to keyring")
	return nil
}

func LoadCookiesFromKeyring() error {
	cookiesToLoad := []string{"deviceId", "userId", "passToken"}
	if JarMap == nil {
		JarMap = make(map[string]string)
	}

	for _, cookie := range cookiesToLoad {
		value, err := keyring.Get("MiUnlock", cookie)
		if err != nil {
			return err
		}
		JarMap[cookie] = value
	}
	return nil
}

func ClearCookiesInKeyring() error {
	err := keyring.DeleteAll("MiUnlock")
	if err != nil {
		return err
	}
	return nil
}

// JSON JSON JSON JSON JSON JSON JSON JSON JSON JSON JSON JSON JSON JSON

func saveCookiesToJson() error {
	toSave, _ := json.Marshal(JarMap)

	err := os.WriteFile("cookies.json", toSave, 0600)
	if err != nil {
		return err
	}

	return nil
}

func LoadCookiesFromJson() error {
	file, err := os.ReadFile("cookies.json")
	if err != nil {
		return err
	}

	if JarMap == nil {
		JarMap = make(map[string]string)
	}

	err = json.Unmarshal(file, &JarMap)
	if err != nil {
		return err
	}

	return nil
}

func ClearCookiesJson() error {
	err := os.Remove("cookies.json")
	if err != nil {
		return err
	}
	return nil
}
