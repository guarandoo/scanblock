package scanblock

import (
	"net/http"
	"sort"
)

// ResponseWriter is used to wrap given response writers.
type ResponseWriter struct {
	http.ResponseWriter

	cacheEntry         *CacheEntry
	excludeStatusCodes []int
}

// WriteHeader adds custom handling to the wrapped WriterHeader method.
func (rw *ResponseWriter) WriteHeader(code int) {
	idx := sort.SearchInts(rw.excludeStatusCodes, code)
	if found := idx < len(rw.excludeStatusCodes) && rw.excludeStatusCodes[idx] == code; !found {
		rw.cacheEntry.ScanRequests.Add(1)
	}

	// Continue with the original method.
	rw.ResponseWriter.WriteHeader(code)
}
