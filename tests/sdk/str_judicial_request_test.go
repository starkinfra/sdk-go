package sdk

import (
	"fmt"
	"os"
	"testing"
	"time"

	StrJudicialRequest "github.com/starkinfra/sdk-go/starkinfra/strjudicialrequest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStrJudicialRequestQuery(t *testing.T) {
	requireStrSandbox(t)

	requests, errorChannel := StrJudicialRequest.Query(map[string]interface{}{"limit": 5}, nil)

	got := drainStr(t, requests, errorChannel)

	for _, request := range got {
		assert.NotEmpty(t, request.Id)
	}
	assert.True(t, len(got) <= 5)
}

func TestStrJudicialRequestPage(t *testing.T) {
	requireStrSandbox(t)

	requests, _, err := StrJudicialRequest.Page(map[string]interface{}{"limit": 2}, nil)

	requireNoStarkErrors(t, err)
	assert.True(t, len(requests) <= 2)
}

func TestStrJudicialRequestGet(t *testing.T) {
	requireStrSandbox(t)
	requests, _, err := StrJudicialRequest.Page(map[string]interface{}{"limit": 1}, nil)
	requireNoStarkErrors(t, err)
	if len(requests) == 0 {
		t.Skip("no judicial request in the sandbox")
	}

	request, err := StrJudicialRequest.Get(requests[0].Id, nil)

	requireNoStarkErrors(t, err)
	assert.Equal(t, requests[0].Id, request.Id)
}

func TestStrJudicialRequestCreate(t *testing.T) {
	requireStrSandboxWrites(t)
	bankCode := os.Getenv("SANDBOX_BANK_CODE")
	if bankCode == "" {
		t.Skip("set SANDBOX_BANK_CODE to the bank code of your own participant")
	}

	requests, err := StrJudicialRequest.Create([]StrJudicialRequest.StrJudicialRequest{{
		Amount:              100,
		ExternalId:          fmt.Sprintf("str-judicial-request-test-%d", time.Now().UnixNano()),
		ReconciliationId:    "0001234567890",
		SenderName:          "Jamie Lannister",
		SenderTaxId:         "012.345.678-90",
		ReceiverBankCode:    bankCode,
		SenderAccountNumber: "76543-8",
		SenderBranchCode:    "1234",
		SenderAccountType:   "checking",
		Description:         "Court order 0001234",
		Tags:                []string{"court-order"},
	}}, nil)

	requireNoStarkErrors(t, err)
	require.Len(t, requests, 1)
	assert.Equal(t, "created", requests[0].Status)
}
