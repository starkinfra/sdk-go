package sdk

import (
	"fmt"
	"testing"
	"time"

	StrInternalRequest "github.com/starkinfra/sdk-go/starkinfra/strinternalrequest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStrInternalRequestQuery(t *testing.T) {
	requireStrSandbox(t)

	requests, errorChannel := StrInternalRequest.Query(map[string]interface{}{"limit": 5}, nil)

	got := drainStr(t, requests, errorChannel)

	for _, request := range got {
		assert.NotEmpty(t, request.Id)
	}
	assert.True(t, len(got) <= 5)
}

func TestStrInternalRequestPage(t *testing.T) {
	requireStrSandbox(t)

	requests, _, err := StrInternalRequest.Page(map[string]interface{}{"limit": 2}, nil)

	requireNoStarkErrors(t, err)
	assert.True(t, len(requests) <= 2)
}

func TestStrInternalRequestGet(t *testing.T) {
	requireStrSandbox(t)
	requests, _, err := StrInternalRequest.Page(map[string]interface{}{"limit": 1}, nil)
	requireNoStarkErrors(t, err)
	if len(requests) == 0 {
		t.Skip("no internal request in the sandbox")
	}

	request, err := StrInternalRequest.Get(requests[0].Id, nil)

	requireNoStarkErrors(t, err)
	assert.Equal(t, requests[0].Id, request.Id)
}

func TestStrInternalRequestCreate(t *testing.T) {
	requireStrSandboxWrites(t)

	requests, err := StrInternalRequest.Create([]StrInternalRequest.StrInternalRequest{{
		Amount:              100,
		ExternalId:          fmt.Sprintf("str-internal-request-test-%d", time.Now().UnixNano()),
		SenderAccountType:   "settlement",
		ReceiverAccountType: "instant",
		Description:         "Fund instant account",
		Tags:                []string{"treasury"},
	}}, nil)

	requireNoStarkErrors(t, err)
	require.Len(t, requests, 1)
	assert.Equal(t, "created", requests[0].Status)
}
