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

func Test_HttpQuery_EncodesReservedCharacters(t *testing.T) {
	url := runHttpGetCapturingUrl(t,
		`http_get("https://x.test/p", query={"q": "a&b=c?d", "s": "two words", "p": "100%"})`)
	assert.Equal(t, "https://x.test/p?q=a%26b%3Dc%3Fd&s=two%20words&p=100%25", url)
}

func Test_HttpQuery_KeepsMapOrder(t *testing.T) {
	url := runHttpGetCapturingUrl(t, `http_get("https://x.test/p", query={"z": "1", "a": "2", "m": "3"})`)
	assert.Equal(t, "https://x.test/p?z=1&a=2&m=3", url)
}

func Test_HttpQuery_AppendsToExistingQuery(t *testing.T) {
	url := runHttpGetCapturingUrl(t, `http_get("https://x.test/p?a=1", query={"b": "x&y"})`)
	assert.Equal(t, "https://x.test/p?a=1&b=x%26y", url)
}

func Test_HttpQuery_AfterTrailingQuestionMark(t *testing.T) {
	url := runHttpGetCapturingUrl(t, `http_get("https://x.test/p?", query={"b": "1"})`)
	assert.Equal(t, "https://x.test/p?b=1", url)
}

func Test_HttpQuery_AfterTrailingAmpersand(t *testing.T) {
	url := runHttpGetCapturingUrl(t, `http_get("https://x.test/p?a=1&", query={"b": "1"})`)
	assert.Equal(t, "https://x.test/p?a=1&b=1", url)
}

func Test_HttpQuery_KeepsFragmentLast(t *testing.T) {
	url := runHttpGetCapturingUrl(t, `http_get("https://x.test/p?a=1#frag", query={"b": "2"})`)
	assert.Equal(t, "https://x.test/p?a=1&b=2#frag", url)
}

func Test_HttpQuery_EmptyMapLeavesUrlAlone(t *testing.T) {
	url := runHttpGetCapturingUrl(t, `http_get("https://x.test/p?a=1", query={})`)
	assert.Equal(t, "https://x.test/p?a=1", url)
}

func Test_HttpQuery_StringifiesScalarsAndRepeatsListKeys(t *testing.T) {
	url := runHttpGetCapturingUrl(t,
		`http_get("https://x.test/p", query={"n": 3, "f": 1.5, "b": true, "tag": ["a", "b c"]})`)
	assert.Equal(t, "https://x.test/p?n=3&f=1.5&b=true&tag=a&tag=b%20c", url)
}

func Test_HttpQuery_RejectsNullValue(t *testing.T) {
	script := `http_get("https://x.test/p", query={"a": null})`
	setupAndRunCode(t, script, "--mock-response", ".*:./responses/id_name.json", "--color=never")
	assertErrorContains(t, 1, "RAD30006", `Query value for key "a" must be a str, int, float, bool, or a list of them`)
}

func Test_HttpQuery_StringifiesScalarKeys(t *testing.T) {
	url := runHttpGetCapturingUrl(t, `http_get("https://x.test/p", query={1: "a", 1.5: "b", true: "c"})`)
	assert.Equal(t, "https://x.test/p?1=a&1.5=b&true=c", url)
}
