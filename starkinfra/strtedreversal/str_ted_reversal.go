package strtedreversal

import (
	"encoding/json"
	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/user"
	"github.com/starkinfra/sdk-go/starkinfra/utils"
	"time"
)

//	StrTedReversal struct
//
//	An STR TED Reversal returns, fully or partially, a TED your institution received. It is also created when another participant reverses a TED you sent.
//	When you initialize a StrTedReversal, the entity will not be automatically
//	created in the Stark Infra API. The 'Create' function sends the structs
//	to the Stark Infra API and returns the slice of created structs.
//
//	Parameters (required):
//	- Amount [int]: Amount in cents. ex: 1234 (= R$ 12.34)
//	- ExternalId [string]: Unique id of your choice. A repeated ExternalId is rejected with repeatedExternalId, which makes the call idempotent. After an unknown error, repeat the same ExternalId when trying again. On repeatedExternalId after a retry, the entity already exists: do not create it again with a new ExternalId. Call Query with the externalIds filter set to the batch's ExternalIds and resend only the missing ones, with their same ExternalIds. ex: "my-reversal-1"
//	- EndToEndId [string]: End-to-end id of the received operation being reversed. ex: "STR20220101000000001"
//	- Reason [string]: Reason for the reversal. Options: "accountClosed", "invalidAccount", "invalidTaxId", "invalidOperation", "invalidOwnership", "invalidAmount", "difference", "fraud", "invalidJudicialDeposit", "outOfTime", "invalidContractId", "duplicatedAmount", "terrorism", "invalidDocument", "nationalTreasure", "bankOrder", "invalidReversal", "invalidCollectionDocument", "invalidDirectDeposit", "taxPaymentReversal", "collectionDifference", "notWithdrawn", "blockedTaxId", "invalidCurrency", "invalidBoletoAmount", "expiredBoleto", "invalidBarcodeDocument", "creditedAccountLimited", "invalidBarcode", "boletoAlreadyPaid", "boletoAlreadyPaidToday", "userRequested", "invalidBoletoDiscount", "invalidPayment", "invalidReceiver", "invalidReceiverTaxId", "invalidSenderTaxId", "boletoNotSent", "protestedBoleto", "invalidBoleto", "boletoDoesNotExist", "invalidAccountForOperation"
//
//	Parameters (optional):
//	- Description [string, default nil]: Free text describing the operation. Up to 200 characters. ex: "Wrong account"
//	- Tags [slice of strings, default nil]: Slice of strings to tag the entity and filter it later. ex: []string{"reversals"}
//
//	Attributes (return-only):
//	- Id [string]: Unique id of the TED reversal. ex: "6280549418565632"
//	- Status [string]: Current status of the TED reversal. Options: "created", "processing", "pending", "canceled", "success", "failed"
//	- SenderBankCode [string]: ISPB of the sending institution. ex: "20018183"
//	- ReceiverBankCode [string]: ISPB of the receiving institution. ex: "60701190"
//	- BacenId [string]: Unique operation number (NUOp) of the STR message that carried the operation. ex: "20018183202201010000002"
//	- ReturnId [string]: STR control number (NumCtrlSTR) assigned to the reversal itself. ex: "STR20220101000000002"
//	- Flow [string]: Direction of the operation. Options: "in" (received), "out" (sent)
//	- BankCode [string]: ISPB of your institution. ex: "20018183"
//	- Created [time.Time]: Creation datetime for the StrTedReversal. ex: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC)
//	- Updated [time.Time]: Latest update datetime for the StrTedReversal. ex: time.Date(2022, 1, 1, 0, 0, 2, 0, time.UTC)

type StrTedReversal struct {
	Amount           int        `json:",omitempty"`
	ExternalId       string     `json:",omitempty"`
	EndToEndId       string     `json:",omitempty"`
	Reason           string     `json:",omitempty"`
	Description      string     `json:",omitempty"`
	Tags             []string   `json:",omitempty"`
	Id               string     `json:",omitempty"`
	Status           string     `json:",omitempty"`
	SenderBankCode   string     `json:",omitempty"`
	ReceiverBankCode string     `json:",omitempty"`
	BacenId          string     `json:",omitempty"`
	ReturnId         string     `json:",omitempty"`
	Flow             string     `json:",omitempty"`
	BankCode         string     `json:",omitempty"`
	Created          *time.Time `json:",omitempty"`
	Updated          *time.Time `json:",omitempty"`
}

var resource = map[string]string{"name": "StrTedReversal"}

func Create(reversals []StrTedReversal, user user.User) ([]StrTedReversal, Error.StarkErrors) {
	//	Create StrTedReversals
	//
	//	Send a slice of StrTedReversal structs for creation at the Stark Infra API. The structs are sent as they are:
	//	the SDK does not validate or convert them. The Core only changes the body on the wire: keys become lowerCamel,
	//	nil values are dropped, and the text in field values, in nested objects and in objects inside lists (not plain
	//	strings inside lists) that is in RFC 3339 format is rewritten: midnight becomes the date alone, any other time
	//	becomes the local clock followed by a literal "+00:00", with no conversion to UTC. Keys of nested maps become
	//	lowerCamel too. With omitempty, a field with the zero value (0 or "") is not sent.
	//
	//	Errors: only a 400 whose body is the API's {"errors": [...]} list carries its codes in err.Errors (ex:
	//	"repeatedExternalId"), and that is a refusal. Every other failure leaves the outcome unknown, because the reversals
	//	may have been created: "inputError" and "unknownError" for a 400 whose body is not that list (neither is a
	//	refusal), "internalServerError" (500) and "unknownError" (401, 403, 404, 429, 502, 503, any other status, a
	//	network failure, the 15 s timeout, and a response that cannot be decoded). After an unknown error, repeat the
	//	call with the same ExternalIds. repeatedExternalId on a retry means the entity already exists: never create it
	//	again with another ExternalId. Query with the externalIds filter set to the batch's ExternalIds and resend only
	//	the missing ones, with their same ExternalIds.
	//
	//	Parameters (required):
	//	- reversals [slice of StrTedReversal structs]: Slice of StrTedReversal structs to be created in the API
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- slice of StrTedReversal structs with updated attributes
	create, err := utils.Multi(resource, reversals, nil, user)
	if err.Errors != nil {
		return nil, err
	}
	var created []StrTedReversal
	unmarshalError := json.Unmarshal(create, &created)
	if unmarshalError != nil {
		return nil, Error.UnknownError(unmarshalError.Error())
	}
	if created == nil {
		return nil, Error.UnknownError("response without the reversals envelope")
	}
	return created, Error.StarkErrors{}
}

func Get(id string, user user.User) (StrTedReversal, Error.StarkErrors) {
	//	Retrieve a specific StrTedReversal
	//
	//	Receive a single StrTedReversal struct previously created in the Stark Infra API by its id
	//
	//	Parameters (required):
	//	- id [string]: Struct unique id. ex: "6280549418565632"
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- strTedReversal struct with updated attributes
	get, err := utils.Get(resource, id, nil, user)
	if err.Errors != nil {
		return StrTedReversal{}, err
	}
	var strTedReversal *StrTedReversal
	unmarshalError := json.Unmarshal(get, &strTedReversal)
	if unmarshalError != nil {
		return StrTedReversal{}, Error.UnknownError(unmarshalError.Error())
	}
	if strTedReversal == nil {
		return StrTedReversal{}, Error.UnknownError("response without the reversal envelope")
	}
	return *strTedReversal, Error.StarkErrors{}
}

func Query(params map[string]interface{}, user user.User) (chan StrTedReversal, chan Error.StarkErrors) {
	//	Retrieve StrTedReversals
	//
	//	Receive a channel of StrTedReversal structs previously created in the Stark Infra API
	//
	//	Parameters (optional):
	//	- params [map[string]interface{}, default nil]: map of parameters for the query. The Core only encodes string, []string, int, bool and map values: any other type (int64, []interface{}, time.Time) is sent empty.
	//		- limit [int, default nil]: Maximum number of structs to be retrieved. Unlimited if nil. ex: 35
	//		- after [string, default nil]: Date filter for structs created only after specified date. ex: "2022-01-01"
	//		- before [string, default nil]: Date filter for structs created only before specified date. ex: "2022-01-02"
	//		- status [slice of strings, default nil]: Filter for status of retrieved structs. Options: []string{"created", "processing", "pending", "canceled", "success", "failed"}
	//		- ids [slice of strings, default nil]: Slice of ids to filter retrieved structs. Max = 100. ex: []string{"6280549418565632", "5718398139318272"}
	//		- endToEndIds [slice of strings, default nil]: STR control numbers to filter retrieved structs. Max = 100. ex: []string{"STR20220101000000001"}
	//		- externalIds [slice of strings, default nil]: Slice of external ids to filter retrieved structs. Max = 100. ex: []string{"my-reversal-1"}
	//		- tags [slice of strings, default nil]: Tags to filter retrieved structs. ex: []string{"reversals"}
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- channel of StrTedReversal structs with updated attributes
	reversals := make(chan StrTedReversal)
	reversalsError := make(chan Error.StarkErrors)
	query, errorChannel := utils.Query(resource, params, user)
	go func() {
		for content := range query {
			var strTedReversal StrTedReversal
			contentByte, _ := json.Marshal(content)
			err := json.Unmarshal(contentByte, &strTedReversal)
			if err != nil {
				reversalsError <- Error.UnknownError(err.Error())
				continue
			}
			reversals <- strTedReversal
		}
		for err := range errorChannel {
			reversalsError <- err
		}
		close(reversals)
		close(reversalsError)
	}()
	return reversals, reversalsError
}

func Page(params map[string]interface{}, user user.User) ([]StrTedReversal, string, Error.StarkErrors) {
	//	Retrieve paged StrTedReversals
	//
	//	Receive a slice of up to 100 StrTedReversal structs previously created in the Stark Infra API and the cursor to the next page.
	//	Use this function instead of Query if you want to manually page your reversals.
	//
	//	Parameters (optional):
	//	- params [map[string]interface{}, default nil]: map of parameters for the query. The Core only encodes string, []string, int, bool and map values: any other type (int64, []interface{}, time.Time) is sent empty.
	//		- cursor [string, default nil]: Cursor returned on the previous page function call
	//		- limit [int, default 100]: Maximum number of structs to be retrieved. Max = 100. ex: 35
	//		- after [string, default nil]: Date filter for structs created only after specified date. ex: "2022-01-01"
	//		- before [string, default nil]: Date filter for structs created only before specified date. ex: "2022-01-02"
	//		- status [slice of strings, default nil]: Filter for status of retrieved structs. Options: []string{"created", "processing", "pending", "canceled", "success", "failed"}
	//		- ids [slice of strings, default nil]: Slice of ids to filter retrieved structs. Max = 100. ex: []string{"6280549418565632", "5718398139318272"}
	//		- endToEndIds [slice of strings, default nil]: STR control numbers to filter retrieved structs. Max = 100. ex: []string{"STR20220101000000001"}
	//		- externalIds [slice of strings, default nil]: Slice of external ids to filter retrieved structs. Max = 100. ex: []string{"my-reversal-1"}
	//		- tags [slice of strings, default nil]: Tags to filter retrieved structs. ex: []string{"reversals"}
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- slice of StrTedReversal structs with updated attributes
	//	- cursor to retrieve the next page of StrTedReversal structs
	page, cursor, err := utils.Page(resource, params, user)
	if err.Errors != nil {
		return nil, "", err
	}
	var strTedReversals []StrTedReversal
	unmarshalError := json.Unmarshal(page, &strTedReversals)
	if unmarshalError != nil {
		return nil, "", Error.UnknownError(unmarshalError.Error())
	}
	if strTedReversals == nil {
		return nil, "", Error.UnknownError("response without the reversals envelope")
	}
	return strTedReversals, cursor, Error.StarkErrors{}
}
