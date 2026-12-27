package helpers

import "math"

func RoundFloatNumbers(number float64, precision uint) float64 {
	if number == 0 {
		return 0
	}
	scale := math.Pow10(int(precision))
	return math.Round(number*scale) / scale
}