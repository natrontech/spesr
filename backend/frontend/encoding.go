package frontend

import (
	"slices"
	"strings"
)

// coding is a content coding SvelteKit writes a precompressed sidecar for, with the sidecar's file extension
type coding struct{ name, ext string }

// precompressed lists the sidecar codings in the order the server prefers them
var precompressed = []coding{{"br", ".br"}, {"gzip", ".gz"}}

// acceptedCodings returns the precompressed codings the Accept-Encoding header values list as a bare token, in the server's order
// An entry with parameters such as br;q=0 never matches, so the client then gets another listed coding or the uncompressed file
func acceptedCodings(header []string) []coding {
	tokens := strings.Split(strings.ToLower(strings.Join(header, ",")), ",")
	for i := range tokens {
		tokens[i] = strings.TrimSpace(tokens[i])
	}
	var accepted []coding
	for _, c := range precompressed {
		if slices.Contains(tokens, c.name) {
			accepted = append(accepted, c)
		}
	}
	return accepted
}
