package grid

import "math"

// srgbToLinear reads a table: it runs for every channel of every colour mix
// in a frame, and there are only 256 inputs.
func srgbToLinear(c uint8) float64 { return srgbLinear[c] }

var srgbLinear = func() (t [256]float64) {
	for c := range t {
		t[c] = srgbToLinearExact(uint8(c))
	}
	return t
}()

func srgbToLinearExact(c uint8) float64 {
	v := float64(c) / 255
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

func linearToSRGB(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 255
	}
	if v <= 0.0031308 {
		v *= 12.92
	} else {
		v = 1.055*math.Pow(v, 1/2.4) - 0.055
	}
	return uint8(v*255 + 0.5)
}

type oklab struct{ l, a, b float64 }

func (c RGB) oklab() oklab {
	r, g, b := srgbToLinear(c.R), srgbToLinear(c.G), srgbToLinear(c.B)
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	return oklab{
		0.2104542553*l + 0.7936177850*m - 0.0040720468*s,
		1.9779984951*l - 2.4285922050*m + 0.4505937099*s,
		0.0259040371*l + 0.7827717662*m - 0.8086757660*s,
	}
}

func (c oklab) rgb() RGB {
	l := c.l + 0.3963377774*c.a + 0.2158037573*c.b
	m := c.l - 0.1055613458*c.a - 0.0638541728*c.b
	s := c.l - 0.0894841775*c.a - 1.2914855480*c.b
	l, m, s = l*l*l, m*m*m, s*s*s
	return RGB{
		linearToSRGB(4.0767416621*l - 3.3077115913*m + 0.2309699292*s),
		linearToSRGB(-1.2684380046*l + 2.6097574011*m - 0.3413193965*s),
		linearToSRGB(-0.0041960863*l - 0.7034186147*m + 1.7076147010*s),
	}
}

// Lightness is the OKLab L of the colour, 0 for black to 1 for white.
func (c RGB) Lightness() float64 { return c.oklab().l }

// Gray is the grey of the same OKLab lightness as c.
func Gray(c RGB) RGB {
	return oklab{c.oklab().l, 0, 0}.rgb()
}

// MixLab blends a towards b by t (clamped to 0..1) in OKLab, where halfway
// looks halfway and blends do not turn muddy.
func MixLab(a, b RGB, t float64) RGB {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	x, y := a.oklab(), b.oklab()
	return oklab{x.l + (y.l-x.l)*t, x.a + (y.a-x.a)*t, x.b + (y.b-x.b)*t}.rgb()
}

// Mix blends a towards b by t (clamped to 0..1) in sRGB: cheap, for small
// steps such as a fade.
func Mix(a, b RGB, t float64) RGB {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	f := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return RGB{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B)}
}
