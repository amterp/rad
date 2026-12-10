package testing

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/amterp/rad/core"
	"github.com/stretchr/testify/assert"
)

func runHttpGetCapturingTimeout(t *testing.T, timeoutArg string) time.Duration {
	t.Helper()
	script := `http_get("https://x.test/p"` + timeoutArg + `)`
	setupAndRunCode(t, script, "--mock-response", ".*:./responses/id_name.json", "--color=never")
	assertNoErrors(t)
	assert.Len(t, httpInvocations, 1)
	return httpInvocations[0].RequestDef.Timeout
}

func Test_HttpTimeout_DefaultsToNone(t *testing.T) {
	assert.Equal(t, time.Duration(0), runHttpGetCapturingTimeout(t, ""))
}

func Test_HttpTimeout_IntIsSeconds(t *testing.T) {
	assert.Equal(t, 2*time.Second, runHttpGetCapturingTimeout(t, ", timeout=2"))
}

func Test_HttpTimeout_FloatIsSeconds(t *testing.T) {
	assert.Equal(t, 1500*time.Millisecond, runHttpGetCapturingTimeout(t, ", timeout=1.5"))
}

func Test_HttpTimeout_DurationString(t *testing.T) {
	assert.Equal(t, 500*time.Millisecond, runHttpGetCapturingTimeout(t, `, timeout="500ms"`))
}

func Test_HttpTimeout_RejectsInvalidString(t *testing.T) {
	setupAndRunCode(t, `http_get("https://x.test/p", timeout="soon")`, "--color=never")
	assertErrorContains(t, 1, "RAD20043", `Invalid timeout "soon"`)
}

func Test_HttpTimeout_RejectsZero(t *testing.T) {
	setupAndRunCode(t, `http_get("https://x.test/p", timeout=0)`, "--color=never")
	assertErrorContains(t, 1, "RAD20017", "Timeout must be positive, got 0")
}

func Test_HttpTimeout_RejectsNegative(t *testing.T) {
	setupAndRunCode(t, `http_get("https://x.test/p", timeout="-1s")`, "--color=never")
	assertErrorContains(t, 1, "RAD20017", `Timeout must be positive, got "-1s"`)
}

// The script tests above stop at the mock; these run a real server so the
// timeout has to cut off an actual in-flight request.

func useRealClock(t *testing.T) {
	t.Helper()
	prev := core.RClock
	core.RClock = core.NewRealClock()
	t.Cleanup(func() { core.RClock = prev })
}

func Test_Requester_TimesOutHungServer(t *testing.T) {
	useRealClock(t)
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer server.Close()
	defer close(release)

	def := core.NewRequestDef("GET", server.URL, nil, nil)
	def.Quiet = true
	def.Timeout = 50 * time.Millisecond

	start := time.Now()
	resp := core.NewRequester().Request(context.Background(), def)

	assert.Less(t, time.Since(start), 5*time.Second)
	assert.False(t, resp.Success)
	assert.Nil(t, resp.StatusCode)
	if assert.NotNil(t, resp.Error) {
		assert.Equal(t, "Request timed out after 50ms", *resp.Error)
	}
}

func Test_Requester_FastServerWithinTimeout(t *testing.T) {
	useRealClock(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ok": true}`))
	}))
	defer server.Close()

	def := core.NewRequestDef("GET", server.URL, nil, nil)
	def.Quiet = true
	def.Timeout = 5 * time.Second

	resp := core.NewRequester().Request(context.Background(), def)

	assert.True(t, resp.Success)
	assert.Nil(t, resp.Error)
}

func Test_Requester_SignalCancelIsNotReportedAsTimeout(t *testing.T) {
	useRealClock(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	def := core.NewRequestDef("GET", server.URL, nil, nil)
	def.Quiet = true
	def.Timeout = 5 * time.Second

	resp := core.NewRequester().Request(ctx, def)

	assert.False(t, resp.Success)
	if assert.NotNil(t, resp.Error) {
		assert.NotContains(t, *resp.Error, "timed out")
	}
}
