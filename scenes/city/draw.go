package city

import (
	"math"

	"github.com/sorokin-vladimir/vicus/internal/grid"
	"github.com/sorokin-vladimir/vicus/internal/scene"
)

// look is everything a frame's colours need, worked out once per draw.
type look struct {
	t     scene.Time
	pal   palette
	wall  [3]grid.RGB    // per row: far, mid, near
	glass [3]grid.RGB    // an unlit window
	lit   [3][4]grid.RGB // a lit window, per light kind
	sky   []grid.RGB     // per half-block row
	// light is the daylight the city feels: the sun's, dimmed by clouds and
	// fog. Lights and windows follow it; the sky and the moon follow the sun.
	light float64
	// fog and the colour it turns things into.
	fog      float64
	fogColor grid.RGB
}

// gloom is how much full cloud cover takes from the daylight the city feels;
// past gloomLightsFrom of that, windows light up, gloomLights a share per
// unit of dimming.
const (
	gloom           = 0.5
	gloomLightsFrom = 0.1
	gloomLights     = 0.8
)

func (s *Scene) look(t scene.Time) *look {
	lk := &look{t: t, pal: paletteAt(t.Hour).overcast(t.Weather.Cloud, t.Daylight)}
	lk.fog = t.Weather.Fog
	if raining(t.Weather) { // rain and snow thicken the air
		lk.fog = math.Max(lk.fog, rainHaze*t.Weather.Precip)
	}
	if kind, ok := snowKindOf(t.Weather); ok {
		lk.fog = math.Max(lk.fog, kind.haze*t.Weather.Precip)
	}
	lk.fogColor = grid.MixLab(fogNight, fogDay, t.Daylight)
	lk.pal = lk.pal.fogged(lk.fog, lk.fogColor)
	lk.light = t.Daylight * (1 - gloom*t.Weather.Cloud) * (1 - fogGloom*lk.fog)
	lk.wall = [3]grid.RGB{lk.pal.far, lk.pal.mid, lk.pal.near}
	for r := range 3 {
		lk.glass[r] = grid.Mix(lk.wall[r], lk.pal.glass, 0.25+0.6*lk.light)
		for k, base := range lights {
			c := grid.MixLab(base, lk.glass[r], lk.light*0.85)
			switch r { // further rows have dimmer lights
			case 0:
				c = grid.MixLab(c, lk.wall[r], 0.5)
			case 1:
				c = grid.MixLab(c, lk.wall[r], 0.35)
			}
			lk.lit[r][k] = grid.MixLab(c, lk.fogColor, lk.fog*fogDepth[r])
		}
	}
	ph := s.h * 2
	lk.sky = make([]grid.RGB, ph)
	for py := range ph {
		f := math.Min(1, float64(py)/(float64(ph)*0.78))
		lk.sky[py] = grid.MixLab(lk.pal.skyTop, lk.pal.horizon, f*f)
	}
	return lk
}

// Draw paints the city back to front.
func (s *Scene) Draw(c *grid.Canvas, t scene.Time) {
	lk := s.look(t)
	ph := s.h * 2

	sky := c.Layer("sky", grid.Field, ' ')
	for py := range ph {
		for x := range s.w {
			c.Fill(sky, x, py, lk.sky[py])
		}
	}
	s.drawStars(c, lk)
	s.drawMoon(c, lk) // in front of the stars
	s.drawPlane(c, lk)
	s.drawClouds(c, lk) // over the moon and the plane, under the fireworks
	s.drawFireworks(c, lk)
	s.drawFlash(c, lk) // the sky and clouds light up; the city stays dark
	s.drawBolt(c, lk)  // behind the city

	rowLayers := [3]grid.Layer{
		c.Layer("far", grid.Field, '░'),
		c.Layer("mid", grid.Field, '▒'),
		c.Layer("near", grid.Field, ' '),
	}
	windows := c.Layer("windows", grid.Glyphs, ' ')
	// Top of the viaduct, in half rows; even, so the rail and the deck share
	// one cell row and draw as a clean half-block.
	deck := int(float64(ph)*0.70) &^ 1
	for ri, r := range s.rows {
		for bi, b := range r.seq {
			if b.x >= s.w {
				break
			}
			s.drawBuilding(c, lk, rowLayers[ri], windows, ri, uint64(bi), b)
		}
		if ri == 1 {
			s.drawViaduct(c, lk, deck)
			s.drawRain(c, lk, rainFar) // behind the near row
			s.drawSnow(c, lk, snowFar)
		}
	}

	ground := c.Layer("ground", grid.Field, ' ')
	for py := ph - 2; py < ph; py++ {
		for x := range s.w {
			c.Fill(ground, x, py, lk.pal.ground)
		}
	}
	s.drawRain(c, lk, rainNear) // in front of everything
	s.drawSnow(c, lk, snowNear)
}

// Stars come out from the top of the sky down as it darkens, and go out from
// the horizon up at dawn: a star shows once the daylight falls below a
// threshold that drops with its height, and brightens over starFade.
const (
	starsFirst   = 0.45 // daylight at which the highest stars appear
	starsLast    = 0.12 // daylight at which the lowest stars appear
	starFade     = 0.08 // daylight over which a star brightens to full
	starBand     = 0.55 // stars fill the top share of the sky
	starsPer1000 = 88   // stars per thousand cells; was 100, 12% fewer on trial
)

func (s *Scene) drawStars(c *grid.Canvas, lk *look) {
	if lk.t.Daylight >= starsFirst {
		return
	}
	stars := c.Layer("stars", grid.Dots, ' ')
	// The moon's glare hides the stars around it; it also keeps a star from
	// sharing a cell with the disc's edge.
	mx, my, moonUp := s.moonPlace(lk.t)
	for i := range s.w * s.h * starsPer1000 / 1000 {
		k := hash(s.seed, 200, uint64(i))
		low := unit(k, 2) // 0 at the top of the band, 1 at its bottom
		threshold := starsFirst - (starsFirst-starsLast)*low
		shown := math.Min(1, (threshold-lk.t.Daylight)/starFade) * (1 - lk.fog) // fog hides them
		if shown <= 0 {
			continue
		}
		// Each star blinks off now and then, on the ambient tick.
		if unit(k, uint64(lk.t.Tick*0.7+unit(k, 3)*10)) < 0.08 {
			continue
		}
		dx, dy := int(unit(k, 1)*float64(s.w*2)), int(low*float64(s.h*4)*starBand)
		if moonUp && math.Hypot(float64(dx)/2-mx, float64(dy)/2-my) < moonRadius+moonGlare {
			continue
		}
		bright := (0.35 + 0.65*unit(k, 4)) * shown
		c.Dot(stars, dx, dy, grid.Mix(lk.sky[dy/2], starColor, bright))
	}
}

func (s *Scene) drawFireworks(c *grid.Canvas, lk *look) {
	if len(s.bursts) == 0 {
		return
	}
	dots := c.Layer("fireworks", grid.Dots, ' ')
	bottom := float64(s.h * 4)
	for _, b := range s.bursts {
		t := lk.t.Now - b.t0
		switch {
		case t < -1:
		case t < 0: // the rocket rising
			c.Dot(dots, int(b.x), int(bottom+(b.y-bottom)*(t+1)), rocket)
		default:
			fade := t / burstLife
			col := grid.Mix(sparks[b.color], lk.pal.skyTop, fade*fade)
			for i := range burstSparks {
				a := 2 * math.Pi * unit(b.key, uint64(i), 1)
				v := 10 + 12*unit(b.key, uint64(i), 2)
				c.Dot(dots, int(b.x+math.Cos(a)*v*t), int(b.y+math.Sin(a)*v*t*0.9+5*t*t), col)
			}
		}
	}
}

func (s *Scene) drawPlane(c *grid.Canvas, lk *look) {
	if !s.plane.on {
		return
	}
	glyphs := c.Layer("plane", grid.Glyphs, ' ')
	x := int(s.planeX(lk.t.Now))
	switch {
	case lk.t.Daylight > 0.5:
		c.Glyph(glyphs, x, s.plane.y, '·', grid.Mix(lk.pal.skyTop, grid.RGB{R: 40, G: 40, B: 50}, 0.7))
	case math.Mod(lk.t.Now*0.8, 1) < 0.12: // the white strobe
		c.Glyph(glyphs, x, s.plane.y, '•', planeWhite)
	default:
		c.Glyph(glyphs, x, s.plane.y, '·', planeRed)
	}
}

func (s *Scene) drawBuilding(c *grid.Canvas, lk *look, l, windows grid.Layer, ri int, bi uint64, b building) {
	ph := s.h * 2
	top := ph - int(b.h*float64(ph))
	wall := lk.wall[ri]
	for py := top; py < ph; py++ {
		for x := b.x; x < b.x+b.w; x++ {
			c.Fill(l, x, py, wall)
		}
	}
	if b.antenna {
		ax := b.x + b.w/2
		for py := top - 3; py < top; py++ {
			c.Fill(l, ax, py, wall)
		}
		if lk.light < 0.5 && math.Mod(lk.t.Tick*0.5+unit(s.seed, s.rows[ri].id, bi, 50), 1) < 0.2 {
			c.Fill(l, ax, top-3, antennaRed)
		}
	}
	switch ri {
	case 0:
		s.drawFarWindows(c, lk, bi, b, top)
		return
	case 2:
		s.drawNearWindows(c, lk, l, bi, b, top)
		return
	}
	// Windows every other column, from the second cell row under the roof
	// down to the floor above the ground; numbered from the bottom, so a
	// window keeps its schedule when the window height changes.
	for y := (top + 3) / 2; y < s.h-1; y++ {
		for col := 1; col < b.w-1; col += 2 {
			c.Glyph(windows, b.x+col, y, windowGlyph, s.window(lk, ri, bi, uint64(col), uint64(s.h-1-y)))
		}
	}
}

// drawFarWindows lights the far row's windows as single Braille dots, the
// size of a star: one per cell across, two per cell down, only those lit,
// and none by day, when the far row is a silhouette in the haze.
func (s *Scene) drawFarWindows(c *grid.Canvas, lk *look, bi uint64, b building, top int) {
	if lk.light >= 0.5 {
		return
	}
	// Left out of mono: there the far row stays a clean shade.
	dots := c.Layer("far-windows", grid.Dots, grid.NoMono)
	bottom := s.h*4 - 4 // dot rows; the last cell row is the ground
	for dy := top*2 + 3; dy < bottom; dy += 2 {
		for dx := b.x*2 + 1; dx < (b.x+b.w)*2-1; dx += 2 {
			col, row := uint64(dx-b.x*2), uint64(bottom-dy)
			if light, lit := s.windowLight(lk, 0, bi, col, row); lit {
				c.Dot(dots, dx, dy, light)
			}
		}
	}
}

// drawNearWindows draws the near row's windows larger than the middle row's
// glyphs: each the top half-block of a cell, nearly square, every other
// column. Lit ones go on their own layer, so in mono they show as solid
// blocks while dark ones melt into the silhouette.
func (s *Scene) drawNearWindows(c *grid.Canvas, lk *look, wall grid.Layer, bi uint64, b building, top int) {
	lit := c.Layer("near-lit", grid.Field, '█')
	// Each building has its own facade, so the row near the eye does not
	// read as one generated grid: windows every other column, in pairs, or
	// every third column; a third of the buildings have double-height floors.
	id := s.rows[2].id
	window := func(col int) bool { return (col-1)%2 == 0 }
	switch style := unit(s.seed, id, bi, 60); {
	case style < 0.45:
	case style < 0.75:
		window = func(col int) bool { return (col-1)%3 != 2 }
	default:
		window = func(col int) bool { return (col-1)%3 == 0 }
	}
	floor := 1
	if unit(s.seed, id, bi, 61) < 0.33 {
		floor = 2
	}
	for y := (top + 3) / 2; y < s.h-1; y++ {
		row := s.h - 1 - y
		if row%floor != 0 {
			continue
		}
		for col := 1; col < b.w-1; col++ {
			if !window(col) {
				continue
			}
			light, on := s.windowLight(lk, 2, bi, uint64(col), uint64(row))
			l := wall
			if on {
				l = lit
			}
			c.Fill(l, b.x+col, y*2, light)
		}
	}
}

// lived is the share of windows per row (far, middle, near) that light up
// in the evening; fewer near the eye, where every lit window shows and the
// scene needs dark.
var lived = [3]float64{0.72, 0.72, 0.55}

// window is the colour of one window now: its light, or glass when unlit.
func (s *Scene) window(lk *look, ri int, bi, col, row uint64) grid.RGB {
	light, _ := s.windowLight(lk, ri, bi, col, row)
	return light
}

// windowLight is the colour of one window now and whether it is lit: each
// has its own evening, a few light up in the morning, and some switch now
// and then at night.
func (s *Scene) windowLight(lk *look, ri int, bi, col, row uint64) (grid.RGB, bool) {
	k := hash(s.seed, s.rows[ri].id, bi, col, row)
	h := lk.t.Hour
	hh := h
	if hh < 12 {
		hh += 24
	}
	on := 17 + unit(k, 2)*5
	off := 22.5 + unit(k, 3)*4.5
	if unit(k, 4) < 0.12 {
		off += 3 // night owls
	}
	lit := unit(k, 1) < lived[ri] && hh >= on && hh < off
	if morning := 6 + unit(k, 5)*1.5; unit(k, 6) < 0.35 && h >= morning && h < morning+0.5+unit(k, 7)*1.5 {
		lit = true
	}
	// On a gloomy day some people switch the light on.
	if dim := lk.t.Daylight - lk.light; dim > gloomLightsFrom && unit(k, 11) < (dim-gloomLightsFrom)*gloomLights {
		lit = unit(k, 1) < lived[ri]
	}
	if lk.light < 0.5 {
		period := 40 + unit(k, 8)*300
		if unit(k, uint64(math.Floor((lk.t.Tick+unit(k, 9)*period)/period))) < 0.05 {
			lit = !lit
		}
	}
	if !lit {
		return lk.glass[ri], false
	}
	kind := 0
	switch r := unit(k, 10); {
	case r < 0.55:
	case r < 0.8:
		kind = 1
	case r < 0.92:
		kind = 2
	default:
		kind = tv
	}
	light := lk.lit[ri][kind]
	if kind == tv { // three levels, changing on the tick
		level := float64(int(unit(k, uint64(lk.t.Tick*2))*3)) / 2
		light = grid.Mix(lk.wall[ri], light, 0.35+0.65*level)
	}
	return light, true
}

func (s *Scene) drawViaduct(c *grid.Canvas, lk *look, deck int) {
	l := c.Layer("viaduct", grid.Field, '▓')
	col := grid.Mix(lk.pal.mid, lk.pal.near, 0.5)
	ph := s.h * 2
	for x := range s.w {
		c.Fill(l, x, deck, lk.pal.rail) // the lit edge draws the bridge's line
		c.Fill(l, x, deck+1, col)
		if x%16 == 0 {
			for py := deck + 2; py < ph; py++ {
				c.Fill(l, x, py, col)
			}
		}
	}
	// At night a lamp every lampEvery cells, just above the rail. They burn
	// steadily, so they add no redraws; mono leaves them out to keep the band.
	if lk.light < 0.5 {
		lamps := c.Layer("lamps", grid.Dots, grid.NoMono)
		glow := grid.Mix(lampLight, lk.pal.rail, lk.light*2)
		for x := lampEvery / 2; x < s.w; x += lampEvery {
			c.Dot(lamps, x*2, deck*2-1, glow)
			// A soft halo around the lamp, wider and stronger in fog.
			a := (haloBase + haloFog*lk.fog) * (1 - lk.light*2)
			for py := deck - 3; py <= deck+1; py++ {
				for hx := x - 3; hx <= x+3; hx++ {
					if d := math.Hypot(float64(hx-x), float64(py-(deck-1))); d <= haloRadius {
						c.Blend(hx, py, lampLight, a*(1-d/haloRadius))
					}
				}
			}
		}
	}
	if !s.train.on {
		return
	}
	dots := c.Layer("train", grid.Dots, ' ')
	body := grid.Mix(lk.pal.near, trainBody, 0.5)
	head := int(s.trainHead(lk.t.Now))
	top, bot := deck*2-2, deck*2-1 // the two dot rows just above the deck
	for i := range s.train.length {
		dx := head - s.train.dir*i
		inCar := i % carLen
		switch {
		case inCar >= carLen-2: // the gap between cars
		case i < 2:
			c.Dot(dots, dx, top, headlight)
			c.Dot(dots, dx, bot, headlight)
		case lk.t.Daylight > 0.5:
			c.Dot(dots, dx, top, body)
			c.Dot(dots, dx, bot, body)
		case inCar%3 != 2: // at night only the lit windows show
			c.Dot(dots, dx, top, lk.lit[2][1])
		}
	}
}
