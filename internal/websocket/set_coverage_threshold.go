package websocket

// coverageThreshold is the minimum overall coverage, in percent, that the page
// marks on the coverage bar. Zero means no marker.
var coverageThreshold float64

// SetCoverageThreshold sets the coverage threshold that the page shows. It must
// be called before the first handler is created.
func SetCoverageThreshold(threshold float64) {
	coverageThreshold = threshold
}
