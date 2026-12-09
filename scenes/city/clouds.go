package city

import (
	"math"

	"github.com/sorokin-vladimir/vicus/internal/grid"
)

// Clouds are simple shapes, the way one draws them by hand: a wide flat base
// with two to four rounded tops, a flat bottom, a lit top and a shaded
// underside. Each deck holds a row of slots across a sky wider than the
// window; the cloud cover decides how many slots hold a cloud and how big it
// is. As the sky closes, a sheet spreads behind them until it is overcast.

// cloudDeck is one layer of clouds.
type cloudDeck struct {
	name        string
	key         uint64
	top, bottom float64 // share of the sky's height the clouds' bases fall in
	slot        int     // pixels of sky per cloud slot
	minW, maxW  float64 // cloud width in pixels, at light and at full cover
	height      float64 // cloud height as a share of its width
	drift       float64 // pixels a second at full wind
	opacity     float64
}

// Two decks: a high one of small, thin, slow clouds and a low one of big,
// thick, faster ones. Both lie behind the far row of buildings.
var cloudDecks = []cloudDeck{
	{name: "clouds-high", key: 301, top: 0.10, bottom: 0.32, slot: 30, minW: 14, maxW: 28, height: 0.28, drift: 0.6, opacity: 0.55},
	{name: "clouds-low", key: 302, top: 0.30, bottom: 0.58, slot: 42, minW: 22, maxW: 44, height: 0.34, drift: 1.2, opacity: 0.92},
}

const (
	cloudCalm   = 0.15 // drift share at no wind: clouds never stand quite still
	cloudSkyEnd = 0.85 // share of the height where the sky ends, well behind the buildings
	cloudMargin = 40   // pixels of sky beyond each side of the window, so clouds drift in and out
	cloudLevel  = 0.3  // where the puffs' summed body becomes cloud
	cloudFade   = 0.7  // body range over which the edge fades in: soft, not a rim
	cloudRough  = 0.9  // how much small noise roughens the outline
	cloudGrain  = 5.0  // pixels per noise cell across; half that down
)

// puff is one ellipse of a cloud, relative to the cloud's base centre.
type puff struct{ dx, dy, rx, ry float64 }

// drawClouds paints the sheet and the decks over the sky. They move on the
// ambient tick by whole pixels, so a drifting sky costs a redraw now and then,
// not a frame rate.
func (s *Scene) drawClouds(c *grid.Canvas, lk *look) {
	cover := lk.t.Weather.Cloud
	if cover <= 0.05 {
		return
	}
	ph := s.h * 2
	skyEnd := int(cloudSkyEnd * float64(ph))
	nl := s.nightLightOf(lk)

	// The sheet: from a high veil to a closed grey ceiling. It veils what is
	// painted under it, so a thin one lets the moon through.
	if sheet := smooth((cover - 0.6) / 0.35); sheet > 0 {
		l := c.Layer("cloud-sheet", grid.Field, ' ')
		for py := range skyEnd {
			down := float64(py) / float64(skyEnd)
			base := nl.cityLit(grid.Mix(lk.pal.cloud, lk.pal.cloudShade, down), down*down)
			for x := range s.w {
				col := nl.moonLit(base, x, py, sheetMoonLit)
				c.Fill(l, x, py, grid.Mix(c.Pixel(x, py), col, sheet*0.9))
			}
			// From here on the sky is the sheet: clouds fade into it, not
			// into the blue it hides.
			lk.sky[py] = grid.Mix(lk.sky[py], base, sheet*0.9)
		}
	}

	wind := lk.t.Weather.Wind
	period := s.w + 2*cloudMargin
	for _, d := range cloudDecks {
		l := c.Layer(d.name, grid.Field, ' ') // not in mono: the far row owns ░
		speed := d.drift * (cloudCalm + (1-cloudCalm)*math.Abs(wind))
		shift := math.Floor(lk.t.Tick * speed)
		if wind < 0 {
			shift = -shift
		}
		for i := range period/d.slot + 1 {
			k := hash(s.seed, d.key, uint64(i))
			if unit(k, 1) > cover*1.15 { // more slots fill as the sky closes
				continue
			}
			w := d.minW + (d.maxW-d.minW)*(0.4*cover+0.6*unit(k, 2))
			h := w * d.height * (0.8 + 0.4*unit(k, 3))
			// The base centre, wrapped around the wide sky.
			x := math.Mod(float64(i*d.slot)+unit(k, 4)*float64(d.slot)+shift, float64(period))
			if x < 0 {
				x += float64(period)
			}
			cx := x - cloudMargin
			by := float64(ph) * (d.top + (d.bottom-d.top)*unit(k, 5))
			s.drawCloud(c, l, lk, nl, k, cloudShape(k, w, h), cx, by, h, d.opacity)
		}
	}
}

// cloudShape is a flat base with two to four rounded tops.
func cloudShape(k uint64, w, h float64) []puff {
	puffs := []puff{{dx: 0, dy: -h * 0.3, rx: w / 2, ry: h * 0.35}}
	n := 2 + int(unit(k, 6)*3)
	for j := range n {
		f := (float64(j)+0.5)/float64(n) - 0.5 // spread across the base
		r := w * (0.18 + 0.12*unit(k, 10+uint64(j)))
		puffs = append(puffs, puff{
			dx: f * w * 0.7,
			dy: -h * (0.45 + 0.25*unit(k, 20+uint64(j))),
			rx: r, ry: r * 0.75,
		})
	}
	return puffs
}

// drawCloud paints one cloud whose flat bottom sits at by. The puffs melt
// into one body (each adds a smooth bump, and the sum is cut at a level),
// small-scale noise roughens the outline, and the edge fades over a range
// instead of a hard rim. The cloud veils what is painted under it, so the
// moon shows through a thin edge; at night the moon lights the cloud near it,
// its thin edges most, and the city lights its underside.
func (s *Scene) drawCloud(c *grid.Canvas, l grid.Layer, lk *look, nl nightLight, k uint64, puffs []puff, cx, by, h, opacity float64) {
	x0, x1 := int(cx), int(cx)
	y0 := int(by)
	for _, p := range puffs {
		x0 = min(x0, int(cx+p.dx-p.rx*1.3)-1)
		x1 = max(x1, int(cx+p.dx+p.rx*1.3)+1)
		y0 = min(y0, int(by+p.dy-p.ry*1.3)-1)
	}
	for py := max(y0, 0); py <= int(by) && py < s.h*2; py++ {
		for px := max(x0, 0); px <= x1 && px < s.w; px++ {
			var body float64
			for _, p := range puffs {
				nx := (float64(px) + 0.5 - cx - p.dx) / p.rx
				ny := (float64(py) + 0.5 - by - p.dy) / p.ry
				body += math.Max(0, 1-(nx*nx+ny*ny))
			}
			rough := cloudRough * (valueNoise(s.seed, k, float64(px)/cloudGrain, float64(py)/(cloudGrain/2)) - 0.5)
			// The bottom is flat, softened over a pixel or two.
			floor := smooth((by + 0.5 - float64(py)) / 2)
			a := smooth((body+rough-cloudLevel)/cloudFade) * floor * opacity
			if a <= 0.03 {
				continue
			}
			// Lit on top, shaded towards the flat bottom.
			shade := math.Max(0, 1-(by-float64(py))/h)
			col := nl.cityLit(grid.Mix(lk.pal.cloud, lk.pal.cloudShade, shade), shade*shade)
			thin := 1 - a/opacity
			col = nl.moonLit(col, px, py, cloudMoonLit*(1-cloudMoonEdge+cloudMoonEdge*thin))
			c.Fill(l, px, py, grid.Mix(c.Pixel(px, py), col, a))
		}
	}
}

// Night light on the clouds: the moon brightens them within about
// moonReach pixels of its disc, by its lit share; the city's glow warms
// their undersides and the low part of the sheet.
const (
	moonReach     = 12.0 // half-block pixels
	cloudMoonLit  = 0.55 // how far a cloud at the moon turns to moonlight
	cloudMoonEdge = 0.6  // share of that which only thin edges get
	sheetMoonLit  = 0.3  // the same for the sheet: a bright patch where the moon hides
	cityGlowShare = 0.4  // how far the lowest cloud turns to the city's glow
	nightFrom     = 0.35 // daylight below which night light starts to show
)

var cityGlow = grid.RGB{R: 120, G: 78, B: 56}

// nightLight is what lights the clouds at night, worked out once a frame.
type nightLight struct {
	night  float64 // 0 by day, 1 at night
	moon   float64 // the moon's strength on the clouds; 0 when it is down
	mx, my float64 // the moon's centre in pixels
}

func (s *Scene) nightLightOf(lk *look) nightLight {
	nl := nightLight{night: 1 - smooth(lk.t.Daylight/nightFrom)}
	if mx, my, up := s.moonPlace(lk.t); up {
		lit := (1 - math.Cos(2*math.Pi*moonPhase(lk.t.Days))) / 2
		nl.moon, nl.mx, nl.my = nl.night*lit, math.Round(mx), math.Round(my)
	}
	return nl
}

// cityLit warms col by the city's glow; low is 0 high up, 1 at the bottom.
func (nl nightLight) cityLit(col grid.RGB, low float64) grid.RGB {
	if nl.night <= 0 {
		return col
	}
	return grid.MixLab(col, cityGlow, cityGlowShare*nl.night*low)
}

// moonLit brightens col at pixel px, py by the moon, up to share.
func (nl nightLight) moonLit(col grid.RGB, px, py int, share float64) grid.RGB {
	if nl.moon <= 0 {
		return col
	}
	dx, dy := (float64(px)+0.5-nl.mx)/moonReach, (float64(py)+0.5-nl.my)/moonReach
	a := share * nl.moon / (1 + 4*(dx*dx+dy*dy))
	if a < moonLitMin {
		return col // too faint to see, and MixLab is the dearest call in a frame
	}
	return grid.MixLab(col, moonColor, a)
}

// moonLitMin is the least moonlight worth mixing in: below it a colour moves
// by a level or two at most.
const moonLitMin = 0.015

// valueNoise is smooth noise in [0, 1].
func valueNoise(seed, key uint64, x, y float64) float64 {
	x0, y0 := math.Floor(x), math.Floor(y)
	fx, fy := smooth(x-x0), smooth(y-y0)
	at := func(i, j float64) float64 { return unit(seed, key, uint64(int64(i)), uint64(int64(j))) }
	top := at(x0, y0) + (at(x0+1, y0)-at(x0, y0))*fx
	bot := at(x0, y0+1) + (at(x0+1, y0+1)-at(x0, y0+1))*fx
	return top + (bot-top)*fy
}

func smooth(x float64) float64 {
	x = math.Max(0, math.Min(1, x))
	return x * x * (3 - 2*x)
}
