package sdk

import (
	"fmt"
	"os"
	"testing"
	"time"

	StrInstitutionRequest "github.com/starkinfra/sdk-go/starkinfra/strinstitutionrequest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStrInstitutionRequestQuery(t *testing.T) {
	requireStrSandbox(t)

	requests, errorChannel := StrInstitutionRequest.Query(map[string]interface{}{"limit": 5}, nil)

	got := drainStr(t, requests, errorChannel)

	for _, request := range got {
		assert.NotEmpty(t, request.Id)
	}
	assert.True(t, len(got) <= 5)
}

func TestStrInstitutionRequestPage(t *testing.T) {
	requireStrSandbox(t)

	requests, _, err := StrInstitutionRequest.Page(map[string]interface{}{"limit": 2}, nil)

	requireNoStarkErrors(t, err)
	assert.True(t, len(requests) <= 2)
}

func TestStrInstitutionRequestGet(t *testing.T) {
	requireStrSandbox(t)
	requests, _, err := StrInstitutionRequest.Page(map[string]interface{}{"limit": 1}, nil)
	requireNoStarkErrors(t, err)
	if len(requests) == 0 {
		t.Skip("no institution request in the sandbox")
	}

	request, err := StrInstitutionRequest.Get(requests[0].Id, nil)

	requireNoStarkErrors(t, err)
	assert.Equal(t, requests[0].Id, request.Id)
}

func TestStrInstitutionRequestCreate(t *testing.T) {
	requireStrSandboxWrites(t)
	bankCode := os.Getenv("SANDBOX_BANK_CODE")
	if bankCode == "" {
		t.Skip("set SANDBOX_BANK_CODE to the bank code of your own participant")
	}

	requests, err := StrInstitutionRequest.Create([]StrInstitutionRequest.StrInstitutionRequest{{
		Amount:           100,
		ExternalId:       fmt.Sprintf("str-institution-request-test-%d", time.Now().UnixNano()),
		BankCode:         bankCode,
		Reason:           "settlementCorrection",
		ReconciliationId: "adj-0001",
		Description:      "Settlement adjustment",
		Tags:             []string{"settlement"},
	}}, nil)

	requireNoStarkErrors(t, err)
	require.Len(t, requests, 1)
	assert.Equal(t, "created", requests[0].Status)
}
