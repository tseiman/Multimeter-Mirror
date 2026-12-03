package display

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net"
	"os"
	"testing"
	"time"

	"github.com/tseiman/Multimeter-Mirror/internal/meter"
	"golang.org/x/image/bmp"
)

func deviceBMP(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 320, 280))
	img.Set(3, 4, color.RGBA{19, 123, 240, 255})
	var b bytes.Buffer
	if err := bmp.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
func TestDeviceImageSavedLosslesslyAndNoOverwrite(t *testing.T) {
	raw := deviceBMP(t)
	now := time.Unix(123456, 123)
	dir := t.TempDir()
	path, err := SaveDeviceImage(raw, dir, now)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(saved))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 320 || img.Bounds().Dy() != 280 {
		t.Fatal("original device header or pixels cropped")
	}
	r, g, b, _ := img.At(3, 4).RGBA()
	if r != 19*257 || g != 123*257 || b != 240*257 {
		t.Fatal("device pixels changed")
	}
	if _, err := SaveDeviceImage(raw, dir, now); err == nil {
		t.Fatal("overwrote an existing capture")
	}
	again, _ := os.ReadFile(path)
	if !bytes.Equal(saved, again) {
		t.Fatal("existing capture modified")
	}
	if _, err := SaveDeviceImage([]byte("not an image"), dir, now.Add(time.Second)); err == nil {
		t.Fatal("invalid capture accepted")
	}
}
func TestCaptureReusesPrimaryStreamAndPollingContinues(t *testing.T) {
	raw := deviceBMP(t)
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	e := NewEngine(func(Snapshot) {})
	e.connection = meter.FromConn(a)
	result := make(chan error, 1)
	go func() {
		reader := bufio.NewReader(b)
		line, err := reader.ReadString('\n')
		if err != nil || line != "HCOP:DATA?\n" {
			result <- fmt.Errorf("capture command %q: %v", line, err)
			return
		}
		length := fmt.Sprint(len(raw))
		_, err = fmt.Fprintf(b, "#%d%s", len(length), length)
		if err == nil {
			_, err = b.Write(raw)
		}
		if err != nil {
			result <- err
			return
		}
		line, err = reader.ReadString('\n')
		if err != nil || line != "FETC?\n" {
			result <- fmt.Errorf("poll command %q: %v", line, err)
			return
		}
		_, err = b.Write([]byte("\n1.234\n"))
		result <- err
	}()
	path, err := e.CaptureScreenshot(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if path == "" {
		t.Fatal("capture path missing")
	}
	value, err := e.connection.Text("FETC?")
	if err != nil || value != "1.234" {
		t.Fatalf("polling after screenshot: %q, %v", value, err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}
