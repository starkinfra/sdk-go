package sdk

import (
	"fmt"
	"os"
	"testing"

	StrBacenPayment "github.com/starkinfra/sdk-go/starkinfra/strbacenpayment"
	StrBacenPaymentRequest "github.com/starkinfra/sdk-go/starkinfra/strbacenpaymentrequest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStrBacenPaymentQuery(t *testing.T) {
	requireStrSandbox(t)

	payments, errorChannel := StrBacenPayment.Query(map[string]interface{}{"limit": 5}, nil)

	got := drainStr(t, payments, errorChannel)

	for _, payment := range got {
		assert.NotEmpty(t, payment.Id)
	}
	assert.True(t, len(got) <= 5)
}

func TestStrBacenPaymentPage(t *testing.T) {
	requireStrSandbox(t)

	payments, _, err := StrBacenPayment.Page(map[string]interface{}{"limit": 2}, nil)

	requireNoStarkErrors(t, err)
	assert.True(t, len(payments) <= 2)
}

func TestStrBacenPaymentGet(t *testing.T) {
	requireStrSandbox(t)
	payments, _, err := StrBacenPayment.Page(map[string]interface{}{"limit": 1}, nil)
	requireNoStarkErrors(t, err)
	if len(payments) == 0 {
		t.Skip("no Bacen payment in the sandbox")
	}

	payment, err := StrBacenPayment.Get(payments[0].Id, nil)

	requireNoStarkErrors(t, err)
	assert.Equal(t, payments[0].Id, payment.Id)
}

func TestStrBacenPaymentCreate(t *testing.T) {
	requireStrSandboxWrites(t)
	requestId := os.Getenv("STR_SANDBOX_BACEN_PAYMENT_REQUEST_ID")
	if requestId == "" {
		t.Skip("set STR_SANDBOX_BACEN_PAYMENT_REQUEST_ID to the id of a Bacen payment request of the sandbox participant")
	}
	request, err := StrBacenPaymentRequest.Get(requestId, nil)
	requireNoStarkErrors(t, err)
	require.Equal(t, "created", request.Status, "the Bacen payment request must be open for payment")
	require.NotNil(t, request.Created)
	// No filter finds payments by original end-to-end id, so scan those created since the request arrived.
	since := request.Created.AddDate(0, 0, -1).Format("2006-01-02")
	payments, errorChannel := StrBacenPayment.Query(map[string]interface{}{"after": since}, nil)
	for _, payment := range drainStr(t, payments, errorChannel) {
		require.NotEqual(t, request.EndToEndId, payment.OriginalEndToEndId, "the Bacen payment request already has payment %s (%s)", payment.Id, payment.Status)
	}
	externalId := fmt.Sprintf("str-bacen-payment-test-%s", request.Id)

	created, err := StrBacenPayment.Create([]StrBacenPayment.StrBacenPayment{{
		Amount:             request.Amount,
		OriginalEndToEndId: request.EndToEndId,
		ExternalId:         externalId,
		Description:        "Bacen payment test",
		Tags:               []string{"bacen-payments"},
	}}, nil)

	requireNoStarkErrors(t, err)
	if assert.Len(t, created, 1) {
		assert.Equal(t, "created", created[0].Status)
		assert.Equal(t, request.Amount, created[0].Amount)
		assert.Equal(t, request.EndToEndId, created[0].OriginalEndToEndId)
		assert.Equal(t, externalId, created[0].ExternalId)
	}
}
