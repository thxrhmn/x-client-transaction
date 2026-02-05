package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	xct "github.com/thxrhmn/x-client-transaction"
)

func main() {
	fmt.Println("X-Client-Transaction - Example")
	fmt.Println(strings.Repeat("=", 60))

	// Step 1: Fetch X.com home page
	fmt.Println("\n1. Fetching X.com home page...")
	homePageHTML, err := fetchHomePage()
	if err != nil {
		log.Fatal("Failed to fetch home page:", err)
	}
	fmt.Println("✓ Home page fetched")

	// Step 2: Extract ondemand file URL and fetch it
	fmt.Println("\n2. Extracting ondemand file URL...")
	ondemandURL, err := extractOndemandURL(homePageHTML)
	if err != nil {
		log.Fatal("Failed to extract ondemand URL:", err)
	}
	fmt.Printf("✓ Ondemand URL: %s\n", ondemandURL)

	fmt.Println("\n3. Fetching ondemand JavaScript file...")
	ondemandText, err := fetchOndemandFile(ondemandURL)
	if err != nil {
		log.Fatal("Failed to fetch ondemand file:", err)
	}
	fmt.Println("✓ Ondemand file fetched")

	// Step 3: Create ClientTransaction
	fmt.Println("\n4. Initializing ClientTransaction...")
	ct, err := xct.NewClientTransaction(homePageHTML, ondemandText)
	if err != nil {
		log.Fatal("Failed to create ClientTransaction:", err)
	}
	fmt.Println("✓ ClientTransaction initialized")

	// Step 4: Generate transaction IDs
	fmt.Println("\n5. Generating X-Client-Transaction-IDs...")

	examples := []struct {
		method string
		path   string
	}{
		{"GET", "/graphql/qRednkZG-rn1P6b48NINmQ/UserByScreenName"},
		{"GET", "/graphql/0hWvDhmW8YQ-S_ib3azIrw/TweetResultByRestId"},
		{"POST", "/1.1/guest/activate.json"},
	}

	for _, ex := range examples {
		transactionID := ct.GenerateTransactionID(ex.method, ex.path)
		fmt.Printf("\n%s %s\n", ex.method, ex.path)
		fmt.Printf("X-Client-Transaction-Id: %s\n", transactionID)
	}

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("✓ All operations completed successfully!")
}

// fetchHomePage fetches the X.com home page
func fetchHomePage() (string, error) {
	client := &http.Client{}
	req, err := http.NewRequest("GET", "https://x.com", nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

// extractOndemandURL extracts the ondemand file URL from home page
func extractOndemandURL(html string) (string, error) {
	matches := xct.OnDemandFileRegex.FindStringSubmatch(html)
	if len(matches) < 2 {
		return "", fmt.Errorf("ondemand file URL not found")
	}

	filename := matches[1]
	return fmt.Sprintf("https://abs.twimg.com/responsive-web/client-web/ondemand.s.%sa.js", filename), nil
}

// fetchOndemandFile fetches the ondemand JavaScript file
func fetchOndemandFile(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}
