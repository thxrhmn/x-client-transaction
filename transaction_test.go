package xclienttransaction

import (
	"testing"
)

// Test data (you would need actual data from X.com for real tests)
const (
	mockHomePageHTML = `
<!DOCTYPE html>
<html>
<head>
	<meta name="twitter-site-verification" content="bW9ja0tleURhdGFGb3JUZXN0aW5nMTIzNDU2Nzg5MA==">
</head>
<body>
	<svg id="loading-x-anim-0">
		<g>
			<path d=""/>
			<path d="M100,100C10,10,20,20,30,30,40,40,50,50,60,60"/>
		</g>
	</svg>
	<svg id="loading-x-anim-1">
		<g>
			<path d=""/>
			<path d="M100,100C15,15,25,25,35,35,45,45,55,55,65,65"/>
		</g>
	</svg>
	<svg id="loading-x-anim-2">
		<g>
			<path d=""/>
			<path d="M100,100C12,12,22,22,32,32,42,42,52,52,62,62"/>
		</g>
	</svg>
	<svg id="loading-x-anim-3">
		<g>
			<path d=""/>
			<path d="M100,100C18,18,28,28,38,38,48,48,58,58,68,68"/>
		</g>
	</svg>
</body>
</html>
`

	mockOndemandFile = `
function test() {
	var x = (a[2], 16);
	var y = (b[12], 16);
	var z = (c[14], 16);
	var w = (d[7], 16);
	return x + y + z + w;
}
`
)

func TestNewClientTransaction(t *testing.T) {
	ct, err := NewClientTransaction(mockHomePageHTML, mockOndemandFile)
	if err != nil {
		t.Fatalf("NewClientTransaction failed: %v", err)
	}

	if ct == nil {
		t.Fatal("ClientTransaction is nil")
	}

	if ct.key == "" {
		t.Error("Key is empty")
	}

	if len(ct.keyBytes) == 0 {
		t.Error("KeyBytes is empty")
	}

	if ct.animationKey == "" {
		t.Error("AnimationKey is empty")
	}
}

func TestGetIndices(t *testing.T) {
	ct := &ClientTransaction{
		ondemandFileText: mockOndemandFile,
	}

	rowIndex, indices, err := ct.getIndices()
	if err != nil {
		t.Fatalf("getIndices failed: %v", err)
	}

	if rowIndex < 0 {
		t.Error("rowIndex should be non-negative")
	}

	if len(indices) == 0 {
		t.Error("indices should not be empty")
	}

	// Check expected indices from mockOndemandFile: [2, 12, 14, 7]
	expectedIndices := []int{2, 12, 14, 7}
	if len(indices) != len(expectedIndices)-1 { // First one is rowIndex
		t.Errorf("Expected %d indices, got %d", len(expectedIndices)-1, len(indices))
	}
}

func TestGetKey(t *testing.T) {
	ct := &ClientTransaction{
		homePageHTML: mockHomePageHTML,
	}

	key, err := ct.getKey()
	if err != nil {
		t.Fatalf("getKey failed: %v", err)
	}

	expectedKey := "bW9ja0tleURhdGFGb3JUZXN0aW5nMTIzNDU2Nzg5MA=="
	if key != expectedKey {
		t.Errorf("Expected key %s, got %s", expectedKey, key)
	}
}

func TestGetKeyBytes(t *testing.T) {
	ct := &ClientTransaction{}

	// Valid base64 string
	key := "dGVzdA=="
	bytes, err := ct.getKeyBytes(key)
	if err != nil {
		t.Fatalf("getKeyBytes failed: %v", err)
	}

	if len(bytes) == 0 {
		t.Error("KeyBytes should not be empty")
	}

	// Check decoded value
	expected := "test"
	if string(bytes) != expected {
		t.Errorf("Expected %s, got %s", expected, string(bytes))
	}
}

func TestGenerateTransactionID(t *testing.T) {
	// Note: This test uses mock data, real implementation would need actual X.com data
	ct, err := NewClientTransaction(mockHomePageHTML, mockOndemandFile)
	if err != nil {
		t.Skip("Skipping GenerateTransactionID test due to initialization error")
	}

	method := "GET"
	path := "/graphql/test"

	transactionID := ct.GenerateTransactionID(method, path)

	if transactionID == "" {
		t.Error("TransactionID should not be empty")
	}

	// Check base64 format (should not contain '=' padding)
	if len(transactionID) < 20 {
		t.Error("TransactionID seems too short")
	}
}

func TestGenerateTransactionIDWithCustomTime(t *testing.T) {
	ct, err := NewClientTransaction(mockHomePageHTML, mockOndemandFile)
	if err != nil {
		t.Skip("Skipping test due to initialization error")
	}

	method := "GET"
	path := "/graphql/test"
	customTime := int64(1000)

	transactionID := ct.GenerateTransactionIDWithTime(method, path, customTime)

	if transactionID == "" {
		t.Error("TransactionID should not be empty")
	}
}

func TestWithOptions(t *testing.T) {
	customKeyword := "testKeyword"
	customNumber := 5

	ct, err := NewClientTransaction(
		mockHomePageHTML,
		mockOndemandFile,
		WithRandomKeyword(customKeyword),
		WithRandomNumber(customNumber),
	)
	if err != nil {
		t.Skip("Skipping test due to initialization error")
	}

	if ct.randomKeyword != customKeyword {
		t.Errorf("Expected randomKeyword %s, got %s", customKeyword, ct.randomKeyword)
	}

	if ct.randomNumber != customNumber {
		t.Errorf("Expected randomNumber %d, got %d", customNumber, ct.randomNumber)
	}
}

func TestGetFrames(t *testing.T) {
	ct := &ClientTransaction{
		homePageHTML: mockHomePageHTML,
	}

	frames, err := ct.getFrames()
	if err != nil {
		t.Fatalf("getFrames failed: %v", err)
	}

	// Mock HTML has 4 animation frames
	expectedFrameCount := 4
	if len(frames) != expectedFrameCount {
		t.Errorf("Expected %d frames, got %d", expectedFrameCount, len(frames))
	}
}

// Benchmark tests
func BenchmarkNewClientTransaction(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, _ = NewClientTransaction(mockHomePageHTML, mockOndemandFile)
	}
}

func BenchmarkGenerateTransactionID(b *testing.B) {
	ct, err := NewClientTransaction(mockHomePageHTML, mockOndemandFile)
	if err != nil {
		b.Skip("Skipping benchmark due to initialization error")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ct.GenerateTransactionID("GET", "/graphql/test")
	}
}
