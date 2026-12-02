package display

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/tseiman/Multimeter-Mirror/internal/i18n"
	"github.com/tseiman/Multimeter-Mirror/internal/meter"
	_ "golang.org/x/image/bmp"
)

func ScreenshotDirectory() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if runtime.GOOS == "ios" {
		return filepath.Join(home, "Documents", "HMC8012 Screenshots"), nil
	}
	return filepath.Join(home, "Pictures", "HMC8012 Screenshots"), nil
}

func SaveDeviceImage(raw []byte, dir string, now time.Time) (path string, err error) {
	if len(raw) == 0 || len(raw) > meter.MaxImage {
		return "", errors.New(i18n.T("Invalid image size"))
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return "", fmt.Errorf(i18n.T("Cannot decode instrument image: %w"), err)
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width > 2048 || config.Height > 2048 {
		return "", errors.New(i18n.T("Invalid image dimensions"))
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	name := "HMC8012_" + now.Format("2006-01-02_15-04-05.000000000") + ".png"
	path = filepath.Join(dir, name)
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", err
	}
	createdPath := path
	defer func() {
		_ = file.Close()
		if err != nil {
			_ = os.Remove(createdPath)
		}
	}()
	if err = png.Encode(file, img); err != nil {
		return "", err
	}
	if err = file.Sync(); err != nil {
		return "", err
	}
	err = file.Close()
	if err != nil {
		return "", err
	}
	return path, nil
}

// CaptureScreenshot shares the primary SCPI connection. Client serializes the
// complete binary response with polling queries, so no extra socket is needed.
// It saves the complete real instrument image as a lossless PNG, not our UI.
func (e *Engine) CaptureScreenshot(ctx context.Context, dir string) (string, error) {
	if !e.capturing.CompareAndSwap(false, true) {
		return "", errors.New(i18n.T("An instrument image is already being retrieved"))
	}
	defer e.capturing.Store(false)
	e.mu.Lock()
	client := e.connection
	connected := client != nil
	isDemo := e.isDemo
	e.mu.Unlock()
	if isDemo || !connected {
		return "", errors.New(i18n.T("Connect to the HMC8012 to capture its display"))
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	raw, err := client.Screenshot()
	if err != nil {
		return "", fmt.Errorf(i18n.T("Image transfer over the existing connection (HCOP:DATA?): %w"), err)
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	if dir == "" {
		dir, err = ScreenshotDirectory()
		if err != nil {
			return "", err
		}
	}
	return SaveDeviceImage(raw, dir, time.Now())
}
