package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"clipsend/internal/direct"
)

func TestClipboardOnReceive(t *testing.T) {
	_, store, devices := pairedFixture(t)
	dir := t.TempDir()
	b, err := direct.NewInbox(filepath.Join(dir, "inbox"))
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	var output bytes.Buffer
	handler := receiveHandler(store, b, &uiWriter{w: bufio.NewWriter(&output)})
	t.Setenv("PATH", dir)
	t.Setenv("CLIP", filepath.Join(dir, "clipboard"))
	if err := os.WriteFile(filepath.Join(dir, "wl-copy"), []byte(`#!/bin/sh
[ "$1" = "--type" ] || exit 1
printf '%s' "$2" > "$CLIP.type"
[ "$FAIL" = yes ] && exit 1
/bin/cat > "$CLIP"
`), 0700); err != nil {
		t.Fatal(err)
	}
	var shot, photo bytes.Buffer
	im := image.NewRGBA(image.Rect(0, 0, 7, 11))
	if err := png.Encode(&shot, im); err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(&photo, im, nil); err != nil {
		t.Fatal(err)
	}
	for i, tc := range []struct {
		name, text string
		files      [][]byte
		status     string
	}{
		{"text", "Unicode ✓\nline 2\n", nil, "copied"},
		{"url", "https://example.test/a?b=1&c=2", nil, "copied"},
		{"screenshot", "", [][]byte{shot.Bytes()}, "copied"},
		{"photo", "", [][]byte{photo.Bytes()}, "copied"},
		{"file", "", [][]byte{[]byte("%PDF-1.4")}, ""},
		{"mixed", "caption", [][]byte{shot.Bytes()}, ""},
		{"two images", "", [][]byte{shot.Bytes(), photo.Bytes()}, ""},
		{"failure", "still delivered", nil, "failed"},
		{"broken image", "", [][]byte{[]byte("\x89PNG\r\n\x1a\ninvalid")}, "failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dev := devices[i%len(devices)]
			t.Setenv("FAIL", "no")
			if tc.name == "failure" {
				t.Setenv("FAIL", "yes")
			}
			clip := filepath.Join(dir, tc.name)
			t.Setenv("CLIP", clip)
			var attachments []direct.IncomingAttachment
			for j, data := range tc.files {
				attachments = append(attachments, direct.IncomingAttachment{ID: fmt.Sprintf("file%d", j), MIME: "application/octet-stream", Name: "file", Size: int64(len(data)), SHA256: fmt.Sprintf("%x", sha256.Sum256(data))})
			}
			x, err := b.Create(dev.ID, tc.text, attachments)
			if err != nil {
				t.Fatal(err)
			}
			for j, data := range tc.files {
				if err := b.Put(x.ID, attachments[j].ID, bytes.NewReader(data)); err != nil {
					t.Fatal(err)
				}
			}
			complete := func(want int) {
				req := httptest.NewRequest("POST", "/v1/incoming/"+x.ID+"/complete", nil)
				req.Header.Set("Authorization", "Bearer "+dev.Secret)
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, req)
				if w.Code != want {
					t.Fatalf("completion returned %d, want %d", w.Code, want)
				}
			}
			output.Reset()
			complete(204)
			var e struct{ Clipboard, TransferID, Alias string }
			if err := json.Unmarshal(output.Bytes(), &e); err != nil || e.Clipboard != tc.status || e.TransferID != x.ID || e.Alias != dev.Alias {
				t.Fatalf("unexpected receive event %+v: %v", e, err)
			}
			items := b.Items()
			if len(items) != 1 || items[0].Text != tc.text || len(items[0].Attachments) != len(tc.files) {
				t.Fatal("delivery missing from Inbox")
			}
			for j, a := range attachments {
				path, err := b.File(x.ID, a.ID)
				if err != nil {
					t.Fatal(err)
				}
				got, err := os.ReadFile(path)
				if err != nil || !bytes.Equal(got, tc.files[j]) {
					t.Fatal("Inbox original changed")
				}
			}
			mime, err := os.ReadFile(clip + ".type")
			if tc.status == "" || tc.name == "broken image" {
				if !os.IsNotExist(err) {
					t.Fatal("unexpected clipboard access")
				}
			} else if tc.status == "copied" {
				got, err := os.ReadFile(clip)
				if err != nil {
					t.Fatal(err)
				}
				if tc.text != "" {
					if string(mime) != "text/plain;charset=utf-8" || string(got) != tc.text {
						t.Fatal("plain text changed")
					}
				} else {
					cfg, err := png.DecodeConfig(bytes.NewReader(got))
					if err != nil || string(mime) != "image/png" || cfg.Width != 7 || cfg.Height != 11 {
						t.Fatal("expected PNG bytes")
					}
					if tc.name == "screenshot" && !bytes.Equal(got, shot.Bytes()) {
						t.Fatal("screenshot changed")
					}
				}
			}
			output.Reset()
			complete(409)
			if output.Len() != 0 {
				t.Fatal("repeat completion triggered a new receipt")
			}
			if err := b.Clear(x.ID); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestClipboardHEIC(t *testing.T) {
	if _, err := exec.LookPath("magick"); err != nil {
		t.Skip("ImageMagick unavailable")
	}
	data, err := exec.Command("magick", "-size", "12x8", "xc:blue", "heic:-").Output()
	if err != nil {
		t.Skip("HEIC encoder unavailable")
	}
	got, err := imageClipboardPNG(data)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(got))
	if err != nil || cfg.Width != 12 || cfg.Height != 8 {
		t.Fatal("expected converted PNG")
	}
}
