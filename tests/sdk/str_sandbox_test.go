package sdk

import (
	"os"
	"testing"

	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/sdk-go/starkinfra"
	"github.com/starkinfra/sdk-go/tests/utils"
	"github.com/stretchr/testify/require"
)

// requireStrSandbox skips the test unless STR_SANDBOX=1 and sets the sandbox project as the user.
func requireStrSandbox(t *testing.T) {
	if os.Getenv("STR_SANDBOX") != "1" {
		t.Skip("set STR_SANDBOX=1 to call the STR sandbox")
	}
	starkinfra.User = utils.ExampleProject
}

// requireStrSandboxWrites also needs STR_SANDBOX_WRITES=1, because the test creates entities.
func requireStrSandboxWrites(t *testing.T) {
	requireStrSandbox(t)
	if os.Getenv("STR_SANDBOX_WRITES") != "1" {
		t.Skip("set STR_SANDBOX_WRITES=1 to create entities in the STR sandbox")
	}
}

func requireNoStarkErrors(t *testing.T, err Error.StarkErrors) {
	for _, e := range err.Errors {
		t.Errorf("code: %s, message: %s", e.Code, e.Message)
	}
	require.Nil(t, err.Errors)
}

// drainStr reads both channels of a Query until they are closed: the SDK closes the items only after
// the errors are read, so ranging over the items alone would block on a failure.
func drainStr[T any](t *testing.T, items chan T, errs chan Error.StarkErrors) []T {
	var got []T
	for items != nil || errs != nil {
		select {
		case item, open := <-items:
			if !open {
				items = nil
				continue
			}
			got = append(got, item)
		case err, open := <-errs:
			if !open {
				errs = nil
				continue
			}
			requireNoStarkErrors(t, err)
		}
	}
	return got
}
