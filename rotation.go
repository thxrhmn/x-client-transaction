package xclienttransaction

import "math"

// ConvertRotationToMatrix converts rotation angle (degrees) to rotation matrix
func ConvertRotationToMatrix(rotation float64) []float64 {
	rad := rotation * math.Pi / 180.0
	cosVal := math.Cos(rad)
	sinVal := math.Sin(rad)
	return []float64{cosVal, -sinVal, sinVal, cosVal}
}
