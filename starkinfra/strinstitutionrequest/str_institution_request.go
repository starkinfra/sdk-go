package strinstitutionrequest

import (
	"encoding/json"
	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/user"
	"github.com/starkinfra/sdk-go/starkinfra/utils"
	"time"
)

//	StrInstitutionRequest struct
//
//	An STR Institution Request transfers funds from your settlement account directly to another participant's account, for an operational reason.
//	When you initialize a StrInstitutionRequest, the entity will not be automatically
//	created in the Stark Infra API. The 'Create' function sends the structs
//	to the Stark Infra API and returns the slice of created structs.
//
//	Parameters (required):
//	- Amount [int]: Amount in cents. ex: 1234 (R$ 12.34)
//	- ExternalId [string]: Unique id of your choice. A repeated ExternalId is rejected with repeatedExternalId, which makes the call idempotent. After an unknown error, repeat the same ExternalId when trying again. On repeatedExternalId after a retry, the entity already exists: do not create it again with a new ExternalId. Call Query with the externalIds filter set to the batch's ExternalIds and resend only the missing ones, with their same ExternalIds. ex: "my-institution-1"
//	- BankCode [string]: Bank code (up to 3 digits) or ISPB (8 digits) of the receiving institution. Must be registered at the BCB. It is stored as the ReceiverBankCode, in ISPB. On returned entities, BankCode is your institution's ISPB and the destination is in ReceiverBankCode: never rebuild a request from a returned entity's BankCode. ex: "341"
//	- Reason [string]: Reason for the transfer. Options: "settlementCorrection", "governmentPayment", "brokerPayment", "timeGridContingency", "rcoPayment", "serviceFee", "fraud", "receivableFactoring", "chargeback", "tirPayment", "other"
//
//	Parameters (optional):
//	- ReconciliationId [string, default nil]: Reconciliation id of your choice. Up to 25 characters. ex: "adj-0001"
//	- Description [string, default nil]: Free text describing the operation. Up to 200 characters. ex: "Settlement adjustment"
//	- Tags [slice of strings, default nil]: Slice of strings to tag the entity and filter it later. ex: []string{"settlement"}
//
//	Attributes (return-only):
//	- Id [string]: Unique id of the institution request. ex: "5436617009618944"
//	- Status [string]: Current status of the institution request. Options: "created", "processing", "pending", "canceled", "success", "failed"
//	- SenderBankCode [string]: ISPB of the sending institution. ex: "20018183"
//	- ReceiverBankCode [string]: ISPB of the receiving institution. ex: "60701190"
//	- BacenId [string]: Unique operation number (NUOp) of the STR message that carried the operation. ex: "20018183202201010000005"
//	- EndToEndId [string]: STR control number (NumCtrlSTR) that identifies the operation. ex: "STR20220101000000005"
//	- Flow [string]: Direction of the operation. Options: "in" (received), "out" (sent)
//	- Created [time.Time]: Creation datetime for the StrInstitutionRequest. ex: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC)
//	- Updated [time.Time]: Latest update datetime for the StrInstitutionRequest. ex: time.Date(2022, 1, 1, 0, 0, 2, 0, time.UTC)

type StrInstitutionRequest struct {
	Amount           int        `json:",omitempty"`
	ExternalId       string     `json:",omitempty"`
	BankCode         string     `json:",omitempty"`
	Reason           string     `json:",omitempty"`
	ReconciliationId string     `json:",omitempty"`
	Description      string     `json:",omitempty"`
	Tags             []string   `json:",omitempty"`
	Id               string     `json:",omitempty"`
	Status           string     `json:",omitempty"`
	SenderBankCode   string     `json:",omitempty"`
	ReceiverBankCode string     `json:",omitempty"`
	BacenId          string     `json:",omitempty"`
	EndToEndId       string     `json:",omitempty"`
	Flow             string     `json:",omitempty"`
	Created          *time.Time `json:",omitempty"`
	Updated          *time.Time `json:",omitempty"`
}

var resource = map[string]string{"name": "StrInstitutionRequest"}

func Create(requests []StrInstitutionRequest, user user.User) ([]StrInstitutionRequest, Error.StarkErrors) {
	//	Create StrInstitutionRequests
	//
	//	Send a slice of StrInstitutionRequest structs for creation at the Stark Infra API. The structs are sent as they are:
	//	the SDK does not validate or convert them. The Core only changes the body on the wire: keys become lowerCamel,
	//	nil values are dropped, and the text in field values, in nested objects and in objects inside lists (not plain
	//	strings inside lists) that is in RFC 3339 format is rewritten: midnight becomes the date alone, any other time
	//	becomes the local clock followed by a literal "+00:00", with no conversion to UTC. Keys of nested maps become
	//	lowerCamel too. With omitempty, a field with the zero value (0 or "") is not sent.
	//
	//	Errors: only a 400 whose body is the API's {"errors": [...]} list carries its codes in err.Errors (ex:
	//	"repeatedExternalId"), and that is a refusal. Every other failure leaves the outcome unknown, because the institution requests
	//	may have been created: "inputError" and "unknownError" for a 400 whose body is not that list (neither is a
	//	refusal), "internalServerError" (500) and "unknownError" (401, 403, 404, 429, 502, 503, any other status, a
	//	network failure, the 15 s timeout, and a response that cannot be decoded). After an unknown error, repeat the
	//	call with the same ExternalIds. repeatedExternalId on a retry means the entity already exists: never create it
	//	again with another ExternalId. Query with the externalIds filter set to the batch's ExternalIds and resend only
	//	the missing ones, with their same ExternalIds.
	//
	//	Parameters (required):
	//	- requests [slice of StrInstitutionRequest structs]: Slice of StrInstitutionRequest structs to be created in the API
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- slice of StrInstitutionRequest structs with updated attributes
	create, err := utils.Multi(resource, requests, nil, user)
	if err.Errors != nil {
		return nil, err
	}
	var created []StrInstitutionRequest
	unmarshalError := json.Unmarshal(create, &created)
	if unmarshalError != nil {
		return nil, Error.UnknownError(unmarshalError.Error())
	}
	if created == nil {
		return nil, Error.UnknownError("response without the requests envelope")
	}
	return created, Error.StarkErrors{}
}

func Get(id string, user user.User) (StrInstitutionRequest, Error.StarkErrors) {
	//	Retrieve a specific StrInstitutionRequest
	//
	//	Receive a single StrInstitutionRequest struct previously created in the Stark Infra API by its id
	//
	//	Parameters (required):
	//	- id [string]: Struct unique id. ex: "5436617009618944"
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- strInstitutionRequest struct with updated attributes
	get, err := utils.Get(resource, id, nil, user)
	if err.Errors != nil {
		return StrInstitutionRequest{}, err
	}
	var strInstitutionRequest *StrInstitutionRequest
	unmarshalError := json.Unmarshal(get, &strInstitutionRequest)
	if unmarshalError != nil {
		return StrInstitutionRequest{}, Error.UnknownError(unmarshalError.Error())
	}
	if strInstitutionRequest == nil {
		return StrInstitutionRequest{}, Error.UnknownError("response without the request envelope")
	}
	return *strInstitutionRequest, Error.StarkErrors{}
}

func Query(params map[string]interface{}, user user.User) (chan StrInstitutionRequest, chan Error.StarkErrors) {
	//	Retrieve StrInstitutionRequests
	//
	//	Receive a channel of StrInstitutionRequest structs previously created in the Stark Infra API
	//
	//	Parameters (optional):
	//	- params [map[string]interface{}, default nil]: map of parameters for the query. The Core only encodes string, []string, int, bool and map values: any other type (int64, []interface{}, time.Time) is sent empty.
	//		- limit [int, default nil]: Maximum number of structs to be retrieved. Unlimited if nil. ex: 35
	//		- after [string, default nil]: Date filter for structs created only after specified date. ex: "2022-01-01"
	//		- before [string, default nil]: Date filter for structs created only before specified date. ex: "2022-01-02"
	//		- status [slice of strings, default nil]: Filter for status of retrieved structs. Options: []string{"created", "processing", "pending", "canceled", "success", "failed"}
	//		- ids [slice of strings, default nil]: Slice of ids to filter retrieved structs. Max = 100. ex: []string{"5436617009618944", "5718398139318272"}
	//		- endToEndIds [slice of strings, default nil]: STR control numbers to filter retrieved structs. Max = 100. ex: []string{"STR20220101000000001"}
	//		- externalIds [slice of strings, default nil]: Slice of external ids to filter retrieved structs. Max = 100. ex: []string{"my-institution-1"}
	//		- tags [slice of strings, default nil]: Tags to filter retrieved structs. ex: []string{"settlement"}
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- channel of StrInstitutionRequest structs with updated attributes
	requests := make(chan StrInstitutionRequest)
	requestsError := make(chan Error.StarkErrors)
	query, errorChannel := utils.Query(resource, params, user)
	go func() {
		for content := range query {
			var strInstitutionRequest StrInstitutionRequest
			contentByte, _ := json.Marshal(content)
			err := json.Unmarshal(contentByte, &strInstitutionRequest)
			if err != nil {
				requestsError <- Error.UnknownError(err.Error())
				continue
			}
			requests <- strInstitutionRequest
		}
		for err := range errorChannel {
			requestsError <- err
		}
		close(requests)
		close(requestsError)
	}()
	return requests, requestsError
}

func Page(params map[string]interface{}, user user.User) ([]StrInstitutionRequest, string, Error.StarkErrors) {
	//	Retrieve paged StrInstitutionRequests
	//
	//	Receive a slice of up to 100 StrInstitutionRequest structs previously created in the Stark Infra API and the cursor to the next page.
	//	Use this function instead of Query if you want to manually page your requests.
	//
	//	Parameters (optional):
	//	- params [map[string]interface{}, default nil]: map of parameters for the query. The Core only encodes string, []string, int, bool and map values: any other type (int64, []interface{}, time.Time) is sent empty.
	//		- cursor [string, default nil]: Cursor returned on the previous page function call
	//		- limit [int, default 100]: Maximum number of structs to be retrieved. Max = 100. ex: 35
	//		- after [string, default nil]: Date filter for structs created only after specified date. ex: "2022-01-01"
	//		- before [string, default nil]: Date filter for structs created only before specified date. ex: "2022-01-02"
	//		- status [slice of strings, default nil]: Filter for status of retrieved structs. Options: []string{"created", "processing", "pending", "canceled", "success", "failed"}
	//		- ids [slice of strings, default nil]: Slice of ids to filter retrieved structs. Max = 100. ex: []string{"5436617009618944", "5718398139318272"}
	//		- endToEndIds [slice of strings, default nil]: STR control numbers to filter retrieved structs. Max = 100. ex: []string{"STR20220101000000001"}
	//		- externalIds [slice of strings, default nil]: Slice of external ids to filter retrieved structs. Max = 100. ex: []string{"my-institution-1"}
	//		- tags [slice of strings, default nil]: Tags to filter retrieved structs. ex: []string{"settlement"}
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- slice of StrInstitutionRequest structs with updated attributes
	//	- cursor to retrieve the next page of StrInstitutionRequest structs
	page, cursor, err := utils.Page(resource, params, user)
	if err.Errors != nil {
		return nil, "", err
	}
	var strInstitutionRequests []StrInstitutionRequest
	unmarshalError := json.Unmarshal(page, &strInstitutionRequests)
	if unmarshalError != nil {
		return nil, "", Error.UnknownError(unmarshalError.Error())
	}
	if strInstitutionRequests == nil {
		return nil, "", Error.UnknownError("response without the requests envelope")
	}
	return strInstitutionRequests, cursor, Error.StarkErrors{}
}
