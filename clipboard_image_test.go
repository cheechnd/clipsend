package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func TestClipboardPNGPreservesPNGAndRejectsInvalid(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	source.Set(1, 1, color.NRGBA{R: 255, A: 128})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, source); err != nil {
		t.Fatal(err)
	}
	got, err := imageClipboardPNG(encoded.Bytes())
	if err != nil || !bytes.Equal(got, encoded.Bytes()) {
		t.Fatal("PNG should retain its exact bytes")
	}
	for _, invalid := range [][]byte{nil, []byte("not an image"), []byte{0xff, 0xd8, 0xff}} {
		if _, err := imageClipboardPNG(invalid); err == nil {
			t.Fatal("accepted an invalid image")
		}
	}
}

func TestClipboardJPEGPreservesPixelsAndCameraOrientation(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			source.Set(x, y, color.NRGBA{R: uint8(70 * x), G: uint8(110 * y), B: uint8(40 * (x + y)), A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, source, &jpeg.Options{Quality: 100}); err != nil {
		t.Fatal(err)
	}
	original, err := jpeg.Decode(bytes.NewReader(encoded.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	for orientation := 1; orientation <= 8; orientation++ {
		t.Run(string(rune('0'+orientation)), func(t *testing.T) {
			// A real JPEG APP1/Exif TIFF directory, independent of the conversion library.
			exif := []byte{'E', 'x', 'i', 'f', 0, 0, 'I', 'I', 42, 0, 8, 0, 0, 0, 1, 0, 0x12, 0x01, 3, 0, 1, 0, 0, 0, byte(orientation), 0, 0, 0, 0, 0, 0, 0}
			header := []byte{0xff, 0xe1, 0, 0}
			binary.BigEndian.PutUint16(header[2:], uint16(len(exif)+2))
			data := append([]byte(nil), encoded.Bytes()[:2]...)
			data = append(data, header...)
			data = append(data, exif...)
			data = append(data, encoded.Bytes()[2:]...)
			before := append([]byte(nil), data...)
			copied, err := imageClipboardPNG(data)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(data, before) {
				t.Fatal("original JPEG changed")
			}
			actual, err := png.Decode(bytes.NewReader(copied))
			if err != nil {
				t.Fatalf("Copy is not PNG: %v", err)
			}
			w, h := 3, 2
			dw, dh := w, h
			if orientation >= 5 {
				dw, dh = h, w
			}
			if actual.Bounds() != image.Rect(0, 0, dw, dh) {
				t.Fatalf("wrong oriented dimensions: %v", actual.Bounds())
			}
			for y := 0; y < h; y++ {
				for x := 0; x < w; x++ {
					dx, dy := x, y
					switch orientation {
					case 2:
						dx = w - 1 - x
					case 3:
						dx, dy = w-1-x, h-1-y
					case 4:
						dy = h - 1 - y
					case 5:
						dx, dy = y, x
					case 6:
						dx, dy = h-1-y, x
					case 7:
						dx, dy = h-1-y, w-1-x
					case 8:
						dx, dy = y, w-1-x
					}
					want := color.NRGBAModel.Convert(original.At(x, y))
					got := color.NRGBAModel.Convert(actual.At(dx, dy))
					if got != want {
						t.Fatalf("pixel (%d,%d): got %v want %v", dx, dy, got, want)
					}
				}
			}
		})
	}
}
