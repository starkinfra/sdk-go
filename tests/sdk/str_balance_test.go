package sdk

import (
	"testing"

	StrBalance "github.com/starkinfra/sdk-go/starkinfra/strbalance"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStrBalanceQuery(t *testing.T) {
	requireStrSandbox(t)

	balances, errorChannel := StrBalance.Query(nil)

	got := drainStr(t, balances, errorChannel)

	require.NotEmpty(t, got)
	for _, balance := range got {
		assert.NotEmpty(t, balance.Id)
		assert.Contains(t, []string{"settlement", "electronic"}, balance.Type)
	}
}
