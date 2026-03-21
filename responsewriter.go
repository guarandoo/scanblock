package scanblock

import (
	"net/http"
	"slices"
)

// ResponseWriter is used to wrap given response writers.
type ResponseWriter struct {
	http.ResponseWriter

	cacheEntry         *CacheEntry
	excludeStatusCodes []int
}

// WriteHeader adds custom handling to the wrapped WriterHeader method.
func (rw *ResponseWriter) WriteHeader(code int) {
	if _, found := slices.BinarySearch(rw.excludeStatusCodes, code); !found {
		rw.cacheEntry.ScanRequests.Add(1)
	}

	// Continue with the original method.
	rw.ResponseWriter.WriteHeader(code)
}
