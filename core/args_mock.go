package core

import (
	"errors"
	"strings"
)

type MockResponse struct {
	Pattern  string
	FilePath string
}

// ParseMockResponse splits a --mock-response value of the form <url-regex>:<file-path>.
//
// It splits on the last colon, since URL patterns often contain colons (http://, ports)
// while file paths rarely do. The exception is a Windows drive letter: in
// `.*:C:\resp.json` the last colon belongs to the path, so when the text after the last
// colon starts with a slash and the text between it and the previous colon is a single
// letter, the split moves back to that previous colon. This applies on every platform so
// a value parses the same everywhere.
func ParseMockResponse(value string) (MockResponse, error) {
	split := strings.LastIndex(value, ":")
	if split == -1 {
		return MockResponse{}, errMockResponseFormat
	}

	if isDriveLetterColon(value, split) {
		split = strings.LastIndex(value[:split], ":")
	}

	pattern, path := value[:split], value[split+1:]
	if pattern == "" || path == "" {
		return MockResponse{}, errMockResponseFormat
	}
	return MockResponse{Pattern: pattern, FilePath: path}, nil
}

// isDriveLetterColon reports whether the colon at idx is the `C:` of a Windows drive
// letter that itself follows a separating colon, as in `pattern:C:\path`.
func isDriveLetterColon(value string, idx int) bool {
	rest := value[idx+1:]
	if !strings.HasPrefix(rest, `\`) && !strings.HasPrefix(rest, "/") {
		return false
	}
	if idx < 2 || value[idx-2] != ':' {
		return false
	}
	letter := value[idx-1]
	return ('a' <= letter && letter <= 'z') || ('A' <= letter && letter <= 'Z')
}

var errMockResponseFormat = errors.New("expected <url-regex>:<file-path>")
