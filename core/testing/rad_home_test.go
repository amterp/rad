package testing

import (
	"testing"

	"github.com/amterp/rad/core"
	"github.com/stretchr/testify/assert"
)

// Rad resolves its home directory while the globals are being set up, before
// any printer exists, so this runs the runner's constructor directly rather
// than going through setupAndRun.
func Test_RadHome_MissingHomeAndRadHomeExitsCleanly(t *testing.T) {
	t.Setenv("RAD_HOME", "")
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "") // os.UserHomeDir reads this instead of HOME on Windows
	resetTestState()

	input := runnerInput
	input.RadHome = nil

	func() {
		defer func() {
			r := recover()
			_, isExit := r.(*core.RadAbort)
			assert.True(t, isExit, "expected rad to exit, got panic: %v", r)
		}()
		core.NewRadRunner(input)
	}()

	assertErrorContains(t, 1, "Unable to determine home directory for rad", "RAD_HOME")
}
