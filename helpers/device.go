package helpers

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/adrg/xdg"
	"github.com/codeclysm/extract/v4"
)

var (
	supportPath  = filepath.Join(xdg.DataHome, "cottonable", "MiUnlock")
	fastbootPath = filepath.Join(xdg.DataHome, "cottonable", "MiUnlock", "platform-tools", "fastboot")
)

func CheckExecExist() bool {
	if runtime.GOOS == "windows" {
		fastbootPath = filepath.Join(xdg.DataHome, "cottonable", "MiUnlock", "platform-tools", "fastboot.exe")
	}
	if _, err := os.Stat(fastbootPath); errors.Is(err, os.ErrNotExist) {
		return false
	}
	return true
}

func ExecDownload(ctx context.Context, client *http.Client) error {
	slog.Debug(runtime.GOOS, runtime.GOARCH)
	err := os.MkdirAll(supportPath, os.ModePerm)
	if err != nil {
		return err
	}

	ctxWT, cancel := context.WithTimeout(ctx, 180*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctxWT, "GET", fmt.Sprintf("https://dl.google.com/android/repository/platform-tools-latest-%s.zip", runtime.GOOS), nil)
	if err != nil {
		return err
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("download failed with status code %d", resp.StatusCode)
	}

	err = extract.Zip(ctxWT, resp.Body, supportPath, nil)
	if err != nil {
		return err
	}

	return nil
}

func FastbootDevices(ctx context.Context) ([]string, []string, error) {
	ctxWT, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	r, err := exec.CommandContext(ctxWT, fastbootPath, "devices").CombinedOutput()
	if err != nil {
		return nil, nil, err
	}

	sr := strings.Split(string(r), "\n")

	var fbSliceID, fbSliceState []string
	for _, s := range sr {
		if s != "" {
			fields := strings.Fields(s)
			if len(fields) >= 2 && fields[1] == "fastboot" {
				fbSliceID = append(fbSliceID, fields[0])
				fbSliceState = append(fbSliceState, fields[1])
			}
		}
	}

	return fbSliceID, fbSliceState, nil
}

func FastbootGetProduct(ctx context.Context, dID string) (string, error) {
	ctxWT, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	r, err := exec.CommandContext(ctxWT, fastbootPath, "-s", dID, "getvar", "product").CombinedOutput()
	if err != nil {
		return "", err
	}

	sr := strings.Split(string(r), "\n")

	for _, s := range sr {
		_, after, found := strings.Cut(s, "product:")
		if found == true {
			return strings.TrimSpace(after), nil
		}
	}

	return "", fmt.Errorf("no product name found")
}

func FastbootGetToken(ctx context.Context, dID string) (string, error) {
	ctxWT, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	r1, err1 := exec.CommandContext(ctxWT, fastbootPath, "-s", dID, "oem", "get_token").CombinedOutput()
	if err1 != nil {
		slog.Debug("Primary token retrieval failed", "error", err1)
		cancel()

		ctxWT2, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		r2, err := exec.CommandContext(ctxWT2, fastbootPath, "-s", dID, "getvar", "token").CombinedOutput()
		if err != nil {
			return "", err
		}
		cancel()

		sr := strings.Split(string(r2), "\n")

		var a []string
		for _, s := range sr {
			_, after, found := strings.Cut(s, "token:")
			if found == true {
				t := strings.TrimSpace(after)
				a = append(a, t)
			}
		}

		builder := strings.Builder{}
		for _, s := range a {
			builder.WriteString(s)
		}

		end := builder.String()
		if end == "" {
			return "", errors.New("no token found")
		}

		return end, nil
	}

	sr := strings.Split(string(r1), "\n")

	var a []string
	for _, s := range sr {
		_, after, found := strings.Cut(s, "token:")
		if found == true {
			t := strings.TrimSpace(after)
			a = append(a, t)
		}
	}

	builder := strings.Builder{}
	for _, s := range a {
		builder.WriteString(s)
	}

	end := builder.String()
	if end == "" {
		slog.Debug("Primary token retrieval failed", "error", err1)
		cancel()

		ctxWT2, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		r2, err := exec.CommandContext(ctxWT2, fastbootPath, "-s", dID, "getvar", "token").CombinedOutput()
		if err != nil {
			return "", err
		}
		cancel()

		sr = strings.Split(string(r2), "\n")

		for _, s := range sr {
			_, after, found := strings.Cut(s, "token:")
			if found == true {
				t := strings.TrimSpace(after)
				a = append(a, t)
			}
		}

		builder := strings.Builder{}
		for _, s := range a {
			builder.WriteString(s)
		}

		end = builder.String()
		if end == "" {
			return "", errors.New("no token found")
		}

		return end, nil
	}

	return end, nil
}

func FastbootLastStage(ctx context.Context, hexString string, dID string) error {
	size := hex.DecodedLen(len(hexString))
	decHex := make([]byte, size)

	_, err := hex.Decode(decHex, []byte(hexString))
	if err != nil {
		return err
	}

	stageFile, err := os.CreateTemp("", "miunlock-*.bin")
	if err != nil {
		return err
	}

	defer os.Remove(stageFile.Name())
	sfPath := stageFile.Name()

	_, err = stageFile.Write(decHex)
	if err != nil {
		return err
	}

	err = stageFile.Close()
	if err != nil {
		return err
	}

	ctxWT, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	r, err := exec.CommandContext(ctxWT, fastbootPath, "-s", dID, "stage", sfPath).CombinedOutput()
	if err != nil {
		return err
	}

	found := strings.Contains(string(r), "OKAY")
	if found != true {
		return fmt.Errorf("file staging did not succeed")
	}

	return nil
}

func FastbootUnlock(ctx context.Context, dID string) error {
	ctxWT, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	r, err := exec.CommandContext(ctxWT, fastbootPath, "-s", dID, "oem", "unlock").CombinedOutput()
	if err != nil {
		return err
	}

	found := strings.Contains(string(r), "OKAY")
	if found != true {
		return fmt.Errorf(string(r))
	}

	return nil
}

func FastbootIsUnlocked(ctx context.Context, dID string) (bool, error) {
	ctxWT, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	r, err := exec.CommandContext(ctxWT, fastbootPath, "-s", dID, "getvar", "unlocked").CombinedOutput()
	if err != nil {
		return false, err
	}

	sr := strings.Split(string(r), "\n")

	for _, s := range sr {
		_, after, found := strings.Cut(s, "unlocked:")
		if found == true {
			t := strings.TrimSpace(after)
			if t == "yes" {
				return true, nil
			}
			if t == "no" {
				return false, nil
			}
		}
	}

	return false, fmt.Errorf("couldn't check if device is unlocked")
}
