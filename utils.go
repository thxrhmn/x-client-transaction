package xclienttransaction

import "math"

// MathRound implements JavaScript's Math.round behavior
func MathRound(num float64) float64 {
	x := math.Floor(num)
	if (num - x) >= 0.5 {
		x = math.Ceil(num)
	}
	return math.Copysign(x, num)
}

// FloatToHex converts a float to hexadecimal string representation
func FloatToHex(x float64) string {
	result := []rune{}
	quotient := int(x)
	fraction := x - float64(quotient)

	// Convert integer part
	for quotient > 0 {
		quotient = int(x / 16)
		remainder := int(x - (float64(quotient) * 16))

		if remainder > 9 {
			result = append([]rune{rune(remainder + 55)}, result...)
		} else {
			result = append([]rune{rune('0' + remainder)}, result...)
		}

		x = float64(quotient)
	}

	// If no fraction, return integer part
	if fraction == 0 {
		if len(result) == 0 {
			return "0"
		}
		return string(result)
	}

	// Add decimal point
	result = append(result, '.')

	// Convert fractional part
	for fraction > 0 {
		fraction *= 16
		integer := int(fraction)
		fraction -= float64(integer)

		if integer > 9 {
			result = append(result, rune(integer+55))
		} else {
			result = append(result, rune('0'+integer))
		}
	}

	return string(result)
}

// IsOdd returns -1.0 if num is odd, 0.0 if even
func IsOdd(num int) float64 {
	if num%2 != 0 {
		return -1.0
	}
	return 0.0
}
