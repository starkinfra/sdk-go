package sdk

import (
	"os"
	"testing"

	StrTedRequest "github.com/starkinfra/sdk-go/starkinfra/strtedrequest"
	StrTedReversal "github.com/starkinfra/sdk-go/starkinfra/strtedreversal"
	Example "github.com/starkinfra/sdk-go/tests/utils/generator"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStrTedReversalQuery(t *testing.T) {
	requireStrSandbox(t)

	reversals, errorChannel := StrTedReversal.Query(map[string]interface{}{"limit": 5}, nil)

	got := drainStr(t, reversals, errorChannel)

	for _, reversal := range got {
		assert.NotEmpty(t, reversal.Id)
	}
	assert.True(t, len(got) <= 5)
}

func TestStrTedReversalPage(t *testing.T) {
	requireStrSandbox(t)

	reversals, _, err := StrTedReversal.Page(map[string]interface{}{"limit": 2}, nil)

	requireNoStarkErrors(t, err)
	assert.True(t, len(reversals) <= 2)
}

func TestStrTedReversalGet(t *testing.T) {
	requireStrSandbox(t)
	reversals, _, err := StrTedReversal.Page(map[string]interface{}{"limit": 1}, nil)
	requireNoStarkErrors(t, err)
	if len(reversals) == 0 {
		t.Skip("no TED reversal in the sandbox")
	}

	reversal, err := StrTedReversal.Get(reversals[0].Id, nil)

	requireNoStarkErrors(t, err)
	assert.Equal(t, reversals[0].Id, reversal.Id)
}

func TestStrTedReversalCreate(t *testing.T) {
	requireStrSandboxWrites(t)
	tedId := os.Getenv("STR_SANDBOX_RECEIVED_TED_ID")
	if tedId == "" {
		t.Skip("set STR_SANDBOX_RECEIVED_TED_ID to the id of a TED the sandbox participant received")
	}
	ted, err := StrTedRequest.Get(tedId, nil)
	requireNoStarkErrors(t, err)
	require.Equal(t, "in", ted.Flow, "the TED must be received by the institution")
	require.Equal(t, "success", ted.Status, "the TED must be settled")
	reversals := Example.StrTedReversal(ted)
	require.GreaterOrEqual(t, ted.Amount, reversals[0].Amount, "the TED must cover the reversal")
	existing, _, err := StrTedReversal.Page(map[string]interface{}{
		"endToEndIds": []string{ted.EndToEndId},
		"limit":       1,
	}, nil)
	requireNoStarkErrors(t, err)
	require.Empty(t, existing, "the TED must not be reversed yet")

	created, err := StrTedReversal.Create(reversals, nil)

	requireNoStarkErrors(t, err)
	if assert.Len(t, created, 1) {
		assert.Equal(t, "created", created[0].Status)
		assert.Equal(t, reversals[0].Amount, created[0].Amount)
		assert.Equal(t, ted.EndToEndId, created[0].EndToEndId)
		assert.Equal(t, reversals[0].ExternalId, created[0].ExternalId)
	}
}
