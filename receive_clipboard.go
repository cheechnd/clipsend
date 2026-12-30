package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"image"
	_ "image/jpeg"
	"image/png"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"clipsend/internal/direct"
	"github.com/disintegration/imaging"
)

var errNotImage = errors.New("select a supported image")

// Only a newly completed, single-item delivery can replace the clipboard.
func copyReceived(b *direct.Inbox, x *direct.Incoming) string {
	var err error
	switch {
	case x.Text != "" && len(x.Attachments) == 0:
		err = writeClipboard("text/plain;charset=utf-8", strings.NewReader(x.Text))
	case x.Text == "" && len(x.Attachments) == 1:
		err = copyInboxItem(b, x.ID, x.Attachments[0].ID)
	default:
		return ""
	}
	if errors.Is(err, errNotImage) {
		return ""
	}
	if err != nil {
		return "failed"
	}
	return "copied"
}

func writeClipboard(mime string, data io.Reader) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "wl-copy", "--type", mime)
	cmd.Stdin = data
	return cmd.Run()
}

func copyInbox(b *direct.Inbox, transfer, item string) error {
	for _, x := range b.Items() {
		if x.ID == transfer {
			if x.Text != "" && item == "" {
				return writeClipboard("text/plain;charset=utf-8", strings.NewReader(x.Text))
			}
			if len(x.Attachments) != 1 || x.Attachments[0].ID != item {
				return errors.New("select a single supported image")
			}
			return copyInboxItem(b, transfer, item)
		}
	}
	return os.ErrNotExist
}
func copyInboxItem(b *direct.Inbox, transfer, item string) error {
	p, e := b.File(transfer, item)
	if e != nil {
		return e
	}
	f, e := openInboxFile(p)
	if e != nil {
		return e
	}
	defer f.Close()
	// Inspect bytes, not the sender's filename or MIME. Skip large non-images
	// without loading the entire attachment into memory.
	reader := bufio.NewReader(f)
	header, _ := reader.Peek(4096)
	mime, _ := inboxPreviewType(header)
	if !strings.HasPrefix(mime, "image/") {
		return errNotImage
	}
	data, e := io.ReadAll(io.LimitReader(reader, direct.MaxItemBytes+1))
	if e != nil {
		return e
	}
	data, e = imageClipboardPNG(data)
	if e != nil {
		return e
	}
	return writeClipboard("image/png", bytes.NewReader(data))
}

// PNG is the interoperable clipboard representation, including for Codex's
// Wayland image reader. Keep the inbox original unchanged for explicit Save.
func imageClipboardPNG(data []byte) ([]byte, error) {
	if mime, _ := inboxHEIFType(data); mime != "" {
		return heifClipboardPNG(data)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width)*int64(cfg.Height) > 100_000_000 {
		return nil, errors.New("image is not safely decodable")
	}
	switch format {
	case "png":
		return data, nil
	case "jpeg", "gif", "webp", "bmp":
		// Bake the phone camera's EXIF orientation into pixels before losing metadata.
		decoded, err := imaging.Decode(bytes.NewReader(data), imaging.AutoOrientation(true))
		if err != nil {
			return nil, errors.New("image is not safely decodable")
		}
		var encoded bytes.Buffer
		encoder := png.Encoder{CompressionLevel: png.BestSpeed}
		if err := encoder.Encode(&encoded, decoded); err != nil {
			return nil, errors.New("could not prepare clipboard image")
		}
		return encoded.Bytes(), nil
	default:
		return nil, errors.New("unsupported clipboard image format")
	}
}

// Omarchy ships ImageMagick with HEIF support. Force the decoder and first
// frame, and finish conversion before touching the clipboard.
func heifClipboardPNG(data []byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "magick", "-limit", "memory", "512MiB",
		"-limit", "map", "0", "-limit", "disk", "0", "-limit", "list-length", "4",
		"heic:-[0]", "-auto-orient", "-strip", "-depth", "8", "png:-")
	cmd.Stdin = bytes.NewReader(data)
	out, err := cmd.Output()
	if err != nil {
		return nil, errors.New("could not convert HEIF image to PNG")
	}
	if _, err := png.DecodeConfig(bytes.NewReader(out)); err != nil {
		return nil, err
	}
	return out, nil
}
