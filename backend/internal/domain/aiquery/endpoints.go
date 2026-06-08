package aiquery

import (
	"net/url"
	"regexp"
	"strings"
)

var apiVersionSegmentPattern = regexp.MustCompile(`(?i)^v\d+[a-z0-9.-]*$`)

// NormalizeEndpointBaseURL keeps provider-specific versioned paths such as
// /api/v3 intact, and adds /v1 for versionless OpenAI/Anthropic-compatible roots.
func NormalizeEndpointBaseURL(protocol, endpoint string) string {
	cleanEndpoint := strings.TrimRight(strings.TrimSpace(endpoint), "/")
	if cleanEndpoint == "" {
		return ""
	}
	if !shouldUseVersionedEndpoint(protocol) {
		return cleanEndpoint
	}
	parsed, err := url.Parse(cleanEndpoint)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return cleanEndpoint
	}
	if hasAPIVersionSegment(parsed.Path) {
		return cleanEndpoint
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/") + "/v1"
	return strings.TrimRight(parsed.String(), "/")
}

func shouldUseVersionedEndpoint(protocol string) bool {
	switch strings.ToLower(strings.TrimSpace(protocol)) {
	case "", "chat", "response", "responses", "anthropic", "claude":
		return true
	default:
		return true
	}
}

func hasAPIVersionSegment(path string) bool {
	for _, segment := range strings.Split(strings.Trim(path, "/"), "/") {
		if apiVersionSegmentPattern.MatchString(segment) {
			return true
		}
	}
	return false
}
