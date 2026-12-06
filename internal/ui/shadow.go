package ui

import (
	"strconv"
	"strings"
)

type shadow struct {
	OffsetX float64
	OffsetY float64
	Blur    float64
	Spread  float64
	Color   string
}

func shadowLength(field string) (float64, bool) {
	value, err := strconv.ParseFloat(strings.TrimSuffix(field, "px"), 64)
	if err != nil {
		return 0, false
	}
	return value, true
}

// parseBoxShadow reads "offsetX offsetY blur spread color" layers separated
// by commas. spread is optional; inset layers are skipped.
func parseBoxShadow(value string) []shadow {
	var shadows []shadow
	for _, layer := range strings.Split(value, ",") {
		fields := strings.Fields(layer)
		if len(fields) < 3 {
			continue
		}
		color := fields[len(fields)-1]
		numbers := fields[:len(fields)-1]
		if numbers[0] == "inset" || !strings.HasPrefix(color, "#") {
			continue
		}
		if len(numbers) < 2 || len(numbers) > 4 {
			continue
		}
		parsed := make([]float64, 0, 4)
		valid := true
		for _, field := range numbers {
			length, ok := shadowLength(field)
			if !ok {
				valid = false
				break
			}
			parsed = append(parsed, length)
		}
		if !valid {
			continue
		}
		s := shadow{OffsetX: parsed[0], OffsetY: parsed[1], Color: color}
		if len(parsed) > 2 {
			s.Blur = max(0, parsed[2])
		}
		if len(parsed) > 3 {
			s.Spread = parsed[3]
		}
		shadows = append(shadows, s)
	}
	return shadows
}