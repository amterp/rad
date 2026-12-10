package testing

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func runHttpGetCapturingUrl(t *testing.T, script string) string {
	t.Helper()
	setupAndRunCode(t, script, "--mock-response", ".*:./responses/id_name.json", "--color=never")
	assertNoErrors(t)
	assert.Len(t, httpInvocations, 1)
	return httpInvocations[0].RequestDef.Url
}

func Test_UrlEncode_IsNotEncodedAgainByHttp(t *testing.T) {
	url := runHttpGetCapturingUrl(t, `http_get("https://x.test/p?q=" + url_encode("a&b c%=d"))`)
	assert.Equal(t, "https://x.test/p?q=a%26b%20c%25%3Dd", url)
}
