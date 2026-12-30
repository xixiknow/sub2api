package render

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	"golang.org/x/image/font"
)

type PosterInput struct {
	SiteName  string
	Logo      image.Image
	Domain    string
	Link      string
	Code      string
	Seed      uint64
	Headline  string
	Subline   string
	Caption   string
	Holiday   string
	Intensity int
}

const (
	posterW      = 540.0
	posterH      = 810.0
	titleWidth   = 362.0
	captionWidth = 368.0
)

// ValidatePosterCopy uses the same embedded fonts and safe area as the final JPEG.
// Reject missing glyphs and overflow rather than dropping a price or date.
func ValidatePosterCopy(title, subline, caption string) error {
	if err := loadFonts(); err != nil {
		return err
	}
	c := newCanvas(1, 1, colCard)
	for _, row := range []struct {
		line        string
		size, width float64
		bold        bool
	}{
		{title, 30, titleWidth, true}, {subline, 30, titleWidth, true}, {caption, 14, captionWidth, false},
	} {
		face := c.face(row.bold, row.size)
		for _, ch := range row.line {
			if _, ok := face.GlyphAdvance(ch); !ok {
				return fmt.Errorf("海报字体不支持字符 %q", ch)
			}
		}
		if float64(font.MeasureString(face, row.line))/64/scale > row.width {
			return fmt.Errorf("海报文案过长，请缩短：%s", row.line)
		}
	}
	return nil
}

func RenderPoster(in PosterInput) ([]byte, error) {
	c, err := renderPoster(in)
	if err != nil {
		return nil, err
	}
	return c.png()
}

func RenderPosterJPEG(in PosterInput, quality int) ([]byte, error) {
	c, err := renderPoster(in)
	if err != nil {
		return nil, err
	}
	return c.jpeg(quality)
}

func (c *canvas) fitSize(s string, bold bool, preferred, width float64) float64 {
	w := c.measure(s, bold, preferred)
	if w <= width {
		return preferred
	}
	return max(1, math.Floor(preferred*width/w*2)/2)
}

func renderPoster(in PosterInput) (*canvas, error) {
	if err := loadFonts(); err != nil {
		return nil, err
	}
	matrix, err := qrMatrix(in.Link)
	if err != nil {
		return nil, err
	}
	if in.SiteName == "" || in.SiteName == "Sub2API" {
		in.SiteName = "Stable AI"
	}
	if in.Headline == "" {
		in.Headline = "一把密钥，"
		in.Subline = "连接主流 AI 模型。"
		in.Caption = "Claude    /    GPT    /    Gemini"
	}
	c := newCanvas(posterW, posterH, colCard)
	// Campaign copy has already passed width checks. Unbounded custom site
	// names and subtitles must remain readable too.
	in.Subline = c.truncate(in.Subline, true, 30, titleWidth)
	in.Caption = c.truncate(in.Caption, false, 14, captionWidth)
	pal, name := drawMountainScene(c, in)
	c.brand(in.SiteName, in.Logo, pal.ink)
	label := "好友邀请"
	if in.Code == "" {
		label = "站点推荐"
	}
	c.textRight(504, 58, label, false, 18, pal.muted)
	c.hline(369, 51, 37, pal.muted)
	c.textRight(354, 58, name, true, 18, pal.ink)
	size := min(c.fitSize(in.Headline, true, 48, titleWidth), c.fitSize(in.Subline, true, 48, titleWidth))
	c.text(38, c.baseline(103, 64, true, size), in.Headline, true, size, pal.ink)
	c.text(38, c.baseline(165, 64, true, size), in.Subline, true, size, pal.ink)
	captionSize := c.fitSize(in.Caption, false, 18, captionWidth)
	c.text(39, c.baseline(249, 36, false, captionSize), in.Caption, false, captionSize, pal.muted)
	c.posterFooter(in, matrix, pal.ink, pal.muted)
	return c, nil
}

func (c *canvas) posterFooter(in PosterInput, matrix [][]bool, ink, muted color.RGBA) {
	// A whole number of device pixels per module and at least 4 modules of quiet zone.
	n := len(matrix)
	module := int(438 / (n + 8))
	side := float64(module*n) / scale
	c.roundRect(296, 569, 226, 226, 12, colCard)
	c.drawQR(409-side/2, 682-side/2, side, matrix, rgb(0x0c0d0f))
	if in.Code == "" {
		c.text(38, 657, "长按识别二维码", true, 28, ink)
		c.text(38, 701, "访问官网", true, 28, ink)
	} else {
		c.text(38, 617, "长按识别二维码注册", true, 24, ink)
		c.text(38, 670, "注册邀请码", false, 17, muted)
		// Affiliate codes are ASCII, up to 32 characters.
		lines := []string{in.Code}
		if len(in.Code) > 16 {
			cut := (len(in.Code) + 1) / 2
			lines = []string{in.Code[:cut], in.Code[cut:]}
		}
		size := 38.0
		for _, s := range lines {
			size = min(size, c.fitSize(s, true, 38, 245))
		}
		for i, s := range lines {
			c.text(38, c.baseline(679+float64(i)*30, 60/float64(len(lines)), true, size), s, true, size, ink)
		}
	}
	c.text(38, 769, c.truncate(strings.TrimSpace(in.Domain), false, 16, 244), false, 16, muted)
}
