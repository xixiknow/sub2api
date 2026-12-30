package render

import (
	"image/color"
	"math"
	"math/rand/v2"
)

const (
	Spring     = "spring"
	Lantern    = "lantern"
	Qingming   = "qingming"
	DragonBoat = "dragon_boat"
	Qixi       = "qixi"
	MidAutumn  = "mid_autumn"
	National   = "national"
	Christmas  = "christmas"
	NewYear    = "new_year"
)

func KnownHoliday(theme string) bool {
	switch theme {
	case Spring, Lantern, Qingming, DragonBoat, Qixi, MidAutumn, National, Christmas, NewYear:
		return true
	}
	return false
}

func (c *canvas) softBlob(x, y, r float64, col color.RGBA, opacity float64) {
	for py := int((y - r) * scale); py < int((y+r)*scale); py++ {
		for px := int((x - r) * scale); px < int((x+r)*scale); px++ {
			d := math.Hypot(float64(px)/scale-x, float64(py)/scale-y) / r
			if d < 1 {
				c.blend(px, py, col, opacity*fade(1-d))
			}
		}
	}
}
func (c *canvas) stroke(x, y, endX, endY, r float64, col color.RGBA) {
	n := max(1, int(math.Hypot(endX-x, endY-y)*scale))
	for step := 0; step <= n; step++ {
		t := float64(step) / float64(n)
		c.circle(x+(endX-x)*t, y+(endY-y)*t, r, col)
	}
}

// Decorations occupy the right sky and a band above the QR, never the text boxes.
func (c *canvas) decorate(in PosterInput, style int) {
	if in.Holiday == "" {
		return
	}
	g := rand.New(rand.NewPCG(in.Seed, 4))
	night := style == 2
	power := max(1, min(3, in.Intensity))
	gold := rgb(0xffd780)
	if !night {
		gold = rgb(0xe98d38)
	}
	switch in.Holiday {
	case Spring:
		c.redLantern(469, 151, 40+float64(power)*2)
		if power > 1 && c.measure(in.Headline, true, 48) < 308 {
			c.redLantern(379, 114, 22)
		}
		if night {
			c.bursts(g, power)
		} else {
			c.sprig(g, rgb(0xbd4141), power, true)
		}
	case Lantern, MidAutumn:
		if !night && in.Holiday == MidAutumn {
			c.sprig(g, rgb(0xd8a23c), power, true)
		} else {
			c.softBlob(467, 151, 87, rgb(0xffbc56), .37)
			c.circle(467, 151, 45, rgb(0xffe6ab))
			c.softBlob(458, 131, 42, rgb(0xfffff3), .73)
		}
		for range power * 5 {
			x, y, w := 24+g.Float64()*492, 310+g.Float64()*148, 4+g.Float64()*10
			c.softBlob(x, y, w*2.4, gold, .7)
			c.roundRect(x-w/2, y-w*.62, w, w*1.24, w*.22, rgb(0xff9b41))
			c.softBlob(x, y+w*.19, w*.65, colCard, .98)
		}
	case National, NewYear:
		c.bursts(g, power)
		if in.Holiday == National {
			c.redLantern(470, 151, 44)
		} else {
			c.star(465, 160, 29, gold)
		}
	case Qixi:
		for range power * 58 {
			t := g.Float64()
			c.circle(20+500*t, 402-77*math.Sin(math.Pi*t)+g.NormFloat64()*10, .3+g.Float64(), gold)
		}
		c.star(444, 138, 17, gold)
		c.star(487, 178, 12, gold)
	case Christmas:
		c.star(466, 151, 21, gold)
		for range power * 43 {
			x, y := g.Float64()*540, 303+g.Float64()*177
			c.circle(x, y, .6+g.Float64()*2, colCard)
		}
	case DragonBoat, Qingming:
		c.sprig(g, rgb(0x577d63), power, false)
		if in.Holiday == Qingming {
			for range power * 31 {
				x, y := g.Float64()*540, 312+g.Float64()*125
				c.stroke(x, y, x-2, y+10, .47, rgb(0xbacccc))
			}
		}
	}
}

func (c *canvas) star(x, y, r float64, col color.RGBA) {
	c.softBlob(x, y, r*2, col, .45)
	for i := range 8 {
		t := float64(i) * math.Pi / 4
		span := r
		if i%2 != 0 {
			span *= .5
		}
		c.stroke(x, y, x+span*math.Cos(t), y+span*math.Sin(t), 1.2, col)
	}
	c.circle(x, y, r*.22, col)
}

func (c *canvas) bursts(g *rand.Rand, power int) {
	for i := range power + 1 {
		x := (float64(i)+.5)*540/float64(power+1) + g.Float64()*20 - 10
		r := 33 + g.Float64()*27
		y := 364 + g.Float64()*53
		c.softBlob(x, y, r, rgb(0xffaa62), .23)
		for range 51 {
			a, l := 2*math.Pi*g.Float64(), r*(.59+g.Float64()*.36)
			col := shade(rgb(0xff6747), rgb(0xffeb99), g.Float64())
			for j := range 26 {
				t := .15 + .035*float64(j)
				px, py := x+math.Cos(a)*l*t, y+math.Sin(a)*l*t+l*.14*t*t
				c.roundRectA(px, py, 1.2, 1.2, .6, col, t)
				if j == 25 {
					c.circle(px, py, 1.05, col)
				}
			}
		}
	}
}
func (c *canvas) redLantern(x, y, r float64) {
	gold := rgb(0xffd277)
	red := rgb(0xd33521)
	c.softBlob(x, y, r*1.8, rgb(0xfb4931), .37)
	c.stroke(x, 72, x, y-r*.8, .63, gold)
	c.roundRect(x-r*.08, y+r*.83, r*.16, r*.72, 1, red)
	c.circle(x, y+r*.93, r*.09, gold)
	c.roundRect(x-r*.26, y-r*.82, r*.52, r*1.64, 2, gold)
	for j := -int(r * 1.4); j <= int(r*1.4); j++ {
		dy := float64(j) / 2
		width := r * math.Sqrt(1-math.Pow(dy/(r*.71), 2))
		c.roundRect(x-width, y+dy, 2*width, .5, 0, red)
		for k := -3; k <= 3; k++ {
			c.circle(x+float64(k)*width*.32, y+dy, .53, gold)
		}
	}
	c.softBlob(x, y, r*.84, rgb(0xffae43), .62)
}
func (c *canvas) sprig(g *rand.Rand, col color.RGBA, power int, flower bool) {
	for j := range power + 1 {
		x, y := 540., 342.+float64(j)*20
		dx, dy := -8-g.Float64()*6, -4+g.Float64()*10
		if !flower && j == 0 {
			x, y = 530, 112
			dx, dy = -9, 2+g.Float64()*6
		}
		for i := range 9 {
			c.stroke(x, y, x+dx, y+dy, 1.1, rgb(0x675749))
			x += dx
			y += dy
			if i%2 == 0 {
				continue
			}
			if flower {
				for k := range 5 {
					a := math.Pi * 2 * float64(k) / 5
					c.circle(x+math.Cos(a)*4, y+math.Sin(a)*4, 3.4, col)
				}
				c.circle(x, y, 1.6, rgb(0xffde76))
			} else {
				for n := range 2 {
					c.stroke(x, y, x-12, y+float64(n*2-1)*11, 2, col)
				}
			}
		}
	}
}
