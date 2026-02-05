package xclienttransaction

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"math"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// ClientTransaction handles X-Client-Transaction-Id generation
type ClientTransaction struct {
	homePageHTML     string
	ondemandFileText string
	randomKeyword    string
	randomNumber     int
	rowIndex         int
	keyBytesIndices  []int
	key              string
	keyBytes         []byte
	animationKey     string
}

// NewClientTransaction creates a new ClientTransaction instance
func NewClientTransaction(homePageHTML, ondemandFileText string, opts ...Option) (*ClientTransaction, error) {
	ct := &ClientTransaction{
		homePageHTML:     homePageHTML,
		ondemandFileText: ondemandFileText,
		randomKeyword:    DefaultKeyword,
		randomNumber:     AdditionalRandomNumber,
	}

	// Apply options
	for _, opt := range opts {
		opt(ct)
	}

	// Initialize
	if err := ct.initialize(); err != nil {
		return nil, err
	}

	return ct, nil
}

// Option is a functional option for ClientTransaction
type Option func(*ClientTransaction)

// WithRandomKeyword sets custom random keyword
func WithRandomKeyword(keyword string) Option {
	return func(ct *ClientTransaction) {
		ct.randomKeyword = keyword
	}
}

// WithRandomNumber sets custom random number
func WithRandomNumber(num int) Option {
	return func(ct *ClientTransaction) {
		ct.randomNumber = num
	}
}

// initialize performs initialization steps
func (ct *ClientTransaction) initialize() error {
	// Get indices from ondemand file
	rowIndex, keyBytesIndices, err := ct.getIndices()
	if err != nil {
		return err
	}
	ct.rowIndex = rowIndex
	ct.keyBytesIndices = keyBytesIndices

	// Get key from home page
	key, err := ct.getKey()
	if err != nil {
		return err
	}
	ct.key = key

	// Get key bytes
	keyBytes, err := ct.getKeyBytes(key)
	if err != nil {
		return err
	}
	ct.keyBytes = keyBytes

	// Get animation key
	animationKey, err := ct.getAnimationKey(keyBytes)
	if err != nil {
		return err
	}
	ct.animationKey = animationKey

	return nil
}

// getIndices extracts key byte indices from ondemand file
func (ct *ClientTransaction) getIndices() (int, []int, error) {
	matches := IndicesRegex.FindAllStringSubmatch(ct.ondemandFileText, -1)

	if len(matches) == 0 {
		return 0, nil, ErrNoIndices
	}

	indices := make([]int, 0, len(matches))
	for _, match := range matches {
		if len(match) > 2 {
			idx, err := strconv.Atoi(match[2]) // Use match[2] for second capture group like Python
			if err != nil {
				continue
			}
			indices = append(indices, idx)
		}
	}

	if len(indices) == 0 {
		return 0, nil, ErrNoIndices
	}

	return indices[0], indices[1:], nil
}

// getKey extracts twitter-site-verification key from home page
func (ct *ClientTransaction) getKey() (string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(ct.homePageHTML))
	if err != nil {
		return "", err
	}

	// Find meta tag with name="twitter-site-verification"
	content := ""
	doc.Find("meta[name='twitter-site-verification']").Each(func(i int, s *goquery.Selection) {
		if val, exists := s.Attr("content"); exists {
			content = val
		}
	})

	if content == "" {
		return "", ErrNoVerificationKey
	}

	return content, nil
}

// getKeyBytes decodes base64 key to bytes
func (ct *ClientTransaction) getKeyBytes(key string) ([]byte, error) {
	decoded, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return nil, err
	}
	return decoded, nil
}

// getFrames extracts animation frames from home page
func (ct *ClientTransaction) getFrames() ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(ct.homePageHTML))
	if err != nil {
		return nil, err
	}

	frames := make([]string, 0)
	doc.Find("[id^='loading-x-anim']").Each(func(i int, s *goquery.Selection) {
		html, _ := s.Html()
		frames = append(frames, html)
	})

	if len(frames) == 0 {
		return nil, ErrNoAnimFrames
	}

	return frames, nil
}

// get2DArray extracts 2D array of animation values from SVG path
func (ct *ClientTransaction) get2DArray(keyBytes []byte) ([][]int, error) {
	frames, err := ct.getFrames()
	if err != nil {
		return nil, err
	}

	// Get the frame based on keyBytes[5] % 4
	frameIndex := int(keyBytes[5]) % 4
	if frameIndex >= len(frames) {
		frameIndex = 0
	}

	// Parse the frame HTML to extract path 'd' attribute
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(frames[frameIndex]))
	if err != nil {
		return nil, err
	}

	// Get the 'd' attribute from path element (second child)
	pathD := ""
	doc.Find("path").Each(func(i int, s *goquery.Selection) {
		if i == 1 { // Second path element
			if d, exists := s.Attr("d"); exists {
				pathD = d
			}
		}
	})

	if pathD == "" || len(pathD) < 9 {
		return [][]int{}, nil
	}

	// Extract curve data: remove first 9 chars and split by 'C'
	pathData := pathD[9:]
	curveParts := strings.Split(pathData, "C")

	// Convert each part to array of integers
	result := make([][]int, 0, len(curveParts))
	nonDigitRegex := regexp.MustCompile(`[^\d]+`)

	for _, part := range curveParts {
		// Remove non-digit characters and split
		cleaned := strings.TrimSpace(nonDigitRegex.ReplaceAllString(part, " "))
		if cleaned == "" {
			continue
		}

		numStrs := strings.Fields(cleaned)
		nums := make([]int, 0, len(numStrs))
		for _, numStr := range numStrs {
			if num, err := strconv.Atoi(numStr); err == nil {
				nums = append(nums, num)
			}
		}

		if len(nums) > 0 {
			result = append(result, nums)
		}
	}

	return result, nil
}

// solve calculates scaled value
func (ct *ClientTransaction) solve(value float64, minVal, maxVal float64, rounding bool) float64 {
	result := value*(maxVal-minVal)/255.0 + minVal
	if rounding {
		return math.Floor(result)
	}
	return math.Round(result*100) / 100 // Round to 2 decimal places
}

// animate generates animation key from frames
func (ct *ClientTransaction) animate(frames []int, targetTime float64) string {
	// Extract color values
	fromColor := []float64{float64(frames[0]), float64(frames[1]), float64(frames[2]), 1.0}
	toColor := []float64{float64(frames[3]), float64(frames[4]), float64(frames[5]), 1.0}

	// Extract rotation values
	fromRotation := []float64{0.0}
	toRotation := []float64{ct.solve(float64(frames[6]), 60.0, 360.0, true)}

	// Extract curve values
	curveFrames := frames[7:]
	curves := make([]float64, len(curveFrames))
	for i, frame := range curveFrames {
		curves[i] = ct.solve(float64(frame), IsOdd(i), 1.0, false)
	}

	// Calculate cubic bezier value
	cubic := NewCubic(curves)
	val := cubic.GetValue(targetTime)

	// Interpolate color
	color, _ := Interpolate(fromColor, toColor, val)
	for i := range color {
		color[i] = math.Max(0, math.Min(255, color[i]))
	}

	// Interpolate rotation
	rotation, _ := Interpolate(fromRotation, toRotation, val)

	// Convert rotation to matrix
	matrix := ConvertRotationToMatrix(rotation[0])

	// Build string array
	strArr := make([]string, 0)

	// Add color values (excluding alpha)
	for i := 0; i < len(color)-1; i++ {
		strArr = append(strArr, fmt.Sprintf("%x", int(math.Round(color[i]))))
	}

	// Add matrix values
	for _, value := range matrix {
		rounded := math.Round(value*100) / 100
		if rounded < 0 {
			rounded = -rounded
		}

		hexValue := FloatToHex(rounded)
		if strings.HasPrefix(hexValue, ".") {
			strArr = append(strArr, "0"+strings.ToLower(hexValue))
		} else if hexValue == "" {
			strArr = append(strArr, "0")
		} else {
			strArr = append(strArr, strings.ToLower(hexValue))
		}
	}

	// Add trailing zeros
	strArr = append(strArr, "0", "0")

	// Join and remove dots and dashes
	animationKey := strings.Join(strArr, "")
	animationKey = strings.ReplaceAll(animationKey, ".", "")
	animationKey = strings.ReplaceAll(animationKey, "-", "")

	return animationKey
}

// getAnimationKey generates the animation key
func (ct *ClientTransaction) getAnimationKey(keyBytes []byte) (string, error) {
	totalTime := 4096.0

	// Calculate row index
	rowIndex := int(keyBytes[ct.rowIndex]) % 16

	// Calculate frame time
	frameTime := 1
	for _, idx := range ct.keyBytesIndices {
		if idx < len(keyBytes) {
			frameTime *= int(keyBytes[idx]) % 16
		}
	}
	frameTime = int(MathRound(float64(frameTime)/10.0)) * 10

	// Get 2D array
	arr, err := ct.get2DArray(keyBytes)
	if err != nil {
		return "", err
	}

	if rowIndex >= len(arr) {
		rowIndex = 0
	}

	frameRow := arr[rowIndex]

	// Calculate target time
	targetTime := float64(frameTime) / totalTime

	// Generate animation key
	animationKey := ct.animate(frameRow, targetTime)

	return animationKey, nil
}

// GenerateTransactionID generates X-Client-Transaction-Id header value
func (ct *ClientTransaction) GenerateTransactionID(method, path string) string {
	return ct.GenerateTransactionIDWithTime(method, path, 0)
}

// GenerateTransactionIDWithTime generates transaction ID with custom timestamp
func (ct *ClientTransaction) GenerateTransactionIDWithTime(method, path string, timeNow int64) string {
	// Calculate time offset (milliseconds since epoch 1682924400000)
	if timeNow == 0 {
		timeNow = time.Now().UnixMilli() - 1682924400000
		timeNow = timeNow / 1000 // Convert to seconds
	}

	// Convert time to bytes (little-endian)
	timeNowBytes := make([]byte, 4)
	for i := 0; i < 4; i++ {
		timeNowBytes[i] = byte((timeNow >> (i * 8)) & 0xFF)
	}

	// Create hash string
	hashString := fmt.Sprintf("%s!%s!%d%s%s", method, path, timeNow, ct.randomKeyword, ct.animationKey)

	// Calculate SHA256 hash
	hasher := sha256.New()
	hasher.Write([]byte(hashString))
	hashVal := hasher.Sum(nil)

	// Take first 16 bytes of hash
	hashBytes := hashVal[:16]

	// Generate random number
	randomNum := byte(rand.Intn(256))

	// Build bytes array: [key_bytes, time_bytes, hash_bytes[:16], random_number]
	bytesArr := make([]byte, 0, len(ct.keyBytes)+4+16+1)
	bytesArr = append(bytesArr, ct.keyBytes...)
	bytesArr = append(bytesArr, timeNowBytes...)
	bytesArr = append(bytesArr, hashBytes...)
	bytesArr = append(bytesArr, byte(ct.randomNumber))

	// XOR all bytes with random number
	out := make([]byte, len(bytesArr)+1)
	out[0] = randomNum
	for i, b := range bytesArr {
		out[i+1] = b ^ randomNum
	}

	// Base64 encode and strip trailing '='
	encoded := base64.StdEncoding.EncodeToString(out)
	encoded = strings.TrimRight(encoded, "=")

	return encoded
}
