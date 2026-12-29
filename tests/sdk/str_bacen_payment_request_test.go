package sdk

import (
	"testing"

	StrBacenPaymentRequest "github.com/starkinfra/sdk-go/starkinfra/strbacenpaymentrequest"
	"github.com/stretchr/testify/assert"
)

func TestStrBacenPaymentRequestQuery(t *testing.T) {
	requireStrSandbox(t)

	requests, errorChannel := StrBacenPaymentRequest.Query(map[string]interface{}{"limit": 5}, nil)

	got := drainStr(t, requests, errorChannel)

	for _, request := range got {
		assert.NotEmpty(t, request.Id)
	}
	assert.True(t, len(got) <= 5)
}

func TestStrBacenPaymentRequestPage(t *testing.T) {
	requireStrSandbox(t)

	requests, _, err := StrBacenPaymentRequest.Page(map[string]interface{}{"limit": 2}, nil)

	requireNoStarkErrors(t, err)
	assert.True(t, len(requests) <= 2)
}

func TestStrBacenPaymentRequestGet(t *testing.T) {
	requireStrSandbox(t)
	requests, _, err := StrBacenPaymentRequest.Page(map[string]interface{}{"limit": 1}, nil)
	requireNoStarkErrors(t, err)
	if len(requests) == 0 {
		t.Skip("no Bacen payment request in the sandbox")
	}

	request, err := StrBacenPaymentRequest.Get(requests[0].Id, nil)

	requireNoStarkErrors(t, err)
	assert.Equal(t, requests[0].Id, request.Id)
}
