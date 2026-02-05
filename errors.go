package xclienttransaction

import "errors"

var (
	// ErrMismatchedInterpolation is returned when interpolation arrays have different lengths
	ErrMismatchedInterpolation = errors.New("mismatched interpolation arguments")

	// ErrNoIndices is returned when no KEY_BYTE indices found in ondemand file
	ErrNoIndices = errors.New("couldn't get KEY_BYTE indices")

	// ErrNoVerificationKey is returned when twitter-site-verification key not found
	ErrNoVerificationKey = errors.New("couldn't get [twitter-site-verification] key from the page source")

	// ErrNoAnimFrames is returned when loading-x-anim elements not found
	ErrNoAnimFrames = errors.New("couldn't get animation frames from home page")
)
