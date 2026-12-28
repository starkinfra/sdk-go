package strinstitution

import (
	"encoding/json"
	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/user"
	"github.com/starkinfra/sdk-go/starkinfra/utils"
)

//	StrInstitution struct
//
//	The StrInstitution list holds every institution registered as an STR participant at the BCB.
//	The list is refreshed by an internal worker, so results are eventually consistent with the BCB.
//	The resource is read only.
//
//	Attributes (return-only):
//	- Code [string]: Bank code (COMPE) of the institution, without leading zeros. Empty when the institution has none. ex: "341"
//	- Ispb [string]: ISPB code of the institution. ex: "60701190"
//	- Name [string]: Short name of the institution. ex: "ITAU UNIBANCO S.A."
//	- FullName [string]: Full name of the institution. ex: "ITAU UNIBANCO S.A."

type StrInstitution struct {
	Code     string `json:",omitempty"`
	Ispb     string `json:",omitempty"`
	Name     string `json:",omitempty"`
	FullName string `json:",omitempty"`
}

var resource = map[string]string{"name": "StrInstitution"}

func Query(params map[string]interface{}, user user.User) (chan StrInstitution, chan Error.StarkErrors) {
	//	Retrieve StrInstitutions
	//
	//	Receive a channel of StrInstitution structs, the institutions registered as STR participants at the BCB.
	//	This route is not paginated: one call returns the matching institutions up to limit. Without limit, the API's default applies, so pass limit (up to 10000) to get the whole list.
	//
	//	Parameters (optional):
	//	- params [map[string]interface{}, default nil]: map of parameters for the query. The Core only encodes string, []string, int, bool and map values: any other type (int64, []interface{}, time.Time) is sent empty.
	//		- limit [int, default nil]: Maximum number of structs in the single request. Max = 10000. ex: 5000
	//		- codes [slice of strings, default nil]: Bank codes (COMPE) to filter by. ex: []string{"341", "237"}
	//		- ispbs [slice of strings, default nil]: ISPB codes to filter by. ex: []string{"60701190"}
	//		- search [string, default nil]: Terms that the name, full name, code or ISPB must all match. ex: "itau"
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- channel of StrInstitution structs with updated attributes
	// The Core's fetch reads and rewrites the map, so the goroutine gets its own copy, as the Core's stream does.
	var query map[string]interface{}
	if params != nil {
		query = make(map[string]interface{}, len(params))
	}
	for key, value := range params {
		query[key] = value
	}
	institutions := make(chan StrInstitution)
	institutionsError := make(chan Error.StarkErrors)
	go func() {
		strInstitutions, err := page(query, user)
		for _, strInstitution := range strInstitutions {
			institutions <- strInstitution
		}
		if err.Errors != nil {
			institutionsError <- err
		}
		close(institutions)
		close(institutionsError)
	}()
	return institutions, institutionsError
}

func page(params map[string]interface{}, user user.User) ([]StrInstitution, Error.StarkErrors) {
	// A single page: the Core's stream caps each page at 100 and this route has no cursor to follow.
	body, _, err := utils.Page(resource, params, user)
	if err.Errors != nil {
		return nil, err
	}
	var strInstitutions []StrInstitution
	unmarshalError := json.Unmarshal(body, &strInstitutions)
	if unmarshalError != nil {
		return nil, Error.UnknownError(unmarshalError.Error())
	}
	if strInstitutions == nil {
		return nil, Error.UnknownError("response without the institutions envelope")
	}
	return strInstitutions, Error.StarkErrors{}
}
