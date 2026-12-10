//go:build unix

package testing

import (
	"os"
	"testing"
)

// The point of set_env over a script-local variable is that commands the
// script runs inherit it, so this spawns a real process to check.
func Test_SetEnv_VisibleToChildProcess(t *testing.T) {
	t.Setenv("RAD_TEST_SET_ENV", "")
	os.Unsetenv("RAD_TEST_SET_ENV")

	script := `
set_env("RAD_TEST_SET_ENV", "from rad")
out = $["printenv", "RAD_TEST_SET_ENV"]
print(out.trim())
`
	setupAndRun(t, NewTestParams(script, "--color=never").RealShell())
	assertOutput(t, stdOutBuffer, "from rad\n")
	assertNoErrors(t)
}
