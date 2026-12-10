package testing

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func runHttpPostWithJson(t *testing.T, headersArg string) map[string][]string {
	t.Helper()
	script := `
url = "http://example.com/api"
r = http_post(url, json={"a": 1}` + headersArg + `)
`
	setupAndRunCode(t, script, "--mock-response", ".*:./responses/id_name.json", "--color=never")
	assertNoErrors(t)
	assert.Len(t, httpInvocations, 1)
	return httpInvocations[0].RequestDef.Headers
}

func Test_HttpJson_SetsContentTypeWithoutHeaders(t *testing.T) {
	headers := runHttpPostWithJson(t, "")
	assert.Equal(t, map[string][]string{"Content-Type": {"application/json"}}, headers)
}

func Test_HttpJson_SetsContentTypeAlongsideOtherHeaders(t *testing.T) {
	headers := runHttpPostWithJson(t, `, headers={"Authorization": "Bearer x"}`)
	assert.Equal(t, map[string][]string{
		"Authorization": {"Bearer x"},
		"Content-Type":  {"application/json"},
	}, headers)
}

func Test_HttpJson_KeepsCallersContentType(t *testing.T) {
	headers := runHttpPostWithJson(t, `, headers={"Content-Type": "text/plain"}`)
	assert.Equal(t, map[string][]string{"Content-Type": {"text/plain"}}, headers)
}

func Test_HttpJson_KeepsCallersContentTypeInAnyCase(t *testing.T) {
	headers := runHttpPostWithJson(t, `, headers={"content-type": "text/plain"}`)
	assert.Equal(t, map[string][]string{"content-type": {"text/plain"}}, headers)
}
