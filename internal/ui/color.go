package ui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// parseColor reads #rgb, #rgba, #rrggbb and #rrggbbaa into r, g, b, a in
// 0..255, the same formats withOpacity accepts.
func parseColor(value string) ([4]float64, bool) {
	raw := strings.TrimPrefix(value, "#")
	switch len(raw) {
	case 3, 4:
		expanded := make([]byte, 0, len(raw)*2)
		for index := 0; index < len(raw); index++ {
			expanded = append(expanded, raw[index], raw[index])
		}
		raw = string(expanded)
	}
	if len(raw) != 6 && len(raw) != 8 {
		return [4]float64{}, false
	}
	number, err := strconv.ParseUint(raw, 16, 32)
	if err != nil {
		return [4]float64{}, false
	}
	alpha := 255.0
	if len(raw) == 8 {
		alpha = float64(number & 0xff)
		number >>= 8
	}
	return [4]float64{
		float64(number >> 16 & 0xff),
		float64(number >> 8 & 0xff),
		float64(number & 0xff),
		alpha,
	}, true
}

func formatColor(c [4]float64) string {
	r := int(math.Round(math.Min(255, math.Max(0, c[0]))))
	g := int(math.Round(math.Min(255, math.Max(0, c[1]))))
	b := int(math.Round(math.Min(255, math.Max(0, c[2]))))
	a := int(math.Round(math.Min(255, math.Max(0, c[3]))))
	if a >= 255 {
		return fmt.Sprintf("#%02x%02x%02x", r, g, b)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", r, g, b, a)
}

// mixColor interpolates in Oklab with premultiplied alpha, so a fade from
// transparent keeps the hue of the opaque end.
// https://bottosson.github.io/posts/oklab/
func mixColor(from, to [4]float64, t float64) [4]float64 {
	alpha := from[3] + (to[3]-from[3])*t
	fromLab := oklabOf(from)
	toLab := oklabOf(to)
	fromAlpha := from[3] / 255
	toAlpha := to[3] / 255
	var lab [3]float64
	for index := 0; index < 3; index++ {
		premultiplied := fromLab[index]*fromAlpha + (toLab[index]*toAlpha-fromLab[index]*fromAlpha)*t
		if alpha > 0 {
			lab[index] = premultiplied / (alpha / 255)
		}
	}
	rgb := srgbOf(lab)
	return [4]float64{rgb[0] * 255, rgb[1] * 255, rgb[2] * 255, alpha}
}

func oklabOf(c [4]float64) [3]float64 {
	r := srgbToLinear(c[0] / 255)
	g := srgbToLinear(c[1] / 255)
	b := srgbToLinear(c[2] / 255)
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	return [3]float64{
		0.2104542553*l + 0.7936177850*m - 0.0040720468*s,
		1.9779984951*l - 2.4285922050*m + 0.4505937099*s,
		0.0259040371*l + 0.7827717662*m - 0.8086757660*s,
	}
}

func srgbOf(lab [3]float64) [3]float64 {
	l := lab[0] + 0.3963377774*lab[1] + 0.2158037573*lab[2]
	m := lab[0] - 0.1055613458*lab[1] - 0.0638541728*lab[2]
	s := lab[0] - 0.0894841775*lab[1] - 1.2914855480*lab[2]
	l, m, s = l*l*l, m*m*m, s*s*s
	return [3]float64{
		linearToSrgb(+4.0767416621*l - 3.3077115913*m + 0.2309699292*s),
		linearToSrgb(-1.2684380046*l + 2.6097574011*m - 0.3413193965*s),
		linearToSrgb(-0.0041960863*l - 0.7034186147*m + 1.7076147010*s),
	}
}

func srgbToLinear(c float64) float64 {
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

func linearToSrgb(c float64) float64 {
	c = math.Min(1, math.Max(0, c))
	if c <= 0.0031308 {
		return 12.92 * c
	}
	return 1.055*math.Pow(c, 1/2.4) - 0.055
}