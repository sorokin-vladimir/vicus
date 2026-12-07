package city

import "github.com/sorokin-vladimir/vicus/internal/grid"

// palette is the city's colours at one moment of the day.
type palette struct {
	skyTop, horizon, far, mid, near, glass, ground grid.RGB
	rail                                           grid.RGB // the viaduct's lighter top edge
}

type keyframe struct {
	hour float64
	p    palette
}

var night = palette{
	skyTop: grid.RGB{R: 6, G: 8, B: 22}, horizon: grid.RGB{R: 30, G: 30, B: 62},
	far: grid.RGB{R: 34, G: 34, B: 58}, mid: grid.RGB{R: 22, G: 22, B: 38}, near: grid.RGB{R: 13, G: 13, B: 21},
	glass: grid.RGB{R: 20, G: 22, B: 34}, ground: grid.RGB{R: 9, G: 9, B: 14},
	rail: grid.RGB{R: 42, G: 44, B: 70},
}

var day = palette{
	skyTop: grid.RGB{R: 86, G: 146, B: 222}, horizon: grid.RGB{R: 188, G: 214, B: 236},
	far: grid.RGB{R: 148, G: 164, B: 186}, mid: grid.RGB{R: 108, G: 116, B: 134}, near: grid.RGB{R: 70, G: 72, B: 86},
	glass: grid.RGB{R: 160, G: 190, B: 216}, ground: grid.RGB{R: 56, G: 58, B: 64},
	rail: grid.RGB{R: 152, G: 160, B: 178},
}

// keyframes run through the day; between two of them colours blend in OKLab.
var keyframes = []keyframe{
	{0, night},
	{5.6, night},
	{6.5, palette{
		skyTop: grid.RGB{R: 58, G: 78, B: 140}, horizon: grid.RGB{R: 238, G: 150, B: 112},
		far: grid.RGB{R: 112, G: 100, B: 122}, mid: grid.RGB{R: 72, G: 64, B: 84}, near: grid.RGB{R: 42, G: 38, B: 50},
		glass: grid.RGB{R: 150, G: 120, B: 122}, ground: grid.RGB{R: 30, G: 28, B: 34},
		rail: grid.RGB{R: 128, G: 112, B: 128},
	}},
	{9, day},
	{17.5, day},
	{20, palette{
		skyTop: grid.RGB{R: 50, G: 50, B: 110}, horizon: grid.RGB{R: 246, G: 122, B: 72},
		far: grid.RGB{R: 100, G: 80, B: 102}, mid: grid.RGB{R: 60, G: 48, B: 66}, near: grid.RGB{R: 32, G: 26, B: 38},
		glass: grid.RGB{R: 124, G: 82, B: 84}, ground: grid.RGB{R: 24, G: 20, B: 26},
		rail: grid.RGB{R: 110, G: 90, B: 108},
	}},
	{21.5, night},
	{24, night},
}

func paletteAt(h float64) palette {
	for i := 0; i < len(keyframes)-1; i++ {
		a, b := keyframes[i], keyframes[i+1]
		if h >= a.hour && h < b.hour {
			t := (h - a.hour) / (b.hour - a.hour)
			return palette{
				skyTop: grid.MixLab(a.p.skyTop, b.p.skyTop, t), horizon: grid.MixLab(a.p.horizon, b.p.horizon, t),
				far: grid.MixLab(a.p.far, b.p.far, t), mid: grid.MixLab(a.p.mid, b.p.mid, t), near: grid.MixLab(a.p.near, b.p.near, t),
				glass: grid.MixLab(a.p.glass, b.p.glass, t), ground: grid.MixLab(a.p.ground, b.p.ground, t),
				rail: grid.MixLab(a.p.rail, b.p.rail, t),
			}
		}
	}
	return night
}

// Window light kinds: warm, soft, cool, and a TV that flickers.
var lights = [4]grid.RGB{{R: 255, G: 194, B: 108}, {R: 242, G: 222, B: 172}, {R: 196, G: 218, B: 255}, {R: 96, G: 134, B: 255}}

const tv = 3

var (
	moonColor  = grid.RGB{R: 232, G: 230, B: 210}
	starColor  = grid.RGB{R: 220, G: 225, B: 255}
	headlight  = grid.RGB{R: 255, G: 250, B: 220}
	lampLight  = grid.RGB{R: 255, G: 200, B: 120}
	trainBody  = grid.RGB{R: 120, G: 120, B: 130}
	antennaRed = grid.RGB{R: 255, G: 40, B: 40}
	planeRed   = grid.RGB{R: 255, G: 70, B: 70}
	planeWhite = grid.RGB{R: 255, G: 255, B: 255}
	rocket     = grid.RGB{R: 255, G: 220, B: 170}
	sparks     = [5]grid.RGB{{R: 255, G: 90, B: 90}, {R: 255, G: 210, B: 90}, {R: 120, G: 220, B: 255}, {R: 200, G: 130, B: 255}, {R: 140, G: 255, B: 150}}
)
