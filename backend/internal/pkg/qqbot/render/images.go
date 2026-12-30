package render

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"strings"
	"sync"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// wordmark.png is the alpha channel of the site's static Stable AI wordmark.
//
//go:embed wordmark.png
var wordmarkPNG []byte

var wordmark = sync.OnceValue(func() *image.Alpha {
	src, _, err := image.Decode(bytes.NewReader(wordmarkPNG))
	if err != nil {
		panic(err)
	}
	mask := image.NewAlpha(image.Rect(0, 0, 315, 57))
	for y := range 57 {
		for x := range 315 {
			r, _, _, _ := src.At(2*x, 2*y).RGBA()
			mask.SetAlpha(x, y, color.Alpha{A: uint8(r >> 8)})
		}
	}
	return mask
})

// DecodeImage accepts a site logo, never a remote URL.
func DecodeImage(data []byte) image.Image {
	if len(data) == 0 || len(data) > 2<<20 {
		return nil
	}
	if bytes.HasPrefix(data, []byte("data:")) {
		head, raw, ok := strings.Cut(string(data), ",")
		if !ok || !strings.HasSuffix(head, ";base64") {
			return nil
		}
		var err error
		data, err = base64.StdEncoding.DecodeString(raw)
		if err != nil {
			return nil
		}
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 4096 || cfg.Height > 4096 || cfg.Width*cfg.Height > 8<<20 {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	return img
}

func (c *canvas) brand(name string, logo image.Image, ink color.RGBA) {
	if logo == nil {
		mask := wordmark()
		if name == "Stable AI" {
			draw.DrawMask(c.img, image.Rect(77, 70, 392, 127), image.NewUniform(ink), image.Point{}, mask, image.Point{}, draw.Over)
			return
		}
		draw.DrawMask(c.img, image.Rect(77, 70, 149, 127), image.NewUniform(ink), image.Point{}, mask, image.Point{}, draw.Over)
	} else {
		c.roundRect(36, 31, 40, 40, 9, colCard)
		b := logo.Bounds()
		k := 72.0 / float64(max(b.Dx(), b.Dy()))
		w, h := max(1, int(k*float64(b.Dx()))), max(1, int(k*float64(b.Dy())))
		r := image.Rect(0, 0, w, h).Add(image.Pt(112-w/2, 102-h/2))
		xdraw.CatmullRom.Scale(c.img, r, logo, b, xdraw.Over, nil)
	}
	c.text(85, c.baseline(31, 40, true, 26), c.truncate(name, true, 26, 214), true, 26, ink)
}
