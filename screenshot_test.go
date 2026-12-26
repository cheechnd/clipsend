package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

const shotName = "screenshot-2026-12-15_21-11-01-omacal.png"

func writeShot(t *testing.T, dir, name string, modified time.Time) string {
	t.Helper()
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewRGBA(image.Rect(0, 0, 31, 17))); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, modified, modified); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLatestScreenshot(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("XDG_PICTURES_DIR", "")
	dir := filepath.Join(home, "Pictures", "Screenshots")
	now := time.Now().Truncate(time.Second)
	wantError := func(msg string) {
		t.Helper()
		if path, err := latestScreenshot(now); path != "" || err == nil || !strings.Contains(err.Error(), msg) {
			t.Fatalf("want %q, got %q, %v", msg, path, err)
		}
	}
	wantError("missing")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"other.png", "screenshot-not-a-date.png", "screenshot-2026-13-01_00-00-00.png", shotName + ".bak"} {
		writeShot(t, dir, name, now)
	}
	if err := os.Mkdir(filepath.Join(dir, "screenshot-2026-12-16_00-00-00-dir.png"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("other.png", filepath.Join(dir, "screenshot-2026-12-16_00-00-00-link.png")); err != nil {
		t.Fatal(err)
	}
	wantError("no Omarchy screenshots")
	writeShot(t, dir, "screenshot-2026-12-17_10-00-00.png", now.Add(-6*time.Minute))
	wantError("older than 5 minutes")
	path := writeShot(t, dir, shotName, now.Add(-5*time.Minute))
	if got, err := latestScreenshot(now); err != nil || got != path {
		t.Fatalf("at cutoff: %q, %v", got, err)
	}
	if _, err := latestScreenshot(now.Add(time.Nanosecond)); err == nil {
		t.Fatal("accepted stale screenshot")
	}
	writeShot(t, dir, "screenshot-2026-12-16_01-01-01-good.png", now.Add(-time.Minute))
	if err := os.WriteFile(path, []byte("incomplete"), 0600); err != nil {
		t.Fatal(err)
	}
	wantError("cannot read latest")
}

func TestScreenshotCLI(t *testing.T) {
	base, _, _ := pairedFixture(t)
	guardTextClipboard(t)
	t.Setenv("HOME", base)
	t.Setenv("XDG_PICTURES_DIR", "")
	if err := os.WriteFile(filepath.Join(base, "user-dirs.dirs"), []byte("XDG_PICTURES_DIR=\"$HOME/My Photos\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(base, "My Photos", "Screenshots")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := writeShot(t, dir, shotName, time.Now())
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	requests := make(chan uiRequest, 4)
	socket, _, err := startUISocket(filepath.Join(base, "clipsend-native"), &wg, func(q uiRequest, conn net.Conn) {
		requests <- q
		_ = json.NewEncoder(conn).Encode(map[string]any{"version": 1, "id": q.ID, "type": "result"})
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { socket.Close(); wg.Wait() }()
	for _, args := range [][]string{{"IPHONE", "--screenshot", "--dry-run"}, {"send", "iphone", "--dry-run", "--screenshot"}} {
		var out bytes.Buffer
		err := run(context.Background(), args, forbiddenInput{}, &out, io.Discard)
		want := fmt.Sprintf("Dry run → iphone\n%s  31x17 px  %d bytes\nTotal: %d bytes\n", shotName, len(before), len(before))
		if err != nil || out.String() != want || len(requests) != 0 {
			t.Fatalf("preview: %q, %v", &out, err)
		}
	}
	if err := run(context.Background(), []string{"send", "IPAD", "--screenshot"}, forbiddenInput{}, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	select {
	case q := <-requests:
		if q.Command != "send" || q.Alias != "ipad" || q.Text != "" || len(q.Files) != 1 || q.Files[0] != path {
			t.Fatal("expected the original screenshot as the only attachment")
		}
	default:
		t.Fatal("missing UI request")
	}
	if after, err := os.ReadFile(path); err != nil || !bytes.Equal(before, after) {
		t.Fatal("screenshot removed or changed")
	}
}

func TestScreenshotConflicts(t *testing.T) {
	guardTextClipboard(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_PICTURES_DIR", t.TempDir())
	for want, extra := range map[string][]string{"text": {"--text", ""}, "stdin": {"--stdin"}, "attachment paths": {"other.png"}} {
		args := append([]string{"iphone", "--screenshot"}, extra...)
		err := run(context.Background(), args, forbiddenInput{}, io.Discard, io.Discard)
		if err == nil || !strings.Contains(err.Error(), "screenshot") || !strings.Contains(err.Error(), want) {
			t.Fatalf("%q: %v", args, err)
		}
	}
}
