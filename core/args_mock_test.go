package core

import "testing"

func TestParseMockResponse(t *testing.T) {
	tests := []struct {
		value   string
		pattern string
		path    string
	}{
		{".*:./responses/a.json", ".*", "./responses/a.json"},
		{"api.github.*:commits.json", "api.github.*", "commits.json"},
		{"http://127.0.0.1:9/a:a.json", "http://127.0.0.1:9/a", "a.json"},
		{`.*:C:\resp\a.json`, ".*", `C:\resp\a.json`},
		{"http://host:8080/a:C:/resp/a.json", "http://host:8080/a", "C:/resp/a.json"},
		// Not a drive letter: more than one character before the colon.
		{"http://host:8080/ab:/tmp/a.json", "http://host:8080/ab", "/tmp/a.json"},
		// Not a drive letter: the path doesn't start with a slash.
		{"x:C:a.json", "x:C", "a.json"},
	}
	for _, tt := range tests {
		got, err := ParseMockResponse(tt.value)
		if err != nil {
			t.Errorf("ParseMockResponse(%q) returned error: %v", tt.value, err)
			continue
		}
		if got.Pattern != tt.pattern || got.FilePath != tt.path {
			t.Errorf("ParseMockResponse(%q) = (%q, %q), want (%q, %q)",
				tt.value, got.Pattern, got.FilePath, tt.pattern, tt.path)
		}
	}
}

func TestParseMockResponseRejectsMalformedValues(t *testing.T) {
	for _, value := range []string{"asd", "", ":a.json", ".*:", ":"} {
		if got, err := ParseMockResponse(value); err == nil {
			t.Errorf("ParseMockResponse(%q) = %+v, want an error", value, got)
		}
	}
}
