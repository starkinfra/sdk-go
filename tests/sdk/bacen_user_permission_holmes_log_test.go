package sdk

import (
	"testing"

	Log "github.com/starkinfra/sdk-go/starkinfra/bacenuserpermissionholmes/log"
	"github.com/stretchr/testify/assert"
)

func TestBacenUserPermissionHolmesLogQuery(t *testing.T) {
	requireStrSandbox(t)

	logs, errorChannel := Log.Query(map[string]interface{}{"limit": 5}, nil)

	got := drainStr(t, logs, errorChannel)

	for _, log := range got {
		assert.NotEmpty(t, log.Id)
	}
	assert.True(t, len(got) <= 5)
}

func TestBacenUserPermissionHolmesLogGet(t *testing.T) {
	requireStrSandbox(t)
	logs, _, err := Log.Page(map[string]interface{}{"limit": 1}, nil)
	requireNoStarkErrors(t, err)
	if len(logs) == 0 {
		t.Skip("no permission query log in the sandbox")
	}

	log, err := Log.Get(logs[0].Id, nil)

	requireNoStarkErrors(t, err)
	assert.Equal(t, logs[0].Id, log.Id)
}
