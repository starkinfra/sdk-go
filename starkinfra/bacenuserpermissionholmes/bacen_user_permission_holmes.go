package bacenuserpermissionholmes

import (
	"encoding/json"
	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/user"
	"github.com/starkinfra/sdk-go/starkinfra/utils"
	"time"
)

//	BacenUserPermissionHolmes struct
//
//	A BacenUserPermissionHolmes queries the permissions a tax id holds at the BCB.
//	It is created with status "created" and resolved asynchronously; the answer lands in Status, Result and Permissions.
//	When you initialize a BacenUserPermissionHolmes, the entity will not be automatically
//	created in the Stark Infra API. The 'Create' function sends the structs
//	to the Stark Infra API and returns the slice of created structs.
//
//	Parameters (required):
//	- TaxId [string]: CPF or CNPJ to be queried. ex: "012.345.678-90"
//
//	Parameters (optional):
//	- Tags [slice of strings, default nil]: Slice of strings for reference when searching for BacenUserPermissionHolmes. ex: []string{"onboarding-check-0001"}
//
//	Attributes (return-only):
//	- Id [string]: Unique id of the permission query. ex: "5203062548709376"
//	- BankCode [string]: ISPB of your institution. ex: "20018183"
//	- Status [string]: Current status of the query. Options: "created", "solving", "solved", "failed"
//	- Result [string]: Whether the BCB found the tax id. Options: "found", "notFound". Empty until the query is solved.
//	- Permissions [slice of maps]: Permissions returned by the BCB, kept exactly as the API sends them. Each item has a "type" ("account", "representative") and a "result" ("allowed", "notAllowed"). ex: []map[string]interface{}{{"type": "account", "result": "allowed"}}
//	- Created [time.Time]: Creation datetime for the BacenUserPermissionHolmes. ex: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC)
//	- Updated [time.Time]: Latest update datetime for the BacenUserPermissionHolmes. ex: time.Date(2022, 1, 1, 0, 0, 2, 0, time.UTC)

type BacenUserPermissionHolmes struct {
	TaxId       string                   `json:",omitempty"`
	Tags        []string                 `json:",omitempty"`
	Id          string                   `json:",omitempty"`
	BankCode    string                   `json:",omitempty"`
	Status      string                   `json:",omitempty"`
	Result      string                   `json:",omitempty"`
	Permissions []map[string]interface{} `json:",omitempty"`
	Created     *time.Time               `json:",omitempty"`
	Updated     *time.Time               `json:",omitempty"`
}

var resource = map[string]string{"name": "BacenUserPermissionHolmes"}

func Create(holmes []BacenUserPermissionHolmes, user user.User) ([]BacenUserPermissionHolmes, Error.StarkErrors) {
	//	Create BacenUserPermissionHolmes
	//
	//	Send a slice of BacenUserPermissionHolmes structs for creation at the Stark Infra API. The structs are sent as they are:
	//	the SDK does not validate or convert them. The Core only changes the body on the wire: keys become lowerCamel, nil values are dropped, and the text in field values that is in RFC 3339 format is rewritten: midnight becomes the date alone, any other time becomes the local clock followed by a literal "+00:00", with no conversion to UTC. A struct read from the API and sent again goes with its return-only fields that are not zero, and its Created and Updated are rewritten by the same rule. Keys of nested maps become lowerCamel too. With omitempty, a zero field is not sent.
	//	There is no ExternalId. To find a create whose answer was lost, send a tag unique to the call and Query by it
	//	(the tags filter) before calling again.
	//
	//	Errors: only a 400 whose body is the API's {"errors": [...]} list carries its codes in err.Errors, and that is
	//	a refusal. Every other failure leaves the outcome unknown, because the queries may have been created:
	//	"inputError" and "unknownError" for a 400 whose body is not that list (neither is a refusal),
	//	"internalServerError" (500) and "unknownError" (401, 403, 404, 429, 502, 503, any other status, a network
	//	failure, the 15 s timeout, and a response that cannot be decoded).
	//
	//	Parameters (required):
	//	- holmes [slice of BacenUserPermissionHolmes structs]: Slice of BacenUserPermissionHolmes structs to be created in the API
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- slice of BacenUserPermissionHolmes structs with updated attributes
	create, err := utils.Multi(resource, holmes, nil, user)
	if err.Errors != nil {
		return nil, err
	}
	var created []BacenUserPermissionHolmes
	unmarshalError := json.Unmarshal(create, &created)
	if unmarshalError != nil {
		return nil, Error.UnknownError(unmarshalError.Error())
	}
	if created == nil {
		return nil, Error.UnknownError("response without the holmes envelope")
	}
	return created, Error.StarkErrors{}
}

func Get(id string, user user.User) (BacenUserPermissionHolmes, Error.StarkErrors) {
	//	Retrieve a specific BacenUserPermissionHolmes
	//
	//	Receive a single BacenUserPermissionHolmes struct previously created in the Stark Infra API by its id
	//
	//	Parameters (required):
	//	- id [string]: Struct unique id. ex: "5203062548709376"
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- BacenUserPermissionHolmes struct with updated attributes
	get, err := utils.Get(resource, id, nil, user)
	if err.Errors != nil {
		return BacenUserPermissionHolmes{}, err
	}
	var holmes *BacenUserPermissionHolmes
	unmarshalError := json.Unmarshal(get, &holmes)
	if unmarshalError != nil {
		return BacenUserPermissionHolmes{}, Error.UnknownError(unmarshalError.Error())
	}
	if holmes == nil {
		return BacenUserPermissionHolmes{}, Error.UnknownError("response without the holmes envelope")
	}
	return *holmes, Error.StarkErrors{}
}

func Query(params map[string]interface{}, user user.User) (chan BacenUserPermissionHolmes, chan Error.StarkErrors) {
	//	Retrieve BacenUserPermissionHolmes
	//
	//	Receive a channel of BacenUserPermissionHolmes structs previously created in the Stark Infra API
	//
	//	Parameters (optional):
	//	- params [map[string]interface{}, default nil]: map of parameters for the query. The Core only encodes string, []string, int, bool and map values: any other type (int64, []interface{}, time.Time) is sent empty.
	//		- limit [int, default nil]: Maximum number of structs to be retrieved. Unlimited if nil. ex: 35
	//		- after [string, default nil]: Date filter for structs created only after specified date. ex: "2022-01-01"
	//		- before [string, default nil]: Date filter for structs created only before specified date. ex: "2022-01-02"
	//		- status [slice of strings, default nil]: Filter for status of retrieved structs. Options: []string{"created", "solving", "solved", "failed"}
	//		- ids [slice of strings, default nil]: Slice of ids to filter retrieved structs. Max = 100. ex: []string{"5203062548709376", "5718398139318272"}
	//		- tags [slice of strings, default nil]: Tags to filter retrieved structs. ex: []string{"onboarding-check-0001"}
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- channel of BacenUserPermissionHolmes structs with updated attributes
	holmes := make(chan BacenUserPermissionHolmes)
	holmesError := make(chan Error.StarkErrors)
	query, errorChannel := utils.Query(resource, params, user)
	go func() {
		for content := range query {
			var entity BacenUserPermissionHolmes
			contentByte, _ := json.Marshal(content)
			err := json.Unmarshal(contentByte, &entity)
			if err != nil {
				holmesError <- Error.UnknownError(err.Error())
				continue
			}
			holmes <- entity
		}
		for err := range errorChannel {
			holmesError <- err
		}
		close(holmes)
		close(holmesError)
	}()
	return holmes, holmesError
}

func Page(params map[string]interface{}, user user.User) ([]BacenUserPermissionHolmes, string, Error.StarkErrors) {
	//	Retrieve paged BacenUserPermissionHolmes
	//
	//	Receive a slice of up to 100 BacenUserPermissionHolmes structs previously created in the Stark Infra API and the cursor to the next page.
	//	Use this function instead of Query if you want to manually page your queries.
	//
	//	Parameters (optional):
	//	- params [map[string]interface{}, default nil]: map of parameters for the query. The Core only encodes string, []string, int, bool and map values: any other type (int64, []interface{}, time.Time) is sent empty.
	//		- cursor [string, default nil]: Cursor returned on the previous page function call
	//		- limit [int, default 100]: Maximum number of structs to be retrieved. Max = 100. ex: 35
	//		- after [string, default nil]: Date filter for structs created only after specified date. ex: "2022-01-01"
	//		- before [string, default nil]: Date filter for structs created only before specified date. ex: "2022-01-02"
	//		- status [slice of strings, default nil]: Filter for status of retrieved structs. Options: []string{"created", "solving", "solved", "failed"}
	//		- ids [slice of strings, default nil]: Slice of ids to filter retrieved structs. Max = 100. ex: []string{"5203062548709376", "5718398139318272"}
	//		- tags [slice of strings, default nil]: Tags to filter retrieved structs. ex: []string{"onboarding-check-0001"}
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- slice of BacenUserPermissionHolmes structs with updated attributes
	//	- cursor to retrieve the next page of BacenUserPermissionHolmes structs
	page, cursor, err := utils.Page(resource, params, user)
	if err.Errors != nil {
		return nil, "", err
	}
	var holmes []BacenUserPermissionHolmes
	unmarshalError := json.Unmarshal(page, &holmes)
	if unmarshalError != nil {
		return nil, "", Error.UnknownError(unmarshalError.Error())
	}
	if holmes == nil {
		return nil, "", Error.UnknownError("response without the holmes envelope")
	}
	return holmes, cursor, Error.StarkErrors{}
}
