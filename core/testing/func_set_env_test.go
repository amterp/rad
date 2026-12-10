package testing

import (
	"os"
	"testing"
)

func Test_SetEnv_ThenGetEnv(t *testing.T) {
	t.Setenv("RAD_TEST_SET_ENV", "")
	os.Unsetenv("RAD_TEST_SET_ENV")

	script := `
set_env("RAD_TEST_SET_ENV", "hello world")
print(get_env("RAD_TEST_SET_ENV"))
`
	setupAndRunCode(t, script, "--color=never")
	assertOnlyOutput(t, stdOutBuffer, "hello world\n")
	assertNoErrors(t)
}

func Test_SetEnv_Overwrites(t *testing.T) {
	t.Setenv("RAD_TEST_SET_ENV", "before")

	script := `
set_env("RAD_TEST_SET_ENV", "after")
print(get_env("RAD_TEST_SET_ENV"))
`
	setupAndRunCode(t, script, "--color=never")
	assertOnlyOutput(t, stdOutBuffer, "after\n")
	assertNoErrors(t)
}

func Test_UnsetEnv_RemovesVar(t *testing.T) {
	t.Setenv("RAD_TEST_SET_ENV", "present")

	script := `
unset_env("RAD_TEST_SET_ENV")
print("[" + get_env("RAD_TEST_SET_ENV") + "]")
`
	setupAndRunCode(t, script, "--color=never")
	assertOnlyOutput(t, stdOutBuffer, "[]\n")
	assertNoErrors(t)
	if _, ok := os.LookupEnv("RAD_TEST_SET_ENV"); ok {
		t.Errorf("expected RAD_TEST_SET_ENV to be unset")
	}
}

func Test_UnsetEnv_MissingVarIsNoOp(t *testing.T) {
	t.Setenv("RAD_TEST_SET_ENV", "")
	os.Unsetenv("RAD_TEST_SET_ENV")

	script := `
unset_env("RAD_TEST_SET_ENV")
print("ok")
`
	setupAndRunCode(t, script, "--color=never")
	assertOnlyOutput(t, stdOutBuffer, "ok\n")
	assertNoErrors(t)
}

func Test_SetEnv_InvalidNamesAreCatchable(t *testing.T) {
	script := `
for name in ["", "A=B"]:
    err = set_env(name, "x") catch:
        print("set:", err)
    err = unset_env(name) catch:
        print("unset:", err)
`
	setupAndRunCode(t, script, "--color=never")
	assertOnlyOutput(t, stdOutBuffer, `set: Invalid environment variable name ""
unset: Invalid environment variable name ""
set: Invalid environment variable name "A=B"
unset: Invalid environment variable name "A=B"
`)
	assertNoErrors(t)
}
