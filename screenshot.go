package main

import (
	"errors"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"clipsend/internal/direct"
)

var screenshotName = regexp.MustCompile(`^screenshot-([0-9]{4}-[0-9]{2}-[0-9]{2}_[0-9]{2}-[0-9]{2}-[0-9]{2})(-.+)?\.png$`)

func screenshotDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	pictures := os.Getenv("XDG_PICTURES_DIR")
	if pictures == "" {
		config, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		data, err := os.ReadFile(filepath.Join(config, "user-dirs.dirs"))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("cannot read XDG Pictures setting: %w", err)
		}
		for line := range strings.Lines(string(data)) {
			key, value, ok := strings.Cut(line, "=")
			if ok && strings.TrimSpace(key) == "XDG_PICTURES_DIR" {
				pictures = strings.Trim(strings.TrimSpace(value), `"`)
				break
			}
		}
	}
	if rest, ok := strings.CutPrefix(pictures, "$HOME/"); ok {
		pictures = filepath.Join(home, rest)
	}
	if !filepath.IsAbs(pictures) {
		pictures = filepath.Join(home, "Pictures")
	}
	return filepath.Join(pictures, "Screenshots"), nil
}

func latestScreenshot(now time.Time) (string, error) {
	dir, err := screenshotDir()
	if err != nil {
		return "", err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("screenshot directory %q is missing; save a screenshot first", dir)
	}
	if err != nil {
		return "", fmt.Errorf("cannot read screenshot directory %q; check permissions", dir)
	}
	var latest os.FileInfo
	for _, entry := range entries {
		match := screenshotName.FindStringSubmatch(entry.Name())
		if match == nil || !entry.Type().IsRegular() {
			continue
		}
		if _, err := time.Parse("2006-01-02_15-04-05", match[1]); err != nil {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return "", fmt.Errorf("cannot inspect screenshot %q; try again", entry.Name())
		}
		if info.Mode().IsRegular() && (latest == nil || info.ModTime().After(latest.ModTime())) {
			latest = info
		}
	}
	if latest == nil {
		return "", fmt.Errorf("no Omarchy screenshots in %q; save a screenshot first", dir)
	}
	if now.Sub(latest.ModTime()) > 5*time.Minute {
		return "", errors.New("latest screenshot is older than 5 minutes; take a new screenshot")
	}

	// Check only the winner before handing its original path to the panel or CLI.
	path := filepath.Join(dir, latest.Name())
	err = direct.WalkAttachments([]string{path}, func(f *os.File, _ direct.Attachment) error {
		_, err := png.DecodeConfig(f)
		return err
	})
	if err != nil {
		return "", fmt.Errorf("cannot read latest screenshot %q; check the file or take a new screenshot: %w", latest.Name(), err)
	}
	return path, nil
}
