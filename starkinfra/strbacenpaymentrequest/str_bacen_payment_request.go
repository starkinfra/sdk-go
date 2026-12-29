package strbacenpaymentrequest

import (
	"encoding/json"
	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/user"
	"github.com/starkinfra/sdk-go/starkinfra/utils"
	"time"
)

//	StrBacenPaymentRequest struct
//
//	An STR Bacen Payment Request is a charge the BCB issues to your institution.
//	It is created by inbound STR messages, so the resource is read only. Pay it through StrBacenPayment.
//
//	Attributes (return-only):
//	- Id [string]: Unique id of the Bacen payment request. ex: "5981626624917504"
//	- Amount [int]: Amount in cents. ex: 12050 (R$ 120.50)
//	- BacenId [string]: Unique operation number (NUOp) of the STR message that carried the operation. ex: "20018183202201010000007"
//	- EndToEndId [string]: SLB control number (NumCtrlSLB) that identifies the charge. Use it as the OriginalEndToEndId to pay it. ex: "SLB20220101000000007"
//	- ReferenceId [string]: SLB control number of the original operation the charge refers to (NumCtrlSLBOr), when informed.
//	- ReferenceTaxId [string]: CNPJ of the agreement holder (CNPJConv), when informed.
//	- Due [time.Time]: Due date of the charge, informed by the BCB, as the end of the due day. ex: time.Date(2022, 1, 10, 23, 59, 59, 999999000, time.UTC)
//	- Description [string]: Free text describing the operation. ex: "STR fee"
//	- Reason [string]: Reason for the charge. Options: "financialStrFee", "nonFinancialStrFee", "settlementBacenFee", "sisbacenSettlementFee", "nonFinancialSisbacenFee", "other"
//	- AccountNumber [string]: Number of the account to be debited, when informed.
//	- AccountType [string]: Type of the account to be debited, when informed.
//	- BranchCode [string]: Branch code of the account to be debited, when informed.
//	- BankCode [string]: ISPB of your institution. ex: "20018183"
//	- TaxId [string]: CPF or CNPJ of the debited client, when informed. ex: "20.018.183/0001-80"
//	- Status [string]: Current status of the Bacen payment request. Options: "created", "canceled"
//	- Created [time.Time]: Creation datetime for the StrBacenPaymentRequest. ex: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC)
//	- Updated [time.Time]: Latest update datetime for the StrBacenPaymentRequest. ex: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC)

type StrBacenPaymentRequest struct {
	Id             string     `json:",omitempty"`
	Amount         int        `json:",omitempty"`
	BacenId        string     `json:",omitempty"`
	EndToEndId     string     `json:",omitempty"`
	ReferenceId    string     `json:",omitempty"`
	ReferenceTaxId string     `json:",omitempty"`
	Due            *time.Time `json:",omitempty"`
	Description    string     `json:",omitempty"`
	Reason         string     `json:",omitempty"`
	AccountNumber  string     `json:",omitempty"`
	AccountType    string     `json:",omitempty"`
	BranchCode     string     `json:",omitempty"`
	BankCode       string     `json:",omitempty"`
	TaxId          string     `json:",omitempty"`
	Status         string     `json:",omitempty"`
	Created        *time.Time `json:",omitempty"`
	Updated        *time.Time `json:",omitempty"`
}

var resource = map[string]string{"name": "StrBacenPaymentRequest"}

func Get(id string, user user.User) (StrBacenPaymentRequest, Error.StarkErrors) {
	//	Retrieve a specific StrBacenPaymentRequest
	//
	//	Receive a single StrBacenPaymentRequest struct previously received in the Stark Infra API by its id
	//
	//	Parameters (required):
	//	- id [string]: Struct unique id. ex: "5981626624917504"
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- strBacenPaymentRequest struct with updated attributes
	get, err := utils.Get(resource, id, nil, user)
	if err.Errors != nil {
		return StrBacenPaymentRequest{}, err
	}
	var strBacenPaymentRequest *StrBacenPaymentRequest
	unmarshalError := json.Unmarshal(get, &strBacenPaymentRequest)
	if unmarshalError != nil {
		return StrBacenPaymentRequest{}, Error.UnknownError(unmarshalError.Error())
	}
	if strBacenPaymentRequest == nil {
		return StrBacenPaymentRequest{}, Error.UnknownError("response without the request envelope")
	}
	return *strBacenPaymentRequest, Error.StarkErrors{}
}

func Query(params map[string]interface{}, user user.User) (chan StrBacenPaymentRequest, chan Error.StarkErrors) {
	//	Retrieve StrBacenPaymentRequests
	//
	//	Receive a channel of StrBacenPaymentRequest structs previously received in the Stark Infra API
	//
	//	Parameters (optional):
	//	- params [map[string]interface{}, default nil]: map of parameters for the query. The Core only encodes string, []string, int, bool and map values: any other type (int64, []interface{}, time.Time) is sent empty.
	//		- limit [int, default nil]: Maximum number of structs to be retrieved. Unlimited if nil. ex: 35
	//		- after [string, default nil]: Date filter for structs created only after specified date. ex: "2022-01-01"
	//		- before [string, default nil]: Date filter for structs created only before specified date. ex: "2022-01-02"
	//		- status [slice of strings, default nil]: Filter for status of retrieved structs. Options: []string{"created", "canceled"}
	//		- ids [slice of strings, default nil]: Slice of ids to filter retrieved structs. Max = 100. ex: []string{"5981626624917504", "5718398139318272"}
	//		- endToEndIds [slice of strings, default nil]: SLB control numbers to filter retrieved structs. Max = 100. ex: []string{"SLB20220101000000007"}
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- channel of StrBacenPaymentRequest structs with updated attributes
	requests := make(chan StrBacenPaymentRequest)
	requestsError := make(chan Error.StarkErrors)
	query, errorChannel := utils.Query(resource, params, user)
	go func() {
		for content := range query {
			var strBacenPaymentRequest StrBacenPaymentRequest
			contentByte, _ := json.Marshal(content)
			err := json.Unmarshal(contentByte, &strBacenPaymentRequest)
			if err != nil {
				requestsError <- Error.UnknownError(err.Error())
				continue
			}
			requests <- strBacenPaymentRequest
		}
		for err := range errorChannel {
			requestsError <- err
		}
		close(requests)
		close(requestsError)
	}()
	return requests, requestsError
}

func Page(params map[string]interface{}, user user.User) ([]StrBacenPaymentRequest, string, Error.StarkErrors) {
	//	Retrieve paged StrBacenPaymentRequests
	//
	//	Receive a slice of up to 100 StrBacenPaymentRequest structs previously received in the Stark Infra API and the cursor to the next page.
	//	Use this function instead of Query if you want to manually page your requests.
	//
	//	Parameters (optional):
	//	- params [map[string]interface{}, default nil]: map of parameters for the query. The Core only encodes string, []string, int, bool and map values: any other type (int64, []interface{}, time.Time) is sent empty.
	//		- cursor [string, default nil]: Cursor returned on the previous page function call
	//		- limit [int, default 100]: Maximum number of structs to be retrieved. Max = 100. ex: 35
	//		- after [string, default nil]: Date filter for structs created only after specified date. ex: "2022-01-01"
	//		- before [string, default nil]: Date filter for structs created only before specified date. ex: "2022-01-02"
	//		- status [slice of strings, default nil]: Filter for status of retrieved structs. Options: []string{"created", "canceled"}
	//		- ids [slice of strings, default nil]: Slice of ids to filter retrieved structs. Max = 100. ex: []string{"5981626624917504", "5718398139318272"}
	//		- endToEndIds [slice of strings, default nil]: SLB control numbers to filter retrieved structs. Max = 100. ex: []string{"SLB20220101000000007"}
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- slice of StrBacenPaymentRequest structs with updated attributes
	//	- cursor to retrieve the next page of StrBacenPaymentRequest structs
	page, cursor, err := utils.Page(resource, params, user)
	if err.Errors != nil {
		return nil, "", err
	}
	var strBacenPaymentRequests []StrBacenPaymentRequest
	unmarshalError := json.Unmarshal(page, &strBacenPaymentRequests)
	if unmarshalError != nil {
		return nil, "", Error.UnknownError(unmarshalError.Error())
	}
	if strBacenPaymentRequests == nil {
		return nil, "", Error.UnknownError("response without the requests envelope")
	}
	return strBacenPaymentRequests, cursor, Error.StarkErrors{}
}
