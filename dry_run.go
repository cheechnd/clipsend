package main

import (
	"fmt"
	"image"
	"io"
	"os"
	"strings"

	"clipsend/internal/direct"
	_ "golang.org/x/image/webp"
)

func previewSend(out io.Writer, alias, text string, files []string, clipboardImage bool) error {
	if err := direct.ValidatePayload(text, files); err != nil {
		return err
	}

	// Buffer the summary so a later invalid attachment never leaves a partial preview.
	var summary strings.Builder
	fmt.Fprintf(&summary, "Dry run → %s\n", safeLabel(alias))
	if text != "" {
		runes := []rune(text)
		preview := text
		if len(runes) > 80 {
			preview = string(runes[:80]) + "…"
		}
		fmt.Fprintf(&summary, "Text (%d characters): %q\n", len(runes), preview)
	}
	var total int64
	err := direct.WalkAttachments(files, func(f *os.File, a direct.Attachment) error {
		total += a.Size
		name := safeLabel(a.Name)
		if clipboardImage {
			name = "Clipboard image"
		}
		if cfg, _, err := image.DecodeConfig(f); err == nil {
			fmt.Fprintf(&summary, "%s  %dx%d px  %d bytes\n", name, cfg.Width, cfg.Height, a.Size)
		} else {
			fmt.Fprintf(&summary, "%s  %d bytes\n", name, a.Size)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(files) > 0 && !clipboardImage {
		fmt.Fprintf(&summary, "Total: %d bytes\n", total)
	}
	_, err = io.WriteString(out, summary.String())
	return err
}
