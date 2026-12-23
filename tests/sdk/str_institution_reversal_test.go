package sdk

import (
	"fmt"
	"os"
	"testing"

	StrInstitutionRequest "github.com/starkinfra/sdk-go/starkinfra/strinstitutionrequest"
	StrInstitutionReversal "github.com/starkinfra/sdk-go/starkinfra/strinstitutionreversal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const strInstitutionReversalAmount = 100

func TestStrInstitutionReversalQuery(t *testing.T) {
	requireStrSandbox(t)

	reversals, errorChannel := StrInstitutionReversal.Query(map[string]interface{}{"limit": 5}, nil)

	got := drainStr(t, reversals, errorChannel)

	for _, reversal := range got {
		assert.NotEmpty(t, reversal.Id)
	}
	assert.True(t, len(got) <= 5)
}

func TestStrInstitutionReversalPage(t *testing.T) {
	requireStrSandbox(t)

	reversals, _, err := StrInstitutionReversal.Page(map[string]interface{}{"limit": 2}, nil)

	requireNoStarkErrors(t, err)
	assert.True(t, len(reversals) <= 2)
}

func TestStrInstitutionReversalGet(t *testing.T) {
	requireStrSandbox(t)
	reversals, _, err := StrInstitutionReversal.Page(map[string]interface{}{"limit": 1}, nil)
	requireNoStarkErrors(t, err)
	if len(reversals) == 0 {
		t.Skip("no institution reversal in the sandbox")
	}

	reversal, err := StrInstitutionReversal.Get(reversals[0].Id, nil)

	requireNoStarkErrors(t, err)
	assert.Equal(t, reversals[0].Id, reversal.Id)
}

func TestStrInstitutionReversalCreate(t *testing.T) {
	requireStrSandboxWrites(t)
	requestId := os.Getenv("STR_SANDBOX_RECEIVED_INSTITUTION_REQUEST_ID")
	if requestId == "" {
		t.Skip("set STR_SANDBOX_RECEIVED_INSTITUTION_REQUEST_ID to the id of an institution request the sandbox participant received")
	}
	request, err := StrInstitutionRequest.Get(requestId, nil)
	requireNoStarkErrors(t, err)
	require.Equal(t, "in", request.Flow, "the institution request must be received by the institution")
	require.Equal(t, "success", request.Status, "the institution request must be settled")
	require.GreaterOrEqual(t, request.Amount, strInstitutionReversalAmount, "the institution request must cover the reversal")
	existing, _, err := StrInstitutionReversal.Page(map[string]interface{}{
		"endToEndIds": []string{request.EndToEndId},
		"limit":       1,
	}, nil)
	requireNoStarkErrors(t, err)
	require.Empty(t, existing, "the institution request must not be reversed yet")
	externalId := fmt.Sprintf("str-institution-reversal-test-%s", request.Id)

	reversals, err := StrInstitutionReversal.Create([]StrInstitutionReversal.StrInstitutionReversal{{
		Amount:      strInstitutionReversalAmount,
		ExternalId:  externalId,
		EndToEndId:  request.EndToEndId,
		Reason:      "invalidAccount",
		Description: "Wrong account",
		Tags:        []string{"reversals"},
	}}, nil)

	requireNoStarkErrors(t, err)
	if assert.Len(t, reversals, 1) {
		assert.Equal(t, "created", reversals[0].Status)
		assert.Equal(t, strInstitutionReversalAmount, reversals[0].Amount)
		assert.Equal(t, request.EndToEndId, reversals[0].EndToEndId)
		assert.Equal(t, externalId, reversals[0].ExternalId)
	}
}
