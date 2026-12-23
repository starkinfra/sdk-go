package sdk

import (
	"fmt"
	"os"
	"testing"
	"time"

	StrTedRequest "github.com/starkinfra/sdk-go/starkinfra/strtedrequest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStrTedRequestQuery(t *testing.T) {
	requireStrSandbox(t)

	requests, errorChannel := StrTedRequest.Query(map[string]interface{}{"limit": 5}, nil)

	got := drainStr(t, requests, errorChannel)

	for _, request := range got {
		assert.NotEmpty(t, request.Id)
	}
	assert.True(t, len(got) <= 5)
}

func TestStrTedRequestPage(t *testing.T) {
	requireStrSandbox(t)

	requests, _, err := StrTedRequest.Page(map[string]interface{}{"limit": 2}, nil)

	requireNoStarkErrors(t, err)
	assert.True(t, len(requests) <= 2)
}

func TestStrTedRequestGet(t *testing.T) {
	requireStrSandbox(t)
	requests, _, err := StrTedRequest.Page(map[string]interface{}{"limit": 1}, nil)
	requireNoStarkErrors(t, err)
	if len(requests) == 0 {
		t.Skip("no TED request in the sandbox")
	}

	request, err := StrTedRequest.Get(requests[0].Id, nil)

	requireNoStarkErrors(t, err)
	assert.Equal(t, requests[0].Id, request.Id)
}

func TestStrTedRequestCreate(t *testing.T) {
	requireStrSandboxWrites(t)
	bankCode := os.Getenv("SANDBOX_BANK_CODE")
	if bankCode == "" {
		t.Skip("set SANDBOX_BANK_CODE to the bank code the sandbox TED is sent to")
	}

	requests, err := StrTedRequest.Create([]StrTedRequest.StrTedRequest{{
		Amount:                100,
		ExternalId:            fmt.Sprintf("str-ted-request-test-%d", time.Now().UnixNano()),
		SenderAccountNumber:   "76543-8",
		SenderBranchCode:      "1234",
		SenderAccountType:     "checking",
		SenderName:            "Jamie Lannister",
		SenderTaxId:           "012.345.678-90",
		ReceiverBankCode:      bankCode,
		ReceiverAccountNumber: "12345-6",
		ReceiverBranchCode:    "0001",
		ReceiverAccountType:   "checking",
		ReceiverName:          "Arya Stark",
		ReceiverTaxId:         "123.456.789-09",
		Description:           "Invoice 1234",
		Tags:                  []string{"invoice-1234"},
	}}, nil)

	requireNoStarkErrors(t, err)
	require.Len(t, requests, 1)
	assert.Equal(t, "created", requests[0].Status)
}
