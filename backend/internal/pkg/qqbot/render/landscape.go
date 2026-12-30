package render

import (
	"image/color"
	"math"
	"math/rand/v2"
)

type mountainPalette struct {
	sky, horizon, mist, rock, paper, ink, muted color.RGBA
	names                                       []string
}

var scenes = []mountainPalette{
	{rgb(0xfdfdfc), rgb(0xeeeeeb), rgb(0xfafbf9), rgb(0x192329), rgb(0xffffff), rgb(0x22282b), rgb(0x52525b), []string{"云隐", "听风", "归岚", "远山", "松间", "清溪", "烟雨", "空山"}},
	{rgb(0xfffdf8), rgb(0xfff6e5), rgb(0xffe5c7), rgb(0x442d28), rgb(0xfffcf7), rgb(0x38271f), rgb(0x654f44), []string{"初阳", "照川", "朝霞", "晴野", "晨曦", "金谷", "映山", "向暖"}},
	{rgb(0x131b29), rgb(0x2c3e56), rgb(0x91a8c2), rgb(0x131f30), rgb(0x141d2a), rgb(0xf9fbff), rgb(0xd0d9e5), []string{"星渡", "望月", "夜航", "星河", "月影", "天际", "银湾", "静夜"}},
}

func fade(t float64) float64 {
	t = max(0, min(1, t))
	return t * t * (3 - 2*t)
}

func shade(a, b color.RGBA, t float64) color.RGBA {
	t = max(0, min(1, t))
	return color.RGBA{uint8(float64(a.R)*(1-t) + float64(b.R)*t + .5), uint8(float64(a.G)*(1-t) + float64(b.G)*t + .5), uint8(float64(a.B)*(1-t) + float64(b.B)*t + .5), 255}
}

// A separate random stream per layer makes the terrain independent of the sky,
// decorations and text. Work in device pixels for fine ridges and paper grain.
func drawMountainScene(c *canvas, in PosterInput) (mountainPalette, string) {
	style := int(in.Seed % uint64(len(scenes)))
	p := scenes[style]
	sky := rand.New(rand.NewPCG(in.Seed, 1))
	name := p.names[sky.IntN(len(p.names))]
	for y := range 1160 {
		col := shade(p.sky, p.horizon, fade(float64(y)/820))
		col = shade(col, p.mist, fade((float64(y)-415)/410)*.9)
		for x := range c.img.Rect.Dx() {
			c.img.SetRGBA(x, y, col)
		}
	}
	c.drawSky(sky, style, in.Holiday)
	g := rand.New(rand.NewPCG(in.Seed, 2))
	center := .26 + .46*g.Float64()
	for i := range 6 {
		c.ridge(g, p, style, i, center)
	}
	mist := noiseGrid(g, 64, 29)
	for y := range c.img.Rect.Dy() {
		for x := range c.img.Rect.Dx() {
			col := p.paper
			if y < 1150 {
				a := fade((float64(y-935) + mist.at(x, y)*19) / 185)
				col = shade(c.img.RGBAAt(x, y), p.paper, a)
				if a < 1 {
					grain := g.IntN(7) - 3
					col.R = uint8(min(255, max(0, int(col.R)+grain)))
					col.G = uint8(min(255, max(0, int(col.G)+grain)))
					col.B = uint8(min(255, max(0, int(col.B)+grain)))
				}
			}
			c.img.SetRGBA(x, y, col)
		}
	}
	c.decorate(in, style)
	return p, name
}

type noiseField struct {
	stepX, stepY, cols int
	values             []float64
}

func noiseGrid(g *rand.Rand, sx, sy int) noiseField {
	n := noiseField{stepX: sx, stepY: sy, cols: 1080/sx + 2}
	n.values = make([]float64, n.cols*(1160/sy+2))
	for i := range n.values {
		n.values[i] = g.NormFloat64()
	}
	return n
}
func (n noiseField) at(x, y int) float64 {
	i := y/n.stepY*n.cols + x/n.stepX
	a, b := fade(float64(x%n.stepX)/float64(n.stepX)), fade(float64(y%n.stepY)/float64(n.stepY))
	v := n.values
	return (v[i]*(1-a)+v[i+1]*a)*(1-b) + (v[i+n.cols]*(1-a)+v[i+n.cols+1]*a)*b
}

// Superimpose increasingly fine contours, then lift the entire baseline away
// from the type area. Clamping individual points would flatten the summits.
func (c *canvas) ridge(g *rand.Rand, p mountainPalette, style, i int, center float64) {
	line := make([]float64, c.img.Rect.Dx())
	ground := []float64{680, 720, 770, 822, 882, 963}[i]
	summit := center + g.Float64()*.42 - .21
	if i == 0 || i > 3 {
		summit = g.Float64()
	}
	width := .15 + g.Float64()*.31
	phase := g.Float64() * 2 * math.Pi
	for x := range line {
		pos := float64(x) / float64(len(line))
		d := math.Abs(pos - summit)
		v := ground + 82 + 35*math.Cos(pos*7+phase)
		switch style {
		case 0:
			v -= 215 * math.Exp(-math.Pow(d/width, 1.38))
		case 1:
			v -= math.Pow(d, .79) * (230 + width*290)
		case 2:
			v -= 235 * max(0, 1-d/width)
		}
		line[x] = v
	}
	amplitude := 26 + g.Float64()*17
	for step := 148; step >= 1; step /= 2 {
		a, b := g.NormFloat64(), g.NormFloat64()
		for x := range line {
			if x%step == 0 {
				a, b = b, g.NormFloat64()
			}
			line[x] += amplitude * (a + (b-a)*float64(x%step)/float64(step))
		}
		amplitude *= .61
	}
	peak := line[0]
	for _, v := range line {
		peak = min(peak, v)
	}
	shift := max(0, []float64{580, 595, 624, 667, 700, 762}[i]-peak)
	fog, fine, texture := noiseGrid(g, 183, 54), noiseGrid(g, 53, 14), noiseGrid(g, 17, 25)
	// Follow the broad slope, not each jagged edge, so mist flows across
	// neighboring peaks rather than forming vertical streaks.
	prefix := make([]float64, len(line)+1)
	for x, h := range line {
		prefix[x+1] = prefix[x] + h
	}
	strength := []float64{.15, .26, .40, .58, .79, .98}[i]
	for x, h := range line {
		h += shift
		left, right := max(0, x-55), min(len(line), x+56)
		slope := (prefix[right]-prefix[left])/float64(right-left) + shift
		for y := int(h); y < 1150; y++ {
			dy := float64(y) - h
			haze := fade((float64(y) - .82*slope - .18*h + fog.at(x, y)*23 + fine.at(x, y)*10) / (130 + float64(i)*20))
			tone := (strength + texture.at(x, y)*.034 + g.NormFloat64()*.026) * (1 - .74*haze)
			col := shade(p.mist, p.rock, tone)
			if dy < 0 {
				c.blend(x, y, col, 1+dy)
			} else {
				c.img.SetRGBA(x, y, col)
			}
		}
	}
}

func (c *canvas) drawSky(g *rand.Rand, style int, holiday string) {
	if style == 2 {
		for range 510 {
			x, y := g.Float64()*posterW, 75+g.Float64()*296
			if x < 425 && y > 94 && y < 293 {
				continue
			}
			r := .4 + g.Float64()*g.Float64()*1.43
			c.roundRectA(x-r, y-r, r*2, r*2, r, colCard, .4+g.Float64()*.6)
		}
	}
	if holiday != "" {
		return
	}
	x := 450 + g.Float64()*36
	switch style {
	case 0:
		for i := range 5 {
			xx, yy := x-27+float64(i)*14, 248-g.Float64()*31
			span := 5 + g.Float64()*6
			for j := -10; j <= 10; j++ {
				t := float64(j) / 10
				c.circle(xx+span*t, yy-span*(.4*math.Sqrt(math.Abs(t))+.12*t), .82-.45*math.Abs(t), rgb(0x39454b))
			}
		}
	case 1:
		y := 251 + g.Float64()*49
		c.softBlob(x, y, 85, rgb(0xffbf75), .55)
		c.circle(x, y, 31+g.Float64()*10, rgb(0xfba45d))
	case 2:
		y := 157 + g.Float64()*76
		c.softBlob(x, y, 66, rgb(0xb7d6ff), .25)
		r := 18 + g.Float64()*8
		for py := int((y - r) * scale); py < int((y+r)*scale); py++ {
			for px := int((x - r) * scale); px < int((x+r)*scale); px++ {
				dx, dy := float64(px)-x*scale, float64(py)-y*scale
				alpha := min(r*scale-math.Hypot(dx, dy), math.Hypot(dx-r*.7, dy+r*.6)-r*1.82)
				c.blend(px, py, rgb(0xf1f6ff), alpha+.5)
			}
		}
	}
}
