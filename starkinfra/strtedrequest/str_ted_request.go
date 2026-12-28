package strtedrequest

import (
	"encoding/json"
	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/user"
	"github.com/starkinfra/sdk-go/starkinfra/utils"
	"time"
)

//	StrTedRequest struct
//
//	An STR TED Request is a TED sent to or received from another STR participant.
//	Outbound requests are created with status "created" and queued for delivery to STR. Follow their progress through the logs.
//	When you initialize a StrTedRequest, the entity will not be automatically
//	created in the Stark Infra API. The 'Create' function sends the structs
//	to the Stark Infra API and returns the slice of created structs.
//
//	Parameters (required):
//	- Amount [int]: Amount in cents. ex: 1234 (= R$ 12.34)
//	- ExternalId [string]: Unique id of your choice. A repeated ExternalId is rejected with repeatedExternalId, which makes the call idempotent. After an unknown error, repeat the same ExternalId when trying again. On repeatedExternalId after a retry, the entity already exists: do not create it again with a new ExternalId. Call Query with the externalIds filter set to the batch's ExternalIds and resend only the missing ones, with their same ExternalIds. ex: "my-ted-1"
//	- SenderAccountNumber [string]: Account number of the sender. The check digit is accepted after a hyphen and returned concatenated: "76543-8" becomes "765438". ex: "76543-8"
//	- SenderBranchCode [string]: Branch code of the sender. A check digit sent after a hyphen is dropped: "1234-5" becomes "1234". ex: "1234"
//	- SenderAccountType [string]: Account type of the sender. Options: "checking", "savings", "payment", "salary", "escrow"
//	- SenderName [string]: Full name of the sender. Longer names are truncated to 80 characters, with no error. Accents and characters outside the SPB set are removed. ex: "Jamie Lannister"
//	- SenderTaxId [string]: CPF or CNPJ of the sender. ex: "012.345.678-90"
//	- ReceiverBankCode [string]: Bank code (up to 3 digits) or ISPB (8 digits) of the receiving institution. Must be registered at the BCB. It is stored and returned as the ISPB. ex: "341"
//	- ReceiverAccountNumber [string]: Account number of the receiver. The check digit is accepted after a hyphen and returned concatenated: "12345-6" becomes "123456". ex: "12345-6"
//	- ReceiverBranchCode [string]: Branch code of the receiver. A check digit sent after a hyphen is dropped: "0001-5" becomes "0001". ex: "0001"
//	- ReceiverAccountType [string]: Account type of the receiver. Options: "checking", "savings", "payment", "salary", "escrow"
//	- ReceiverName [string]: Full name of the receiver. Longer names are truncated to 80 characters, with no error. Accents and characters outside the SPB set are removed. ex: "Arya Stark"
//	- ReceiverTaxId [string]: CPF or CNPJ of the receiver. ex: "123.456.789-09"
//
//	Parameters (optional):
//	- Description [string, default nil]: Free text describing the operation. Up to 200 characters. ex: "Invoice 1234"
//	- Tags [slice of strings, default nil]: Slice of strings to tag the entity and filter it later. ex: []string{"invoice-1234"}
//
//	Attributes (return-only):
//	- Id [string]: Unique id of the TED request. ex: "5155165527080960"
//	- Status [string]: Current status of the TED request. Options: "created", "processing", "pending", "canceled", "success", "failed"
//	- SenderBankCode [string]: ISPB of the sending institution. ex: "20018183"
//	- BacenId [string]: Unique operation number (NUOp) of the STR message that carried the operation. ex: "20018183202201010000001"
//	- EndToEndId [string]: STR control number (NumCtrlSTR) that identifies the operation. ex: "STR20220101000000001"
//	- Flow [string]: Direction of the operation. Options: "in" (received), "out" (sent)
//	- BankCode [string]: ISPB of your institution. ex: "20018183"
//	- Metadata [map[string]interface{}]: Additional data informed by STR. On judicial TEDs received, it holds courtName, courtCode, courtCaseNumber, authorName and defendantName. Empty otherwise.
//	- Created [time.Time]: Creation datetime for the StrTedRequest. ex: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC)
//	- Updated [time.Time]: Latest update datetime for the StrTedRequest. ex: time.Date(2022, 1, 1, 0, 0, 2, 0, time.UTC)

type StrTedRequest struct {
	Amount                int                    `json:",omitempty"`
	ExternalId            string                 `json:",omitempty"`
	SenderAccountNumber   string                 `json:",omitempty"`
	SenderBranchCode      string                 `json:",omitempty"`
	SenderAccountType     string                 `json:",omitempty"`
	SenderName            string                 `json:",omitempty"`
	SenderTaxId           string                 `json:",omitempty"`
	ReceiverBankCode      string                 `json:",omitempty"`
	ReceiverAccountNumber string                 `json:",omitempty"`
	ReceiverBranchCode    string                 `json:",omitempty"`
	ReceiverAccountType   string                 `json:",omitempty"`
	ReceiverName          string                 `json:",omitempty"`
	ReceiverTaxId         string                 `json:",omitempty"`
	Description           string                 `json:",omitempty"`
	Tags                  []string               `json:",omitempty"`
	Id                    string                 `json:",omitempty"`
	Status                string                 `json:",omitempty"`
	SenderBankCode        string                 `json:",omitempty"`
	BacenId               string                 `json:",omitempty"`
	EndToEndId            string                 `json:",omitempty"`
	Flow                  string                 `json:",omitempty"`
	BankCode              string                 `json:",omitempty"`
	Metadata              map[string]interface{} `json:",omitempty"`
	Created               *time.Time             `json:",omitempty"`
	Updated               *time.Time             `json:",omitempty"`
}

var resource = map[string]string{"name": "StrTedRequest"}

func Create(requests []StrTedRequest, user user.User) ([]StrTedRequest, Error.StarkErrors) {
	//	Create StrTedRequests
	//
	//	Send a slice of StrTedRequest structs for creation at the Stark Infra API. The structs are sent as they are:
	//	the SDK does not validate or convert them. The Core only changes the body on the wire: keys become lowerCamel,
	//	nil values are dropped, and the text in field values, in nested objects and in objects inside lists (not plain
	//	strings inside lists) that is in RFC 3339 format is rewritten: midnight becomes the date alone, any other time
	//	becomes the local clock followed by a literal "+00:00", with no conversion to UTC. Keys of nested maps become
	//	lowerCamel too. With omitempty, a field with the zero value (0 or "") is not sent.
	//
	//	Errors: only a 400 whose body is the API's {"errors": [...]} list carries its codes in err.Errors (ex:
	//	"repeatedExternalId"), and that is a refusal. Every other failure leaves the outcome unknown, because the TEDs
	//	may have been created: "inputError" and "unknownError" for a 400 whose body is not that list (neither is a
	//	refusal), "internalServerError" (500) and "unknownError" (401, 403, 404, 429, 502, 503, any other status, a
	//	network failure, the 15 s timeout, and a response that cannot be decoded). After an unknown error, repeat the
	//	call with the same ExternalIds. repeatedExternalId on a retry means the entity already exists: never create it
	//	again with another ExternalId. Query with the externalIds filter set to the batch's ExternalIds and resend only
	//	the missing ones, with their same ExternalIds.
	//
	//	Parameters (required):
	//	- requests [slice of StrTedRequest structs]: Slice of StrTedRequest structs to be created in the API
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- slice of StrTedRequest structs with updated attributes
	create, err := utils.Multi(resource, requests, nil, user)
	if err.Errors != nil {
		return nil, err
	}
	var created []StrTedRequest
	unmarshalError := json.Unmarshal(create, &created)
	if unmarshalError != nil {
		return nil, Error.UnknownError(unmarshalError.Error())
	}
	if created == nil {
		return nil, Error.UnknownError("response without the requests envelope")
	}
	return created, Error.StarkErrors{}
}

func Get(id string, user user.User) (StrTedRequest, Error.StarkErrors) {
	//	Retrieve a specific StrTedRequest
	//
	//	Receive a single StrTedRequest struct previously created in the Stark Infra API by its id
	//
	//	Parameters (required):
	//	- id [string]: Struct unique id. ex: "5155165527080960"
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- strTedRequest struct with updated attributes
	get, err := utils.Get(resource, id, nil, user)
	if err.Errors != nil {
		return StrTedRequest{}, err
	}
	var strTedRequest *StrTedRequest
	unmarshalError := json.Unmarshal(get, &strTedRequest)
	if unmarshalError != nil {
		return StrTedRequest{}, Error.UnknownError(unmarshalError.Error())
	}
	if strTedRequest == nil {
		return StrTedRequest{}, Error.UnknownError("response without the request envelope")
	}
	return *strTedRequest, Error.StarkErrors{}
}

func Query(params map[string]interface{}, user user.User) (chan StrTedRequest, chan Error.StarkErrors) {
	//	Retrieve StrTedRequests
	//
	//	Receive a channel of StrTedRequest structs previously created in the Stark Infra API
	//
	//	Parameters (optional):
	//	- params [map[string]interface{}, default nil]: map of parameters for the query. The Core only encodes string, []string, int, bool and map values: any other type (int64, []interface{}, time.Time) is sent empty.
	//		- limit [int, default nil]: Maximum number of structs to be retrieved. Unlimited if nil. ex: 35
	//		- after [string, default nil]: Date filter for structs created only after specified date. ex: "2022-01-01"
	//		- before [string, default nil]: Date filter for structs created only before specified date. ex: "2022-01-02"
	//		- status [slice of strings, default nil]: Filter for status of retrieved structs. Options: []string{"created", "processing", "pending", "canceled", "success", "failed"}
	//		- ids [slice of strings, default nil]: Slice of ids to filter retrieved structs. Max = 100. ex: []string{"5155165527080960", "5718398139318272"}
	//		- endToEndIds [slice of strings, default nil]: STR control numbers to filter retrieved structs. Max = 100. ex: []string{"STR20220101000000001"}
	//		- externalIds [slice of strings, default nil]: Slice of external ids to filter retrieved structs. Max = 100. ex: []string{"my-ted-1"}
	//		- tags [slice of strings, default nil]: Tags to filter retrieved structs. ex: []string{"invoice-1234"}
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- channel of StrTedRequest structs with updated attributes
	requests := make(chan StrTedRequest)
	requestsError := make(chan Error.StarkErrors)
	query, errorChannel := utils.Query(resource, params, user)
	go func() {
		for content := range query {
			var strTedRequest StrTedRequest
			contentByte, _ := json.Marshal(content)
			err := json.Unmarshal(contentByte, &strTedRequest)
			if err != nil {
				requestsError <- Error.UnknownError(err.Error())
				continue
			}
			requests <- strTedRequest
		}
		for err := range errorChannel {
			requestsError <- err
		}
		close(requests)
		close(requestsError)
	}()
	return requests, requestsError
}

func Page(params map[string]interface{}, user user.User) ([]StrTedRequest, string, Error.StarkErrors) {
	//	Retrieve paged StrTedRequests
	//
	//	Receive a slice of up to 100 StrTedRequest structs previously created in the Stark Infra API and the cursor to the next page.
	//	Use this function instead of Query if you want to manually page your requests.
	//
	//	Parameters (optional):
	//	- params [map[string]interface{}, default nil]: map of parameters for the query. The Core only encodes string, []string, int, bool and map values: any other type (int64, []interface{}, time.Time) is sent empty.
	//		- cursor [string, default nil]: Cursor returned on the previous page function call
	//		- limit [int, default 100]: Maximum number of structs to be retrieved. Max = 100. ex: 35
	//		- after [string, default nil]: Date filter for structs created only after specified date. ex: "2022-01-01"
	//		- before [string, default nil]: Date filter for structs created only before specified date. ex: "2022-01-02"
	//		- status [slice of strings, default nil]: Filter for status of retrieved structs. Options: []string{"created", "processing", "pending", "canceled", "success", "failed"}
	//		- ids [slice of strings, default nil]: Slice of ids to filter retrieved structs. Max = 100. ex: []string{"5155165527080960", "5718398139318272"}
	//		- endToEndIds [slice of strings, default nil]: STR control numbers to filter retrieved structs. Max = 100. ex: []string{"STR20220101000000001"}
	//		- externalIds [slice of strings, default nil]: Slice of external ids to filter retrieved structs. Max = 100. ex: []string{"my-ted-1"}
	//		- tags [slice of strings, default nil]: Tags to filter retrieved structs. ex: []string{"invoice-1234"}
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- slice of StrTedRequest structs with updated attributes
	//	- cursor to retrieve the next page of StrTedRequest structs
	page, cursor, err := utils.Page(resource, params, user)
	if err.Errors != nil {
		return nil, "", err
	}
	var strTedRequests []StrTedRequest
	unmarshalError := json.Unmarshal(page, &strTedRequests)
	if unmarshalError != nil {
		return nil, "", Error.UnknownError(unmarshalError.Error())
	}
	if strTedRequests == nil {
		return nil, "", Error.UnknownError("response without the requests envelope")
	}
	return strTedRequests, cursor, Error.StarkErrors{}
}
