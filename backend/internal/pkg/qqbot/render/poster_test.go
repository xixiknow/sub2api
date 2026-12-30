package render

import (
	"bytes"
	"fmt"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderPosterEdgeCases(t *testing.T) {
	for i, in := range []PosterInput{
		{SiteName: "Stable AI", Link: "https://example.invalid", Seed: 1},
		{SiteName: strings.Repeat("测试", 30), Code: strings.Repeat("W", 32), Link: "https://example.invalid/register?aff=" + strings.Repeat("W", 32), Seed: 2, Holiday: Spring, Intensity: 3},
	} {
		b, err := RenderPoster(in)
		if err != nil {
			t.Fatalf("%d: %v", i, err)
		}
		assertPNG(t, b)
	}
}

func TestPersonalLandscape(t *testing.T) {
	in := PosterInput{SiteName: "Stable AI", Seed: 32, Code: "TEST", Link: "https://example.invalid/register?aff=TEST"}
	draw := func() []byte {
		t.Helper()
		jpg, err := RenderPosterJPEG(in, 88)
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(jpg))
		if err != nil || cfg.Width != 1080 || cfg.Height != 1620 {
			t.Fatal("invalid output", err, cfg)
		}
		return jpg
	}
	before := draw()
	if !bytes.Equal(before, draw()) {
		t.Fatal("same seed should repeat")
	}
	in.Seed += 3
	if bytes.Equal(before, draw()) {
		t.Fatal("different accounts sharing the same palette need distinct ridges")
	}
	in.Seed -= 3
	in.Holiday = MidAutumn
	if bytes.Equal(before, draw()) {
		t.Fatal("missing full moon")
	}
}

func TestPosterValidation(t *testing.T) {
	if err := ValidatePosterCopy("充值满 ¥100", "赠 $10 站内额度", "新春限定  /  截至 2027.02.12 20:00"); err != nil {
		t.Fatal(err)
	}
	if err := ValidatePosterCopy(strings.Repeat("金", 30), "活动", "截止"); err == nil {
		t.Fatal("must not crop promotion")
	}
}

func TestRenderPosterDemo(t *testing.T) {
	dir := os.Getenv("QQBOT_RENDER_DEMO")
	if dir == "" {
		t.Skip("set QQBOT_RENDER_DEMO to output directory")
	}
	if dir == "1" {
		dir = filepath.Join("..", "..", "..", "..", "tmp", "qqbot-demo")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for i, theme := range []string{"", "", "", MidAutumn, Spring, "", Lantern, Christmas, Qingming, Qixi, DragonBoat, National, NewYear} {
		in := PosterInput{SiteName: "Stable AI", Holiday: theme, Intensity: 2, Domain: "example.invalid", Link: "https://example.invalid/register?aff=K7Q2XM", Code: "K7Q2XM", Seed: []uint64{18, 25, 32, 32, 32, 22, 18, 32, 18, 32, 25, 18, 32}[i]}
		if theme == Spring {
			in.Headline = "充值满 ¥100"
			in.Subline = "赠 $10 站内额度"
			in.Caption = "新春限定  /  截至 2027.02.12 20:00"
		}
		if i == 5 {
			in.Link = "https://example.invalid"
			in.Code = ""
		}
		b, err := RenderPosterJPEG(in, 88)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dir, fmt.Sprintf("poster-%02d.jpg", i)), b, 0644); err != nil {
			t.Fatal(err)
		}
	}
}
