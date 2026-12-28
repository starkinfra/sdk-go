package unit

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/starkbank/ecdsa-go/v3/ellipticcurve/curve"
	"github.com/starkbank/ecdsa-go/v3/ellipticcurve/ecdsa"
	"github.com/starkbank/ecdsa-go/v3/ellipticcurve/privatekey"
	"github.com/starkbank/ecdsa-go/v3/ellipticcurve/publickey"
	"github.com/starkinfra/core-go/starkcore/utils/cache"
	BacenUserPermissionHolmesLog "github.com/starkinfra/sdk-go/starkinfra/bacenuserpermissionholmes/log"
	BusinessIdentityLog "github.com/starkinfra/sdk-go/starkinfra/businessidentity/log"
	CreditHolmesLog "github.com/starkinfra/sdk-go/starkinfra/creditholmes/log"
	CreditNoteLog "github.com/starkinfra/sdk-go/starkinfra/creditnote/log"
	Event "github.com/starkinfra/sdk-go/starkinfra/event"
	IssuingCardLog "github.com/starkinfra/sdk-go/starkinfra/issuingcard/log"
	IssuingHolderLog "github.com/starkinfra/sdk-go/starkinfra/issuingholder/log"
	IssuingInvoiceLog "github.com/starkinfra/sdk-go/starkinfra/issuinginvoice/log"
	IssuingPurchaseLog "github.com/starkinfra/sdk-go/starkinfra/issuingpurchase/log"
	IssuingTokenLog "github.com/starkinfra/sdk-go/starkinfra/issuingtoken/log"
	PixChargebackLog "github.com/starkinfra/sdk-go/starkinfra/pixchargeback/log"
	PixClaimLog "github.com/starkinfra/sdk-go/starkinfra/pixclaim/log"
	PixDisputeLog "github.com/starkinfra/sdk-go/starkinfra/pixdispute/log"
	PixInfractionLog "github.com/starkinfra/sdk-go/starkinfra/pixinfraction/log"
	PixInternalTransactionReportLog "github.com/starkinfra/sdk-go/starkinfra/pixinternaltransactionreport/log"
	PixKeyLog "github.com/starkinfra/sdk-go/starkinfra/pixkey/log"
	PixPullRequestLog "github.com/starkinfra/sdk-go/starkinfra/pixpullrequest/log"
	PixPullSubscriptionLog "github.com/starkinfra/sdk-go/starkinfra/pixpullsubscription/log"
	PixRequestLog "github.com/starkinfra/sdk-go/starkinfra/pixrequest/log"
	PixReversalLog "github.com/starkinfra/sdk-go/starkinfra/pixreversal/log"
	StrBacenPaymentLog "github.com/starkinfra/sdk-go/starkinfra/strbacenpayment/log"
	StrBacenPaymentRequestLog "github.com/starkinfra/sdk-go/starkinfra/strbacenpaymentrequest/log"
	StrExternalRequestLog "github.com/starkinfra/sdk-go/starkinfra/strexternalrequest/log"
	StrInstitutionRequestLog "github.com/starkinfra/sdk-go/starkinfra/strinstitutionrequest/log"
	StrInstitutionReversalLog "github.com/starkinfra/sdk-go/starkinfra/strinstitutionreversal/log"
	StrInternalRequestLog "github.com/starkinfra/sdk-go/starkinfra/strinternalrequest/log"
	StrInternalRequestSchedulerLog "github.com/starkinfra/sdk-go/starkinfra/strinternalrequestscheduler/log"
	StrJudicialRequestLog "github.com/starkinfra/sdk-go/starkinfra/strjudicialrequest/log"
	StrTedRequestLog "github.com/starkinfra/sdk-go/starkinfra/strtedrequest/log"
	StrTedReversalLog "github.com/starkinfra/sdk-go/starkinfra/strtedreversal/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	eventsFixture   = "events"
	publicKeyCache  = "stark-public-key"
	publicKeyUrl    = "https://sandbox.api.starkinfra.com/v2//public-key?limit=10"
	signedEventName = "str-ted-request.out"
)

// strCheck asserts that an event holds the typed Log of one subscription, with the ids of the fixture.
type strCheck func(t *testing.T, event Event.Event, rawLog map[string]interface{})

// strTyped builds the check for log type L: the Log id and the id of its snapshot, found under snapshotKey, come from the fixture.
func strTyped[L any](snapshotKey string, snapshotId func(L) string, logId func(L) string) strCheck {
	return func(t *testing.T, event Event.Event, rawLog map[string]interface{}) {
		log, isTyped := event.Log.(L)
		require.True(t, isTyped, "log is %T", event.Log)
		assert.Equal(t, rawLog["id"], logId(log))
		snapshot := rawLog[snapshotKey].(map[string]interface{})
		assert.Equal(t, snapshot["id"], snapshotId(log))
	}
}

var strSubscriptionChecks = map[string]strCheck{
	"str-ted-request.in":             tedRequestCheck(),
	"str-ted-request.out":            tedRequestCheck(),
	"str-ted-reversal.in":            tedReversalCheck(),
	"str-ted-reversal.out":           tedReversalCheck(),
	"str-external-request.in":        externalRequestCheck(),
	"str-external-request.out":       externalRequestCheck(),
	"str-institution-request.in":     institutionRequestCheck(),
	"str-institution-request.out":    institutionRequestCheck(),
	"str-institution-reversal.in":    institutionReversalCheck(),
	"str-institution-reversal.out":   institutionReversalCheck(),
	"str-internal-request.in":        internalRequestCheck(),
	"str-internal-request.out":       internalRequestCheck(),
	"str-judicial-request.out":       strTyped("request", func(l StrJudicialRequestLog.Log) string { return l.Request.Id }, func(l StrJudicialRequestLog.Log) string { return l.Id }),
	"str-bacen-payment":              strTyped("payment", func(l StrBacenPaymentLog.Log) string { return l.Payment.Id }, func(l StrBacenPaymentLog.Log) string { return l.Id }),
	"str-bacen-payment-request":      strTyped("request", func(l StrBacenPaymentRequestLog.Log) string { return l.Request.Id }, func(l StrBacenPaymentRequestLog.Log) string { return l.Id }),
	"str-internal-request-scheduler": strTyped("scheduler", func(l StrInternalRequestSchedulerLog.Log) string { return l.Scheduler.Id }, func(l StrInternalRequestSchedulerLog.Log) string { return l.Id }),
	"bacen-user-permission-holmes":   strTyped("holmes", func(l BacenUserPermissionHolmesLog.Log) string { return l.Holmes.Id }, func(l BacenUserPermissionHolmesLog.Log) string { return l.Id }),
}

func tedRequestCheck() strCheck {
	return strTyped("request", func(l StrTedRequestLog.Log) string { return l.Request.Id }, func(l StrTedRequestLog.Log) string { return l.Id })
}

func tedReversalCheck() strCheck {
	return strTyped("reversal", func(l StrTedReversalLog.Log) string { return l.Reversal.Id }, func(l StrTedReversalLog.Log) string { return l.Id })
}

func externalRequestCheck() strCheck {
	return strTyped("request", func(l StrExternalRequestLog.Log) string { return l.Request.Id }, func(l StrExternalRequestLog.Log) string { return l.Id })
}

func institutionRequestCheck() strCheck {
	return strTyped("request", func(l StrInstitutionRequestLog.Log) string { return l.Request.Id }, func(l StrInstitutionRequestLog.Log) string { return l.Id })
}

func institutionReversalCheck() strCheck {
	return strTyped("reversal", func(l StrInstitutionReversalLog.Log) string { return l.Reversal.Id }, func(l StrInstitutionReversalLog.Log) string { return l.Id })
}

func internalRequestCheck() strCheck {
	return strTyped("request", func(l StrInternalRequestLog.Log) string { return l.Request.Id }, func(l StrInternalRequestLog.Log) string { return l.Id })
}

// pairedFamilies are the subscriptions that exist as .in and .out.
var pairedFamilies = []string{
	"str-ted-request",
	"str-ted-reversal",
	"str-external-request",
	"str-institution-request",
	"str-institution-reversal",
	"str-internal-request",
}

// rawStrSubscriptions have no Log struct and keep the raw map.
var rawStrSubscriptions = []string{"str-notification", "str-external-reversal.in", "str-external-reversal.out"}

// existingSubscriptions are the subscriptions ParseLog typed before STR, each with a check of its own type.
var existingSubscriptions = map[string]func(interface{}) bool{
	"pix-key":                         func(l interface{}) bool { _, ok := l.(PixKeyLog.Log); return ok },
	"pix-claim":                       func(l interface{}) bool { _, ok := l.(PixClaimLog.Log); return ok },
	"pix-chargeback":                  func(l interface{}) bool { _, ok := l.(PixChargebackLog.Log); return ok },
	"pix-infraction":                  func(l interface{}) bool { _, ok := l.(PixInfractionLog.Log); return ok },
	"pix-dispute":                     func(l interface{}) bool { _, ok := l.(PixDisputeLog.Log); return ok },
	"pix-request.in":                  func(l interface{}) bool { _, ok := l.(PixRequestLog.Log); return ok },
	"pix-request.out":                 func(l interface{}) bool { _, ok := l.(PixRequestLog.Log); return ok },
	"pix-reversal.in":                 func(l interface{}) bool { _, ok := l.(PixReversalLog.Log); return ok },
	"pix-reversal.out":                func(l interface{}) bool { _, ok := l.(PixReversalLog.Log); return ok },
	"issuing-card":                    func(l interface{}) bool { _, ok := l.(IssuingCardLog.Log); return ok },
	"issuing-invoice":                 func(l interface{}) bool { _, ok := l.(IssuingInvoiceLog.Log); return ok },
	"issuing-purchase":                func(l interface{}) bool { _, ok := l.(IssuingPurchaseLog.Log); return ok },
	"issuing-token":                   func(l interface{}) bool { _, ok := l.(IssuingTokenLog.Log); return ok },
	"credit-note":                     func(l interface{}) bool { _, ok := l.(CreditNoteLog.Log); return ok },
	"business-identity":               func(l interface{}) bool { _, ok := l.(BusinessIdentityLog.Log); return ok },
	"pix-pull-subscription":           func(l interface{}) bool { _, ok := l.(PixPullSubscriptionLog.Log); return ok },
	"pix-pull-request":                func(l interface{}) bool { _, ok := l.(PixPullRequestLog.Log); return ok },
	"credit-holmes":                   func(l interface{}) bool { _, ok := l.(CreditHolmesLog.Log); return ok },
	"issuing-holder":                  func(l interface{}) bool { _, ok := l.(IssuingHolderLog.Log); return ok },
	"pix-internal-transaction-report": func(l interface{}) bool { _, ok := l.(PixInternalTransactionReportLog.Log); return ok },
}

// strEventBody is the event the way the API delivers it, as the fixture holds it: {"event": {...}}.
func strEventBody(t *testing.T, subscription string) string {
	return fixture(t, eventsFixture, subscription)
}

// strEvent decodes a fixture the way Event.Parse and Event.Page do: the Log stays a raw map.
func strEvent(t *testing.T, subscription string) Event.Event {
	var wrapper struct{ Event Event.Event }
	require.NoError(t, json.Unmarshal([]byte(strEventBody(t, subscription)), &wrapper))
	return wrapper.Event
}

func strRawLog(t *testing.T, subscription string) map[string]interface{} {
	var wrapper struct {
		Event struct{ Log map[string]interface{} }
	}
	require.NoError(t, json.Unmarshal([]byte(strEventBody(t, subscription)), &wrapper))
	return wrapper.Event.Log
}

// strEventWith builds an event with the given subscription and log; logJson is the raw JSON of the log.
func strEventWith(t *testing.T, subscription string, logJson string) Event.Event {
	var event Event.Event
	body := `{"id": "1", "subscription": "` + subscription + `", "log": ` + logJson + `}`
	require.NoError(t, json.Unmarshal([]byte(body), &event))
	return event
}

func isRawLog(log interface{}) bool {
	_, isMap := log.(map[string]interface{})
	return isMap
}

func strSubscriptionNames() []string {
	var names []string
	for name := range strSubscriptionChecks {
		names = append(names, name)
	}
	return names
}

func TestStrEventHasSeventeenMappedSubscriptions(t *testing.T) {
	assert.Len(t, strSubscriptionChecks, 17)
	for _, family := range pairedFamilies {
		assert.Contains(t, strSubscriptionChecks, family+".in")
		assert.Contains(t, strSubscriptionChecks, family+".out")
	}
}

func TestStrEventEachSubscriptionBecomesItsLog(t *testing.T) {
	for subscription, check := range strSubscriptionChecks {
		t.Run(subscription, func(t *testing.T) {
			event := strEvent(t, subscription)
			assert.IsType(t, map[string]interface{}{}, event.Log)

			parsed, err := event.ParseLog()

			require.Nil(t, err.Errors)
			assert.Equal(t, subscription, parsed.Subscription)
			check(t, parsed, strRawLog(t, subscription))
		})
	}
}

func TestStrEventInAndOutGiveTheSameType(t *testing.T) {
	for _, family := range pairedFamilies {
		t.Run(family, func(t *testing.T) {
			in, errIn := strEvent(t, family+".in").ParseLog()
			out, errOut := strEvent(t, family+".out").ParseLog()

			require.Nil(t, errIn.Errors)
			require.Nil(t, errOut.Errors)
			assert.IsType(t, in.Log, out.Log)
			assert.False(t, isRawLog(in.Log))
		})
	}
}

func TestStrEventContainedNamesDoNotBorrowTheShorterLog(t *testing.T) {
	scheduler, err := strEvent(t, "str-internal-request-scheduler").ParseLog()
	require.Nil(t, err.Errors)
	assert.IsType(t, StrInternalRequestSchedulerLog.Log{}, scheduler.Log)
	_, isInternalRequest := scheduler.Log.(StrInternalRequestLog.Log)
	assert.False(t, isInternalRequest)

	request, err := strEvent(t, "str-bacen-payment-request").ParseLog()
	require.Nil(t, err.Errors)
	assert.IsType(t, StrBacenPaymentRequestLog.Log{}, request.Log)
	_, isPayment := request.Log.(StrBacenPaymentLog.Log)
	assert.False(t, isPayment)
}

func TestStrEventNearMissNamesKeepTheRawLog(t *testing.T) {
	names := []string{
		"str-ted-request.out.extra",
		"x-str-ted-request.out",
		"str-ted-request",
		"str-judicial-request.in",
		"STR-TED-REQUEST.OUT",
		"str-ted-request.out ",
		"str-barcode-payment.in",
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			event := strEvent(t, signedEventName)
			event.Subscription = name

			parsed, err := event.ParseLog()

			assert.Nil(t, err.Errors)
			assert.IsType(t, map[string]interface{}{}, parsed.Log)
			assert.Equal(t, name, parsed.Subscription)
		})
	}
}

func TestStrEventUnmappedStrSubscriptionsKeepTheRawLog(t *testing.T) {
	for _, subscription := range rawStrSubscriptions {
		t.Run(subscription, func(t *testing.T) {
			parsed, err := strEvent(t, subscription).ParseLog()

			assert.Nil(t, err.Errors)
			assert.Equal(t, strRawLog(t, subscription), parsed.Log)
		})
	}
}

func TestStrEventExistingSubscriptionsStillBecomeTheirLog(t *testing.T) {
	assert.Len(t, existingSubscriptions, 20)
	for subscription, isOwnType := range existingSubscriptions {
		t.Run(subscription, func(t *testing.T) {
			parsed, err := strEventWith(t, subscription, `{"id": "1"}`).ParseLog()

			require.Nil(t, err.Errors)
			assert.True(t, isOwnType(parsed.Log), "log is %T", parsed.Log)
			encoded, _ := json.Marshal(parsed.Log)
			assert.Contains(t, string(encoded), `"Id":"1"`)
		})
	}
}

func TestStrEventExistingUntypedSubscriptionStaysRaw(t *testing.T) {
	for _, subscription := range []string{"pix-key-holmes", "str-statement", "some-new-subscription", ""} {
		t.Run(subscription, func(t *testing.T) {
			parsed, err := strEventWith(t, subscription, `{"id": "1"}`).ParseLog()

			assert.Nil(t, err.Errors)
			assert.Equal(t, map[string]interface{}{"id": "1"}, parsed.Log)
		})
	}
}

func TestStrEventInvalidLogIsAnUnknownError(t *testing.T) {
	invalidLogs := map[string]string{
		"wrong field type": `{"id": 5}`,
		"string":           `"not a log"`,
		"array":            `[1, 2]`,
		"snapshot string":  `{"id": "1", "request": "x", "reversal": "x", "payment": "x", "scheduler": "x", "holmes": "x"}`,
	}
	for subscription := range strSubscriptionChecks {
		for name, logJson := range invalidLogs {
			t.Run(subscription+"/"+name, func(t *testing.T) {
				_, err := strEventWith(t, subscription, logJson).ParseLog()

				assert.Equal(t, []string{"unknownError"}, codesOf(err))
			})
		}
	}
}

func TestStrEventNullLogGivesTheZeroLog(t *testing.T) {
	for _, subscription := range strSubscriptionNames() {
		t.Run(subscription, func(t *testing.T) {
			event := strEventWith(t, subscription, `null`)
			assert.Nil(t, event.Log)

			parsed, err := event.ParseLog()

			assert.Nil(t, err.Errors)
			assert.NotNil(t, parsed.Log)
			assert.False(t, isRawLog(parsed.Log))
			zero, zeroErr := strEventWith(t, subscription, `{}`).ParseLog()
			require.Nil(t, zeroErr.Errors)
			assert.Equal(t, zero.Log, parsed.Log)
		})
	}
}

func TestStrEventDeliveryFieldsDoNotBreakDecoding(t *testing.T) {
	body := strEventBody(t, signedEventName)
	for _, field := range []string{"attempt", "delivered", "deliveredTo", "dependencyId", "nextAttemptTime"} {
		assert.Contains(t, body, `"`+field+`"`)
	}

	event := strEvent(t, signedEventName)

	assert.Equal(t, "5719405850615802", event.Id)
	assert.Equal(t, signedEventName, event.Subscription)
	assert.Equal(t, "4019167990849536", event.WorkspaceId)
	require.NotNil(t, event.Created)
	assert.Equal(t, mustParseTime("2022-01-01T00:00:02.000000+00:00").UTC(), event.Created.UTC())
}

func TestStrEventParseEventsOnAMixedList(t *testing.T) {
	events := []Event.Event{
		strEvent(t, "str-ted-request.in"),
		strEvent(t, "str-notification"),
		strEventWith(t, "pix-key", `{"id": "1"}`),
		strEventWith(t, "some-new-subscription", `{"id": "2"}`),
		strEvent(t, "bacen-user-permission-holmes"),
	}

	parsed, err := Event.ParseEvents(events)

	require.Nil(t, err.Errors)
	require.Len(t, parsed, 5)
	assert.IsType(t, StrTedRequestLog.Log{}, parsed[0].Log)
	assert.IsType(t, map[string]interface{}{}, parsed[1].Log)
	assert.IsType(t, PixKeyLog.Log{}, parsed[2].Log)
	assert.Equal(t, map[string]interface{}{"id": "2"}, parsed[3].Log)
	assert.IsType(t, BacenUserPermissionHolmesLog.Log{}, parsed[4].Log)
}

func TestStrEventParseEventsFailsOnOneBrokenStrLog(t *testing.T) {
	events := []Event.Event{
		strEvent(t, "str-ted-request.in"),
		strEventWith(t, "str-bacen-payment", `{"id": 5}`),
		strEvent(t, "str-notification"),
	}

	parsed, err := Event.ParseEvents(events)

	assert.Nil(t, parsed)
	assert.Equal(t, []string{"unknownError"}, codesOf(err))
}

// strPageBody wraps fixture events, and extra raw events, in the envelope of GET /v2/event.
func strPageBody(t *testing.T, subscriptions []string, extra ...string) string {
	var items []string
	for _, subscription := range subscriptions {
		var wrapper struct{ Event json.RawMessage }
		require.NoError(t, json.Unmarshal([]byte(strEventBody(t, subscription)), &wrapper))
		items = append(items, string(wrapper.Event))
	}
	items = append(items, extra...)
	return `{"cursor": "next-cursor", "events": [` + strings.Join(items, ",") + `]}`
}

func TestStrEventPageTypesEveryStrLog(t *testing.T) {
	subscriptions := append(strSubscriptionNames(), rawStrSubscriptions...)
	fake := fakeApi(t, ok(strPageBody(t, subscriptions)))

	events, cursor, err := Event.Page(nil, exampleUser(t))

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"event", fake.requests[0].Url)
	assert.Equal(t, "next-cursor", cursor)
	require.Len(t, events, len(subscriptions))
	for _, event := range events {
		check, isMapped := strSubscriptionChecks[event.Subscription]
		if !isMapped {
			assert.IsType(t, map[string]interface{}{}, event.Log, event.Subscription)
			continue
		}
		check(t, event, strRawLog(t, event.Subscription))
	}
}

// Typing the STR logs makes Event.Page fail on a broken STR log, as it already does for the other typed subscriptions.
func TestStrEventPageFailsOnOneBrokenStrLog(t *testing.T) {
	broken := `{"id": "9", "subscription": "str-ted-request.out", "log": {"id": 5}}`
	fakeApi(t, ok(strPageBody(t, []string{"str-ted-request.in"}, broken)))

	events, cursor, err := Event.Page(nil, exampleUser(t))

	assert.Nil(t, events)
	assert.Equal(t, "", cursor)
	assert.Equal(t, []string{"unknownError"}, codesOf(err))
}

func newEventKey() privatekey.PrivateKey {
	return privatekey.New(curve.Secp256k1)
}

func signContent(content string, key privatekey.PrivateKey) string {
	return ecdsa.Sign(content, &key).ToBase64()
}

// emptyKeyCache removes the public key the Core caches and restores it when the test ends.
func emptyKeyCache(t *testing.T) {
	saved, wasCached := cache.Cache[publicKeyCache]
	delete(cache.Cache, publicKeyCache)
	t.Cleanup(func() {
		delete(cache.Cache, publicKeyCache)
		if wasCached {
			cache.Cache[publicKeyCache] = saved
		}
	})
}

// publicKeysBody is the answer of GET /v2/public-key listing the public key of key.
func publicKeysBody(t *testing.T, key privatekey.PrivateKey) string {
	encoded, err := json.Marshal(map[string]interface{}{
		"publicKeys": []map[string]string{{"content": key.PublicKey().ToPem()}},
	})
	require.NoError(t, err)
	return string(encoded)
}

func TestStrEventParseTypesASignedStrEvent(t *testing.T) {
	emptyKeyCache(t)
	key := newEventKey()
	content := strEventBody(t, signedEventName)
	fake := fakeApi(t, ok(publicKeysBody(t, key)))

	event, err := Event.Parse(content, signContent(content, key), exampleUser(t))

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, publicKeyUrl, fake.requests[0].Url)
	assert.IsType(t, map[string]interface{}{}, event.Log)

	typed, err := event.ParseLog()

	require.Nil(t, err.Errors)
	strSubscriptionChecks[signedEventName](t, typed, strRawLog(t, signedEventName))
	assert.Equal(t, 150000, typed.Log.(StrTedRequestLog.Log).Request.Amount)
}

func TestStrEventParseKeepsTheRawLogOfASignedNotification(t *testing.T) {
	emptyKeyCache(t)
	key := newEventKey()
	content := strEventBody(t, "str-notification")
	fakeApi(t, ok(publicKeysBody(t, key)))

	event, err := Event.Parse(content, signContent(content, key), exampleUser(t))
	require.Nil(t, err.Errors)
	parsed, err := event.ParseLog()

	require.Nil(t, err.Errors)
	assert.Equal(t, strRawLog(t, "str-notification"), parsed.Log)
}

func TestStrEventParseRejectsATamperedBody(t *testing.T) {
	emptyKeyCache(t)
	key := newEventKey()
	content := strEventBody(t, signedEventName)
	signature := signContent(content, key)
	tampered := strings.Replace(content, "150000", "150001", 1)
	require.NotEqual(t, content, tampered)
	fakeApi(t, ok(publicKeysBody(t, key)))

	_, err := Event.Parse(tampered, signature, exampleUser(t))

	assert.Equal(t, []string{"invalidSignatureError"}, codesOf(err))
}

func TestStrEventParseRejectsASignatureFromAnotherKey(t *testing.T) {
	emptyKeyCache(t)
	content := strEventBody(t, signedEventName)
	fakeApi(t, ok(publicKeysBody(t, newEventKey())))

	_, err := Event.Parse(content, signContent(content, newEventKey()), exampleUser(t))

	assert.Equal(t, []string{"invalidSignatureError"}, codesOf(err))
}

func TestStrEventParseRejectsAMalformedOrMissingSignature(t *testing.T) {
	content := strEventBody(t, signedEventName)
	for name, signature := range map[string]string{"not base64": "not-base64", "missing": "", "base64 of garbage": "AAAA"} {
		t.Run(name, func(t *testing.T) {
			emptyKeyCache(t)
			fake := fakeApi(t, ok(publicKeysBody(t, newEventKey())))

			_, err := Event.Parse(content, signature, exampleUser(t))

			assert.Equal(t, []string{"invalidSignatureError"}, codesOf(err))
			assert.Empty(t, fake.requests, "a signature that does not parse is refused before any key is fetched")
		})
	}
}

func TestStrEventParseUsesTheCachedKeyWithoutFetching(t *testing.T) {
	emptyKeyCache(t)
	key := newEventKey()
	cache.Cache[publicKeyCache] = key.PublicKey()
	content := strEventBody(t, signedEventName)
	fake := fakeApi(t, status(500, "no fetch expected"))

	event, err := Event.Parse(content, signContent(content, key), exampleUser(t))

	require.Nil(t, err.Errors)
	assert.Empty(t, fake.requests)
	assert.Equal(t, signedEventName, event.Subscription)
}

func TestStrEventParseRefreshesAStaleCachedKey(t *testing.T) {
	emptyKeyCache(t)
	key := newEventKey()
	cache.Cache[publicKeyCache] = newEventKey().PublicKey()
	content := strEventBody(t, signedEventName)
	fake := fakeApi(t, ok(publicKeysBody(t, key)))

	event, err := Event.Parse(content, signContent(content, key), exampleUser(t))

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, publicKeyUrl, fake.requests[0].Url)
	assert.Equal(t, signedEventName, event.Subscription)
	refreshed, isKey := cache.Cache[publicKeyCache].(publickey.PublicKey)
	require.True(t, isKey)
	assert.Equal(t, key.PublicKey().ToPem(), refreshed.ToPem())
}
