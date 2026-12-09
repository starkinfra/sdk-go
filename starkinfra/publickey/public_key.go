package publickey

import (
	"encoding/json"
	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/user"
	"github.com/starkinfra/sdk-go/starkinfra/utils"
	"time"
)

//	PublicKey struct
//
//	The PublicKey struct represents a public key used by Stark Infra to sign the messages it sends,
//	such as Webhook events. Use the keys listed here to verify the signature of those messages.
//
//	Attributes (return-only):
//	- Content [string]: PEM-encoded public key. ex: "-----BEGIN PUBLIC KEY-----\nMFYwEAYHKoZIzj0CAQYFK4EEAAoDQgAE...\n-----END PUBLIC KEY-----"
//	- Created [time.Time]: Creation datetime for the PublicKey. ex: time.Date(2020, 3, 10, 10, 30, 10, 0, time.UTC),

type PublicKey struct {
	Content string     `json:",omitempty"`
	Created *time.Time `json:",omitempty"`
}

func Query(params map[string]interface{}, user user.User) (chan PublicKey, chan Error.StarkErrors) {
	//	Retrieve PublicKey structs
	//
	//	Receive a channel of PublicKey structs listed in the Stark Infra API, newest first
	//
	//	Parameters (optional):
	//  - params [map[string]interface{}, default nil]: map of parameters for the query
	//		- limit [int, default nil]: Maximum number of structs to be retrieved. Unlimited if nil. It must be an int between 1 and 100. ex: 35
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- Channel of PublicKey structs with updated attributes
	publicKeys := make(chan PublicKey)
	publicKeysError := make(chan Error.StarkErrors)
	go func() {
		defer close(publicKeys)
		defer close(publicKeysError)
		limit, hasLimit := params["limit"]
		hasLimit = hasLimit && limit != nil
		cursor := ""
		for {
			pageParams := map[string]interface{}{}
			if hasLimit {
				pageParams["limit"] = limit
			}
			if cursor != "" {
				pageParams["cursor"] = cursor
			}
			page, nextCursor, err := Page(pageParams, user)
			if err.Errors != nil {
				publicKeysError <- err
				return
			}
			for _, publicKey := range page {
				publicKeys <- publicKey
			}
			if hasLimit || nextCursor == "" {
				return
			}
			cursor = nextCursor
		}
	}()
	return publicKeys, publicKeysError
}

func Page(params map[string]interface{}, user user.User) ([]PublicKey, string, Error.StarkErrors) {
	//	Retrieve paged PublicKey structs
	//
	//	Receive a slice of up to 100 PublicKey structs listed in the Stark Infra API and the cursor to the next page.
	//	Use this function instead of query if you want to manually page your requests.
	//
	//	Parameters (optional):
	//  - params [map[string]interface{}, default nil]: map of parameters for the query
	//		- cursor [string, default nil]: Cursor returned on the previous page function call
	//		- limit [int, default 100]: Maximum number of structs to be retrieved. It must be an int between 1 and 100. ex: 50
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- Slice of PublicKey structs with updated attributes
	//	- Cursor to retrieve the next page of PublicKey structs
	query := map[string]interface{}{}
	for _, key := range []string{"limit", "cursor"} {
		if value, ok := params[key]; ok {
			query[key] = value
		}
	}
	// The generic page helper would read the list under "keys" (last word of the resource name); the API returns "publicKeys"
	raw, err := utils.GetRaw("public-key", query, user, "", true)
	if err.Errors != nil {
		return nil, "", err
	}
	var data struct {
		Cursor     string      `json:"cursor"`
		PublicKeys []PublicKey `json:"publicKeys"`
	}
	unmarshalError := json.Unmarshal(raw.Content, &data)
	if unmarshalError != nil {
		return nil, "", Error.UnknownError(unmarshalError.Error())
	}
	return data.PublicKeys, data.Cursor, Error.StarkErrors{}
}
