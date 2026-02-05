package xclienttransaction

import "math"

// Cubic represents cubic bezier curve calculations
type Cubic struct {
	curves []float64
}

// NewCubic creates a new Cubic instance with 4 curve values
func NewCubic(curves []float64) *Cubic {
	return &Cubic{curves: curves}
}

// GetValue calculates the bezier curve value at given time
func (c *Cubic) GetValue(time float64) float64 {
	var startGradient, endGradient float64
	start := 0.0
	mid := 0.0
	end := 1.0

	// Handle time <= 0
	if time <= 0.0 {
		if c.curves[0] > 0.0 {
			startGradient = c.curves[1] / c.curves[0]
		} else if c.curves[1] == 0.0 && c.curves[2] > 0.0 {
			startGradient = c.curves[3] / c.curves[2]
		}
		return startGradient * time
	}

	// Handle time >= 1
	if time >= 1.0 {
		if c.curves[2] < 1.0 {
			endGradient = (c.curves[3] - 1.0) / (c.curves[2] - 1.0)
		} else if c.curves[2] == 1.0 && c.curves[0] < 1.0 {
			endGradient = (c.curves[1] - 1.0) / (c.curves[0] - 1.0)
		}
		return 1.0 + endGradient*(time-1.0)
	}

	// Binary search for the right point
	for start < end {
		mid = (start + end) / 2
		xEst := c.calculate(c.curves[0], c.curves[2], mid)

		if math.Abs(time-xEst) < 0.00001 {
			return c.calculate(c.curves[1], c.curves[3], mid)
		}

		if xEst < time {
			start = mid
		} else {
			end = mid
		}
	}

	return c.calculate(c.curves[1], c.curves[3], mid)
}

// calculate computes the cubic bezier value
func (c *Cubic) calculate(a, b, m float64) float64 {
	return 3.0*a*(1-m)*(1-m)*m + 3.0*b*(1-m)*m*m + m*m*m
}
