package xclienttransaction

// Interpolate performs linear interpolation between two slices
func Interpolate(fromList, toList []float64, f float64) ([]float64, error) {
	if len(fromList) != len(toList) {
		return nil, ErrMismatchedInterpolation
	}

	out := make([]float64, len(fromList))
	for i := range fromList {
		out[i] = InterpolateNum(fromList[i], toList[i], f)
	}
	return out, nil
}

// InterpolateNum performs linear interpolation between two numbers
func InterpolateNum(fromVal, toVal, f float64) float64 {
	return fromVal*(1-f) + toVal*f
}
