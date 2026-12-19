package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestDryRun(t *testing.T) {
	base, _, devices := pairedFixture(t)
	var wg sync.WaitGroup
	socket, _, err := startUISocket(filepath.Join(base, "clipsend-native"), &wg, func(q uiRequest, conn net.Conn) {
		t.Errorf("dry run sent %q to the UI", q.Command)
		conn.Close()
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { socket.Close(); wg.Wait() }()

	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	picture := filepath.Join(base, "my photo.png")
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewRGBA(image.Rect(0, 0, 17, 23))); err != nil {
		t.Fatal(err)
	}
	note := filepath.Join(base, "notes.txt")
	for path, content := range map[string][]byte{picture: data.Bytes(), note: []byte("abc")} {
		if err := os.WriteFile(path, content, 0600); err != nil {
			t.Fatal(err)
		}
	}
	check := func(stdin string, args ...string) string {
		t.Helper()
		var out, stderr bytes.Buffer
		if err := run(context.Background(), args, strings.NewReader(stdin), &out, &stderr); err != nil {
			t.Fatal(err)
		}
		if stderr.Len() != 0 || strings.Contains(out.String(), devices[0].Secret) {
			t.Fatal("unexpected diagnostics or credential in preview")
		}
		return out.String()
	}
	t.Run("explicit inputs", func(t *testing.T) {
		guardTextClipboard(t)
		long := strings.Repeat("雪", 80)
		if got := check("", "IPHONE", "--dry-run", "--text", long+"hidden"); got != "Dry run → iphone\nText (86 characters): \""+long+"…\"\n" {
			t.Fatalf("text preview %q", got)
		}
		if got := check("a\n✓", "send", "ipad", "--stdin", "--dry-run"); got != "Dry run → ipad\nText (3 characters): \"a\\n✓\"\n" {
			t.Fatalf("stdin preview %q", got)
		}
		got := check("", "send", "ipad", "--dry-run", picture, note)
		want := fmt.Sprintf("Dry run → ipad\nmy photo.png  17x23 px  %d bytes\nnotes.txt  3 bytes\nTotal: %d bytes\n", data.Len(), data.Len()+3)
		if got != want {
			t.Fatalf("files preview %q, want %q", got, want)
		}
	})
	t.Run("clipboard", func(t *testing.T) {
		t.Setenv("PATH", base)
		t.Setenv("PNG_FILE", picture)
		script := `#!/bin/sh
case "$3" in
  text) [ "$IMAGE" = yes ] && exit 1; printf 'café' ;;
  image/png) /bin/cat "$PNG_FILE" ;;
  *) exit 1 ;;
esac
`
		if err := os.WriteFile(filepath.Join(base, "wl-paste"), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
		t.Setenv("IMAGE", "no")
		if got := check("", "iphone", "--dry-run"); got != "Dry run → iphone\nText (4 characters): \"café\"\n" {
			t.Fatalf("clipboard preview %q", got)
		}
		t.Setenv("IMAGE", "yes")
		got := check("", "send", "ipad", "--dry-run")
		if got != fmt.Sprintf("Dry run → ipad\nClipboard image  17x23 px  %d bytes\n", data.Len()) {
			t.Fatalf("image preview %q", got)
		}
	})
	if entries, err := os.ReadDir(tmp); err != nil || len(entries) != 0 {
		t.Fatalf("unexpected temporary files %v: %v", entries, err)
	}
}

func TestDryRunValidation(t *testing.T) {
	guardTextClipboard(t)
	base, _, _ := pairedFixture(t)
	file := filepath.Join(base, "large")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(file, 128<<20); err != nil {
		t.Fatal(err)
	}
	link := file + ".link"
	if err := os.Symlink(file, link); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"unknown", "--dry-run", "--text", "test"}, "not paired"},
		{[]string{"ipad", "--dry-run", "--text", ""}, "empty"},
		{[]string{"ipad", "--dry-run", "--stdin"}, "empty"},
		{[]string{"ipad", "--dry-run", "--text", strings.Repeat("雪", 22000)}, "64,000"},
		{[]string{"ipad", "--dry-run", "--text", "a", file}, "cannot be combined"},
		{[]string{"iphone", "--dry-run", base}, "regular file"},
		{[]string{"iphone", "--dry-run", file, link}, "safely opened"},
		{[]string{"iphone", "--dry-run", file, file, file}, "256 MiB"},
		{append([]string{"ipad", "--dry-run"}, make([]string, 17)...), "16 attachments"},
	} {
		var out bytes.Buffer
		err := run(context.Background(), tc.args, strings.NewReader(""), &out, &out)
		if err == nil || !strings.Contains(err.Error(), tc.want) || out.Len() != 0 {
			t.Errorf("want %q without preview, got %v and %q", tc.want, err, &out)
		}
	}
}
