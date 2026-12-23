package main

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"strings"

	"github.com/disintegration/imageorient"
	"github.com/gen2brain/heic"
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	maxPhotoBytes = 12 << 20
	maxPhotoEdge  = 1600
)

func init() {
	heic.ForceWasmMode = true
}

func preparePhoto(raw []byte) ([]byte, error) {
	if len(raw) == 0 {
		return nil, errors.New("that photo is empty")
	}
	if len(raw) > maxPhotoBytes {
		return nil, errors.New("that photo is too large")
	}
	w, h, err := photoSize(raw)
	if err != nil || w < 1 || h < 1 || w > 12000 || h > 12000 || w*h > 52000000 {
		if err == nil {
			return nil, errors.New("that photo is too large")
		}
		return nil, errors.New("use a JPEG, PNG, WebP, or iPhone HEIC photo")
	}
	img, err := decodePhoto(raw)
	if err != nil {
		return nil, errors.New("use a JPEG, PNG, WebP, or iPhone HEIC photo")
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, fitEdge(img, maxPhotoEdge), &jpeg.Options{Quality: 85}); err != nil {
		return nil, errors.New("could not prepare that photo")
	}
	return buf.Bytes(), nil
}

func photoSize(raw []byte) (int, int, error) {
	if isHEIC(raw) {
		cfg, err := heic.DecodeConfig(bytes.NewReader(raw))
		return cfg.Width, cfg.Height, err
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	return cfg.Width, cfg.Height, err
}

func decodePhoto(raw []byte) (image.Image, error) {
	if isHEIC(raw) {
		return heic.Decode(bytes.NewReader(raw))
	}
	img, _, err := imageorient.Decode(bytes.NewReader(raw))
	return img, err
}

func isHEIC(raw []byte) bool {
	n := len(raw)
	if n > 64 {
		n = 64
	}
	head := string(raw[:n])
	for _, brand := range []string{"ftypheic", "ftypheix", "ftyphevc", "ftyphevx", "ftypmif1", "ftypmsf1", "ftypheim", "ftypheis"} {
		if strings.Contains(head, brand) {
			return true
		}
	}
	return false
}

func fitEdge(src image.Image, edge int) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 1 || h < 1 || (w <= edge && h <= edge) {
		return src
	}
	nw, nh := edge, h*edge/w
	if h > w {
		nh = edge
		nw = w * edge / h
	}
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, b, xdraw.Over, nil)
	return dst
}
