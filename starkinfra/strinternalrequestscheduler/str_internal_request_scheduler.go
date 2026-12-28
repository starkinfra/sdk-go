package strinternalrequestscheduler

import (
	"encoding/json"
	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/user"
	"github.com/starkinfra/sdk-go/starkinfra/utils"
	"time"
)

//	StrInternalRequestScheduler struct
//
//	An STR Internal Request Scheduler registers at the BCB an automatic movement of funds between your own treasury accounts.
//	Each institution holds a single scheduler: the API rejects the creation if one already exists, or while another is still being registered.
//	The scheduler is created with status "created" and changes only reflect on the stored struct once the BCB confirms them; follow the transition through the logs.
//	When you initialize a StrInternalRequestScheduler, the entity will not be automatically
//	created in the Stark Infra API. The 'Create' function sends the struct
//	to the Stark Infra API and returns the created struct.
//	For each account (settlement and electronic), percentage and amount are mutually exclusive, and at least one of the four parameters must be sent.
//	The SDK does not check either rule: the API does. Percentages are sent as strings and amounts in cents as integers, exactly as you pass them.
//	On the returned struct, the side that is not used comes back as "" (percentage) or 0 (amount). With omitempty, a zero field is not sent:
//	a scheduler read from the API and sent again to Create does not carry the "" and the 0 of the side that is not used.
//	The API refuses to get a scheduler while it is "created" (not yet confirmed by the BCB) or while an update is pending.
//	Follow it through the Query function and the logs meanwhile.
//
//	Parameters (optional):
//	- SettlementPercentage [string, default ""]: Percentage of the settlement account balance to move, as a string between "0" and "100". Mutually exclusive with SettlementAmount. ex: "80"
//	- SettlementAmount [int, default 0]: Amount in cents to move from the settlement account. Mutually exclusive with SettlementPercentage. ex: 1000000 (R$ 10000.00)
//	- ElectronicPercentage [string, default ""]: Percentage of the electronic account balance to move, as a string between "0" and "100". Mutually exclusive with ElectronicAmount. ex: "50"
//	- ElectronicAmount [int, default 0]: Amount in cents to move from the electronic account. Mutually exclusive with ElectronicPercentage. ex: 1000000 (R$ 10000.00)
//
//	Attributes (return-only):
//	- Id [string]: Unique id of the scheduler. ex: "5629499534213120"
//	- BankCode [string]: ISPB of your institution. ex: "20018183"
//	- Status [string]: Current status of the scheduler. Options: "created", "active", "failed"
//	- Created [time.Time]: Creation datetime for the StrInternalRequestScheduler. ex: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC)
//	- Updated [time.Time]: Latest update datetime for the StrInternalRequestScheduler. ex: time.Date(2022, 1, 1, 0, 0, 2, 0, time.UTC)

type StrInternalRequestScheduler struct {
	SettlementPercentage string     `json:",omitempty"`
	SettlementAmount     int        `json:",omitempty"`
	ElectronicPercentage string     `json:",omitempty"`
	ElectronicAmount     int        `json:",omitempty"`
	Id                   string     `json:",omitempty"`
	BankCode             string     `json:",omitempty"`
	Status               string     `json:",omitempty"`
	Created              *time.Time `json:",omitempty"`
	Updated              *time.Time `json:",omitempty"`
}

var resource = map[string]string{"name": "StrInternalRequestScheduler"}

func Create(scheduler StrInternalRequestScheduler, user user.User) (StrInternalRequestScheduler, Error.StarkErrors) {
	//	Create a StrInternalRequestScheduler
	//
	//	Register at the BCB an automatic movement of funds between your treasury accounts.
	//	Each institution holds a single scheduler. The API rejects the call if one already exists or is still being registered.
	//	The struct is sent as it is: the SDK does not validate or convert it. The Core only changes the body on the wire: keys become lowerCamel, nil values are dropped, and the text in field values that is in RFC 3339 format is rewritten: midnight becomes the date alone, any other time becomes the local clock followed by a literal "+00:00", with no conversion to UTC. A struct read from the API and sent again goes with its return-only fields that are not zero, and its Created and Updated are rewritten by the same rule. With omitempty, a zero field (0 or "") is not sent.
	//	There is no ExternalId: after an unknown error, Query the schedulers before calling again.
	//	Once it exists, use Update to change it.
	//
	//	Errors: only a 400 whose body is the API's {"errors": [...]} list carries its codes in err.Errors, and that is
	//	a refusal. Every other failure leaves the outcome unknown, because the scheduler may have been created:
	//	"inputError" and "unknownError" for a 400 whose body is not that list (neither is a refusal),
	//	"internalServerError" (500) and "unknownError" (401, 403, 404, 429, 502, 503, any other status, a network
	//	failure, the 15 s timeout, and a response that cannot be decoded).
	//
	//	Parameters (required):
	//	- scheduler [StrInternalRequestScheduler struct]: StrInternalRequestScheduler struct to be created in the API
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- StrInternalRequestScheduler struct with updated attributes
	create, err := utils.Single(resource, scheduler, user)
	if err.Errors != nil {
		return StrInternalRequestScheduler{}, err
	}
	var created *StrInternalRequestScheduler
	unmarshalError := json.Unmarshal(create, &created)
	if unmarshalError != nil {
		return StrInternalRequestScheduler{}, Error.UnknownError(unmarshalError.Error())
	}
	if created == nil {
		return StrInternalRequestScheduler{}, Error.UnknownError("response without the scheduler envelope")
	}
	return *created, Error.StarkErrors{}
}

func Get(id string, user user.User) (StrInternalRequestScheduler, Error.StarkErrors) {
	//	Retrieve a specific StrInternalRequestScheduler
	//
	//	Receive a single StrInternalRequestScheduler struct previously created in the Stark Infra API by its id.
	//	The API refuses the request while the scheduler is "created" or an update is pending.
	//
	//	Parameters (required):
	//	- id [string]: Struct unique id. ex: "5629499534213120"
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- StrInternalRequestScheduler struct with updated attributes
	get, err := utils.Get(resource, id, nil, user)
	if err.Errors != nil {
		return StrInternalRequestScheduler{}, err
	}
	var scheduler *StrInternalRequestScheduler
	unmarshalError := json.Unmarshal(get, &scheduler)
	if unmarshalError != nil {
		return StrInternalRequestScheduler{}, Error.UnknownError(unmarshalError.Error())
	}
	if scheduler == nil {
		return StrInternalRequestScheduler{}, Error.UnknownError("response without the scheduler envelope")
	}
	return *scheduler, Error.StarkErrors{}
}

func Query(params map[string]interface{}, user user.User) (chan StrInternalRequestScheduler, chan Error.StarkErrors) {
	//	Retrieve StrInternalRequestSchedulers
	//
	//	Receive a channel of StrInternalRequestScheduler structs previously created in the Stark Infra API
	//
	//	Parameters (optional):
	//	- params [map[string]interface{}, default nil]: map of parameters for the query. The Core only encodes string, []string, int, bool and map values: any other type (int64, []interface{}, time.Time) is sent empty.
	//		- limit [int, default nil]: Maximum number of structs to be retrieved. Unlimited if nil. ex: 35
	//		- after [string, default nil]: Date filter for structs created only after specified date. ex: "2022-01-01"
	//		- before [string, default nil]: Date filter for structs created only before specified date. ex: "2022-01-02"
	//		- status [slice of strings, default nil]: Filter for status of retrieved structs. Options: []string{"created", "active", "failed"}
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- channel of StrInternalRequestScheduler structs with updated attributes
	schedulers := make(chan StrInternalRequestScheduler)
	schedulersError := make(chan Error.StarkErrors)
	query, errorChannel := utils.Query(resource, params, user)
	go func() {
		for content := range query {
			var scheduler StrInternalRequestScheduler
			contentByte, _ := json.Marshal(content)
			err := json.Unmarshal(contentByte, &scheduler)
			if err != nil {
				schedulersError <- Error.UnknownError(err.Error())
				continue
			}
			schedulers <- scheduler
		}
		for err := range errorChannel {
			schedulersError <- err
		}
		close(schedulers)
		close(schedulersError)
	}()
	return schedulers, schedulersError
}

func Page(params map[string]interface{}, user user.User) ([]StrInternalRequestScheduler, string, Error.StarkErrors) {
	//	Retrieve paged StrInternalRequestSchedulers
	//
	//	Receive a slice of up to 100 StrInternalRequestScheduler structs previously created in the Stark Infra API and the cursor to the next page.
	//	Use this function instead of Query if you want to manually page your schedulers.
	//
	//	Parameters (optional):
	//	- params [map[string]interface{}, default nil]: map of parameters for the query. The Core only encodes string, []string, int, bool and map values: any other type (int64, []interface{}, time.Time) is sent empty.
	//		- cursor [string, default nil]: Cursor returned on the previous page function call
	//		- limit [int, default 100]: Maximum number of structs to be retrieved. Max = 100. ex: 35
	//		- after [string, default nil]: Date filter for structs created only after specified date. ex: "2022-01-01"
	//		- before [string, default nil]: Date filter for structs created only before specified date. ex: "2022-01-02"
	//		- status [slice of strings, default nil]: Filter for status of retrieved structs. Options: []string{"created", "active", "failed"}
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- slice of StrInternalRequestScheduler structs with updated attributes
	//	- cursor to retrieve the next page of StrInternalRequestScheduler structs
	page, cursor, err := utils.Page(resource, params, user)
	if err.Errors != nil {
		return nil, "", err
	}
	var schedulers []StrInternalRequestScheduler
	unmarshalError := json.Unmarshal(page, &schedulers)
	if unmarshalError != nil {
		return nil, "", Error.UnknownError(unmarshalError.Error())
	}
	if schedulers == nil {
		return nil, "", Error.UnknownError("response without the schedulers envelope")
	}
	return schedulers, cursor, Error.StarkErrors{}
}

func Update(id string, patchData map[string]interface{}, user user.User) (StrInternalRequestScheduler, Error.StarkErrors) {
	//	Update a StrInternalRequestScheduler
	//
	//	The update replaces the whole configuration: send every key you want to keep, because a key you leave out is removed from the scheduler.
	//	The map is sent as it is: the Core drops a nil value, keeps "" and 0 (they are sent), turns every key into lowerCamel and rewrites the RFC 3339 text in the map's values the same way as on Create (midnight becomes the date alone, any other time gets the local clock and a literal "+00:00").
	//	A scheduler read from the API returns the unused side as "" and 0: put only the value in use for each account in the map, never both.
	//	An empty or nil map sends {}: by the documented rule it would remove the configuration of both accounts, but how the API handles an update with no field is not confirmed yet, so always send the configuration you want to keep.
	//	The change is queued to the BCB and takes effect only once the BCB confirms it; follow it through the logs.
	//	For each account, percentage and amount are mutually exclusive, as on creation. The SDK sends exactly what is in the map and does not check the rule: the API does.
	//	The API refuses the update while the scheduler is "created" (not yet confirmed by the BCB) and while a previous update is still pending.
	//	There is no ExternalId. After an unknown error, before calling again, look for an "updating" log of this scheduler (log.Query with schedulerIds) created after your call and whose snapshot carries the configuration you sent: an older "updating" log does not confirm your call. A refusal because an update is pending can mean your earlier call was accepted.
	//	Only a 400 whose body is the API's {"errors": [...]} list is a refusal. Any other failure ("inputError", "internalServerError", "unknownError", a response that cannot be decoded) leaves the outcome unknown.
	//
	//	Parameters (required):
	//	- id [string]: Struct unique id. ex: "5629499534213120"
	//	- patchData [map[string]interface{}]: map with the configuration to be kept. ex: map[string]interface{}{"settlementPercentage": "80", "electronicAmount": 1000000}
	//		Parameters (optional):
	//		- settlementPercentage [string, default nil]: Percentage of the settlement account balance to move, as a string between "0" and "100". Mutually exclusive with settlementAmount. ex: "80"
	//		- settlementAmount [int, default nil]: Amount in cents to move from the settlement account. Mutually exclusive with settlementPercentage. ex: 1000000 (R$ 10000.00)
	//		- electronicPercentage [string, default nil]: Percentage of the electronic account balance to move, as a string between "0" and "100". Mutually exclusive with electronicAmount. ex: "50"
	//		- electronicAmount [int, default nil]: Amount in cents to move from the electronic account. Mutually exclusive with electronicPercentage. ex: 1000000 (R$ 10000.00)
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- StrInternalRequestScheduler struct with updated attributes
	update, err := utils.Patch(resource, id, patchData, user)
	if err.Errors != nil {
		return StrInternalRequestScheduler{}, err
	}
	var scheduler *StrInternalRequestScheduler
	unmarshalError := json.Unmarshal(update, &scheduler)
	if unmarshalError != nil {
		return StrInternalRequestScheduler{}, Error.UnknownError(unmarshalError.Error())
	}
	if scheduler == nil {
		return StrInternalRequestScheduler{}, Error.UnknownError("response without the scheduler envelope")
	}
	return *scheduler, Error.StarkErrors{}
}
