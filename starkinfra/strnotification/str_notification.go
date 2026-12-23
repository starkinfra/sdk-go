package strnotification

import (
	"encoding/json"
	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/user"
	"github.com/starkinfra/sdk-go/starkinfra/utils"
	"time"
)

//	StrNotification struct
//
//	An STR Notification is an operational event STR publishes to your institution: session opening and closing,
//	published balances, time grid updates, participant updates and general communications.
//	The resource is read only.
//
//	Attributes (return-only):
//	- Id [string]: Unique id of the notification. ex: "4644337115725824"
//	- BankCode [string]: ISPB of your institution. ex: "20018183"
//	- Type [string]: Type of the event. Options: "strOpen", "strClose", "strBalance", "gridUpdate", "participantUpdate", "generalCommunication"
//	- Description [string]: Description of the event. ex: "STR session opened"
//	- Metadata [map[string]interface{}]: Event-specific data, such as the published balance on strBalance notifications.
//	- ReferenceDate [string]: Movement date the event refers to, without time. ex: "2022-01-01"
//	- Created [time.Time]: Creation datetime for the StrNotification. ex: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC)
//	- Updated [time.Time]: Latest update datetime for the StrNotification. ex: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC)

type StrNotification struct {
	Id            string                 `json:",omitempty"`
	BankCode      string                 `json:",omitempty"`
	Type          string                 `json:",omitempty"`
	Description   string                 `json:",omitempty"`
	Metadata      map[string]interface{} `json:",omitempty"`
	ReferenceDate string                 `json:",omitempty"`
	Created       *time.Time             `json:",omitempty"`
	Updated       *time.Time             `json:",omitempty"`
}

var resource = map[string]string{"name": "StrNotification"}

func Get(id string, user user.User) (StrNotification, Error.StarkErrors) {
	//	Retrieve a specific StrNotification
	//
	//	Receive a single StrNotification struct previously received in the Stark Infra API by its id
	//
	//	Parameters (required):
	//	- id [string]: Struct unique id. ex: "4644337115725824"
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- strNotification struct with updated attributes
	get, err := utils.Get(resource, id, nil, user)
	if err.Errors != nil {
		return StrNotification{}, err
	}
	var strNotification *StrNotification
	unmarshalError := json.Unmarshal(get, &strNotification)
	if unmarshalError != nil {
		return StrNotification{}, Error.UnknownError(unmarshalError.Error())
	}
	if strNotification == nil {
		return StrNotification{}, Error.UnknownError("response without the notification envelope")
	}
	return *strNotification, Error.StarkErrors{}
}

func Query(params map[string]interface{}, user user.User) (chan StrNotification, chan Error.StarkErrors) {
	//	Retrieve StrNotifications
	//
	//	Receive a channel of StrNotification structs previously received in the Stark Infra API
	//
	//	Parameters (optional):
	//	- params [map[string]interface{}, default nil]: map of parameters for the query. The Core only encodes string, []string, int, bool and map values: any other type (int64, []interface{}, time.Time) is sent empty.
	//		- limit [int, default nil]: Maximum number of structs to be retrieved. Unlimited if nil. ex: 35
	//		- after [string, default nil]: Date filter for structs created only after specified date. ex: "2022-01-01"
	//		- before [string, default nil]: Date filter for structs created only before specified date. ex: "2022-01-02"
	//		- ids [slice of strings, default nil]: Slice of ids to filter retrieved structs. Max = 100. ex: []string{"4644337115725824", "5981626624917504"}
	//		- referenceDate [string, default nil]: Filter by the movement date the events refer to, as a string. ex: "2022-01-01"
	//		- types [slice of strings, default nil]: Filter by notification types. Options: []string{"strOpen", "strClose", "strBalance", "gridUpdate", "participantUpdate", "generalCommunication"}
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- channel of StrNotification structs with updated attributes
	notifications := make(chan StrNotification)
	notificationsError := make(chan Error.StarkErrors)
	query, errorChannel := utils.Query(resource, params, user)
	go func() {
		for content := range query {
			var strNotification StrNotification
			contentByte, _ := json.Marshal(content)
			err := json.Unmarshal(contentByte, &strNotification)
			if err != nil {
				notificationsError <- Error.UnknownError(err.Error())
				continue
			}
			notifications <- strNotification
		}
		for err := range errorChannel {
			notificationsError <- err
		}
		close(notifications)
		close(notificationsError)
	}()
	return notifications, notificationsError
}

func Page(params map[string]interface{}, user user.User) ([]StrNotification, string, Error.StarkErrors) {
	//	Retrieve paged StrNotifications
	//
	//	Receive a slice of up to 100 StrNotification structs previously received in the Stark Infra API and the cursor to the next page.
	//	Use this function instead of Query if you want to manually page your notifications.
	//
	//	Parameters (optional):
	//	- params [map[string]interface{}, default nil]: map of parameters for the query. The Core only encodes string, []string, int, bool and map values: any other type (int64, []interface{}, time.Time) is sent empty.
	//		- cursor [string, default nil]: Cursor returned on the previous page function call
	//		- limit [int, default 100]: Maximum number of structs to be retrieved. Max = 100. ex: 35
	//		- after [string, default nil]: Date filter for structs created only after specified date. ex: "2022-01-01"
	//		- before [string, default nil]: Date filter for structs created only before specified date. ex: "2022-01-02"
	//		- ids [slice of strings, default nil]: Slice of ids to filter retrieved structs. Max = 100. ex: []string{"4644337115725824", "5981626624917504"}
	//		- referenceDate [string, default nil]: Filter by the movement date the events refer to, as a string. ex: "2022-01-01"
	//		- types [slice of strings, default nil]: Filter by notification types. Options: []string{"strOpen", "strClose", "strBalance", "gridUpdate", "participantUpdate", "generalCommunication"}
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- slice of StrNotification structs with updated attributes
	//	- cursor to retrieve the next page of StrNotification structs
	page, cursor, err := utils.Page(resource, params, user)
	if err.Errors != nil {
		return nil, "", err
	}
	var strNotifications []StrNotification
	unmarshalError := json.Unmarshal(page, &strNotifications)
	if unmarshalError != nil {
		return nil, "", Error.UnknownError(unmarshalError.Error())
	}
	if strNotifications == nil {
		return nil, "", Error.UnknownError("response without the notifications envelope")
	}
	return strNotifications, cursor, Error.StarkErrors{}
}
