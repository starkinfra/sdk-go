package event

import (
	"encoding/json"
	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/user"
	BacenUserPermissionHolmesLog "github.com/starkinfra/sdk-go/starkinfra/bacenuserpermissionholmes/log"
	BusinessIdentityLog "github.com/starkinfra/sdk-go/starkinfra/businessidentity/log"
	CreditHolmesLog "github.com/starkinfra/sdk-go/starkinfra/creditholmes/log"
	CreditNoteLog "github.com/starkinfra/sdk-go/starkinfra/creditnote/log"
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
	PixRequestLog "github.com/starkinfra/sdk-go/starkinfra/pixrequest/log"
	PixReversalLog "github.com/starkinfra/sdk-go/starkinfra/pixreversal/log"
	PixPullSubscriptionLog "github.com/starkinfra/sdk-go/starkinfra/pixpullsubscription/log"
	PixPullRequestLog "github.com/starkinfra/sdk-go/starkinfra/pixpullrequest/log"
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
	"github.com/starkinfra/sdk-go/starkinfra/utils"
	"time"
)

//	Webhook Event struct
//
//	An Event is the notification received from the subscription to the Webhook.
//	Events cannot be created, but may be retrieved from the Stark Infra API to
//	list all generated updates on entities.
//
//	Attributes:
//	- Id [string]: Unique id returned when the Event is created. ex: "5656565656565656"
//	- Log [Log]: A Log struct from one of the subscribed services (PixRequestLog, PixReversalLog, StrTedRequestLog)
//	- Created [time.Time]: Creation datetime for the notification Event. ex: time.Date(2020, 3, 10, 10, 30, 10, 0, time.UTC),
//	- IsDelivered [bool]: True if the Event has been successfully delivered to the user url. ex: False
//	- Subscription [string]: Service that triggered this Event. ex: "pix-request.in", "pix-request.out"
//	  STR subscriptions typed by ParseLog: "str-ted-request.in", "str-ted-request.out", "str-ted-reversal.in", "str-ted-reversal.out",
//	  "str-external-request.in", "str-external-request.out", "str-institution-request.in", "str-institution-request.out",
//	  "str-institution-reversal.in", "str-institution-reversal.out", "str-internal-request.in", "str-internal-request.out",
//	  "str-judicial-request.out", "str-bacen-payment", "str-bacen-payment-request", "str-internal-request-scheduler",
//	  "bacen-user-permission-holmes". Any other STR subscription (str-notification,
//	  str-external-reversal.in/.out, str-statement) keeps Log as the raw map.
//	- WorkspaceId [string]: ID of the Workspace that generated this Event. Mostly used when multiple Workspaces have Webhooks registered to the same endpoint. ex: "4545454545454545"

type Event struct {
	Id           string      `json:",omitempty"`
	Log          interface{} `json:",omitempty"`
	Created      *time.Time  `json:",omitempty"`
	IsDelivered  bool        `json:",omitempty"`
	Subscription string      `json:",omitempty"`
	WorkspaceId  string      `json:",omitempty"`
}

var resource = map[string]string{"name": "Event"}

func Get(id string, user user.User) (Event, Error.StarkErrors) {
	//	Retrieve a specific notification Event
	//
	//	Receive a single notification Event struct previously created in the Stark Infra API by its id
	//
	//	Parameters (required):
	//	- id [string]: Struct unique id. ex: "5656565656565656"
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- event struct that corresponds to the given id.
	var event Event
	get, err := utils.Get(resource, id, nil, user)
	unmarshalError := json.Unmarshal(get, &event)
	if unmarshalError != nil {
		return event, err
	}
	return event, err
}

func Query(params map[string]interface{}, user user.User) (chan Event, chan Error.StarkErrors) {
	//	Retrieve notification Events
	//
	//	Receive a channel of notification Event structs previously created in the Stark Infra API
	//
	//	Parameters (optional):
	//  - params [map[string]interface{}, default nil]: map of parameters for the query
	//		- limit [int, default nil]: Maximum number of structs to be retrieved. Unlimited if nil. ex: 35
	//		- after [string, default nil]: Date filter for structs created only after specified date.  ex: "2022-11-10"
	//		- before [string, default nil]: Date filter for structs created only before specified date.  ex: "2022-11-10"
	//		- isDelivered [bool, default nil]: Bool to filter successfully delivered events. ex: True or False
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- channel of Event structs with updated attributes
	events := make(chan Event)
	eventsError := make(chan Error.StarkErrors)
	query, errorChannel := utils.Query(resource, params, user)
	go func() {
		for content := range query {
			var event Event
			contentByte, _ := json.Marshal(content)
			err := json.Unmarshal(contentByte, &event)
			if err != nil {
				eventsError <- Error.UnknownError(err.Error())
				continue
			}
			events <- event
		}
		for err := range errorChannel {
			eventsError <- err
		}
		close(events)
		close(eventsError)
	}()
	return events, eventsError
}

func Page(params map[string]interface{}, user user.User) ([]Event, string, Error.StarkErrors) {
	//	Retrieve paged Events
	//
	//	Receive a slice of up to 100 Event structs previously created in the Stark Infra API and the cursor to the next page.
	//	Use this function instead of query if you want to manually page your requests.
	//
	//	Parameters (optional):
	//  - params [map[string]interface{}, default nil]: map of parameters for the query
	//		- cursor [string, default nil]: Cursor returned on the previous page function call
	//		- limit [int, default 100]: Maximum number of structs to be retrieved. Max = 100. ex: 35
	//		- after [string, default nil]: Date filter for structs created only after specified date.  ex: "2022-11-10"
	//		- before [string, default nil]: Date filter for structs created only before specified date.  ex: "2022-11-10"
	//		- isDelivered [bool, default nil]: Bool to filter successfully delivered events. ex: True or False
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- slice of Event structs with updated attributes
	//	- cursor to retrieve the next page of Event structs
	var events []Event
	page, cursor, err := utils.Page(resource, params, user)
	if err.Errors != nil {
		return nil, "", err
	}

	unmarshalError := json.Unmarshal(page, &events)
	if unmarshalError != nil {
		return nil, "", Error.UnknownError(unmarshalError.Error())
	}
	parsedEvents, err := ParseEvents(events)
	if err.Errors != nil {
		return nil, "", err
	}
	return parsedEvents, cursor, err
}

func Delete(id string, user user.User) (Event, Error.StarkErrors) {
	//	Delete a Webhook Event entity
	//
	//	Delete a notification Event entity previously created in the Stark Infra API by its id. This action
	//	cannot be undone.
	//
	//	Parameters (required):
	//	- id [string]: Event unique id. ex: "5656565656565656"
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- deleted Event struct
	var event Event
	deleted, err := utils.Delete(resource, id, user)
	unmarshalError := json.Unmarshal(deleted, &event)
	if unmarshalError != nil {
		return event, err
	}
	return event, err
}

func Update(id string, isDelivered bool, user user.User) (Event, Error.StarkErrors) {
	//	Update notification Event entity
	//
	//	Update notification Event by passing id.
	//	If isDelivered is True, the event will no longer be returned on queries with isDelivered: False.
	//
	//	Parameters (required):
	//	- id [slice of strings]: Event unique ids. ex: "5656565656565656"
	//	- isDelivered [bool]: If True and event hasn't been delivered already, event will be set as delivered. ex: True
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- target Event with updated attributes
	var event Event
	patchData := make(map[string]interface{})
	patchData["isDelivered"] = isDelivered
	update, err := utils.Patch(resource, id, patchData, user)
	unmarshalError := json.Unmarshal(update, &event)
	if unmarshalError != nil {
		return event, err
	}
	return event, err
}

func Parse(content string, signature string, user user.User) (Event, Error.StarkErrors) {
	//	Create single notification Event from a content string
	//
	//	Create a single Event struct received from Event listening at subscribed user endpoint.
	//	If the provided digital signature does not check out with the StarkInfra public key, an
	//	error.InvalidSignatureError will be raised.
	//
	//	Parameters (required):
	//	- content [string]: Response content from request received at user endpoint (not parsed)
	//	- signature [string]: Base-64 digital signature received at response header "digital-signature"
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- parsed Event struct
	var event Event
	parsed, err := utils.ParseAndVerify(content, signature, "event", user)
	if err.Errors != nil {
		return event, err
	}

	var raw map[string]interface{}
	unmarshalError := json.Unmarshal([]byte(parsed), &raw)
	if unmarshalError != nil {
		return event, Error.UnknownError(unmarshalError.Error())
	}
	
	eventData := raw["event"]
	eventBytes, _ := json.Marshal(eventData)
	unmarshalError = json.Unmarshal(eventBytes, &event)
	if unmarshalError != nil {
		return event, Error.UnknownError(unmarshalError.Error())
	}
	return event, Error.StarkErrors{}
}

func (e Event) ParseLog() (Event, Error.StarkErrors) {
	if e.Subscription == "pix-key" {
		var log PixKeyLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "pix-claim" {
		var log PixClaimLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "pix-chargeback" {
		var log PixChargebackLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "pix-infraction" {
		var log PixInfractionLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "pix-dispute" {
		var log PixDisputeLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "pix-request.in" {
		var log PixRequestLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "pix-request.out" {
		var log PixRequestLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "pix-reversal.in" {
		var log PixReversalLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "pix-reversal.out" {
		var log PixReversalLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "issuing-card" {
		var log IssuingCardLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "issuing-invoice" {
		var log IssuingInvoiceLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "issuing-purchase" {
		var log IssuingPurchaseLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "issuing-token" {
		var log IssuingTokenLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "credit-note" {
		var log CreditNoteLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "business-identity" {
		var log BusinessIdentityLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "pix-pull-subscription" {
		var log PixPullSubscriptionLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "pix-pull-request" {
		var log PixPullRequestLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "credit-holmes" {
		var log CreditHolmesLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "issuing-holder" {
		var log IssuingHolderLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "pix-internal-transaction-report" {
		var log PixInternalTransactionReportLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "str-ted-request.in" {
		var log StrTedRequestLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "str-ted-request.out" {
		var log StrTedRequestLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "str-ted-reversal.in" {
		var log StrTedReversalLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "str-ted-reversal.out" {
		var log StrTedReversalLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "str-external-request.in" {
		var log StrExternalRequestLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "str-external-request.out" {
		var log StrExternalRequestLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "str-institution-request.in" {
		var log StrInstitutionRequestLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "str-institution-request.out" {
		var log StrInstitutionRequestLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "str-institution-reversal.in" {
		var log StrInstitutionReversalLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "str-institution-reversal.out" {
		var log StrInstitutionReversalLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "str-internal-request.in" {
		var log StrInternalRequestLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "str-internal-request.out" {
		var log StrInternalRequestLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "str-judicial-request.out" {
		var log StrJudicialRequestLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "str-bacen-payment" {
		var log StrBacenPaymentLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "str-bacen-payment-request" {
		var log StrBacenPaymentRequestLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "str-internal-request-scheduler" {
		var log StrInternalRequestSchedulerLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	if e.Subscription == "bacen-user-permission-holmes" {
		var log BacenUserPermissionHolmesLog.Log
		marshal, _ := json.Marshal(e.Log)
		err := json.Unmarshal(marshal, &log)
		if err != nil {
			return e, Error.UnknownError(err.Error())
		}
		e.Log = log
		return e, Error.StarkErrors{}
	}
	return e, Error.StarkErrors{}
}

func ParseEvents(events []Event) ([]Event, Error.StarkErrors) {
	//	Parse a slice of Events' logs
	//
	//	For each Event in the slice, resolve its generic Log field into the concrete Log struct that matches
	//	the Event's Subscription (e.g. PixRequestLog for "pix-request.in"/"pix-request.out", CreditNoteLog for
	//	"credit-note"). Subscriptions with no matching case are returned with Log left as the raw decoded map.
	//	Called automatically by Page; use directly only when you fetched Events some other way.
	//
	//	Parameters (required):
	//	- events [slice of Event structs]: Events whose Log field should be resolved into its concrete type.
	//
	//	Return:
	//	- slice of Event structs with Log populated as the concrete per-subscription type
	var err Error.StarkErrors
	for i := 0; i < len(events); i++ {
		events[i], err = events[i].ParseLog()
		if err.Errors != nil {
			return nil, err
		}
	}
	return events, Error.StarkErrors{}
}
