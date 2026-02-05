package xclienttransaction

import "regexp"

// Constants from Python version
const (
	AdditionalRandomNumber = 3
	DefaultKeyword         = "obfiowerehiring"

	OnDemandFileURL = "https://abs.twimg.com/responsive-web/client-web/ondemand.s.%sa.js"
)

var (
	// OnDemandFileRegex matches: 'ondemand.s':'filename' or "ondemand.s":"filename"
	OnDemandFileRegex = regexp.MustCompile(`['|"]{1}ondemand\.s['|"]{1}:\s*['|"]{1}([\w]*)['|"]{1}`)

	// IndicesRegex matches: (x[12], 16) pattern - has 2 capturing groups like Python
	IndicesRegex = regexp.MustCompile(`(\(\w{1}\[(\d{1,2})\],\s*16\))+`)

	// MigrationRedirectionRegex matches Twitter/X migration URLs
	MigrationRedirectionRegex = regexp.MustCompile(`(http(?:s)?://(?:www\.)?(twitter|x){1}\.com(/x)?/migrate([/?])?tok=[a-zA-Z0-9%\-_]+)+`)
)
