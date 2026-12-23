package strstatement

import (
	"encoding/json"
	"fmt"
	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/user"
	"github.com/starkinfra/sdk-go/starkinfra/utils"
	"time"
)

//	StrStatement struct
//
//	An STR Statement is the statement of one of your treasury accounts at the BCB for a given movement date.
//	It is created with status "created" and filled asynchronously as STR returns its chunks.
//	Once it reaches "success", download it with Csv or Chunk.
//	When you initialize a StrStatement, the entity will not be automatically
//	created in the Stark Infra API. The 'Create' function sends the struct
//	to the Stark Infra API and returns the created struct.
//
//	Parameters (required):
//	- Type [string]: Treasury account to be reported. Options: "settlement", "electronic"
//	- After [time.Time]: Start of the window. It must be on the same movement date as Before and not in the future, which the API checks. Pass the value in time.UTC: the Core does not convert it to UTC, it sends a midnight value as the date alone ("2022-01-01") and any other time with its own clock and microseconds followed by a literal "+00:00" (time.Now().UTC() goes out as ".123456+00:00"). ex: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC)
//	- Before [time.Time]: End of the window, on the same movement date as After and not in the future, sent the same way. ex: time.Date(2022, 1, 1, 23, 59, 59, 0, time.UTC)
//
//	Attributes (return-only):
//	- Id [string]: Unique id of the statement. ex: "9902000000000001"
//	- Status [string]: Current status of the statement. Options: "created", "processing", "success", "failed"
//	- InitialBalance [int]: Balance in cents at the start of the window. The API returns null until the statement is filled, which reads 0 here: it is meaningful only with status "success". ex: 199998765432
//	- FinalBalance [int]: Balance in cents at the end of the window. The API returns null until the statement is filled, which reads 0 here: it is meaningful only with status "success". ex: 200003838226
//	- TransactionCount [int]: Number of transactions in the statement. ex: 1428
//	- ChunkCount [int]: Number of chunks the statement was split into. ex: 3
//	- Created [time.Time]: Creation datetime for the StrStatement. ex: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC)
//	- Updated [time.Time]: Latest update datetime for the StrStatement. ex: time.Date(2022, 1, 1, 0, 0, 2, 0, time.UTC)

type StrStatement struct {
	Type             string     `json:",omitempty"`
	After            *time.Time `json:",omitempty"`
	Before           *time.Time `json:",omitempty"`
	Id               string     `json:",omitempty"`
	Status           string     `json:",omitempty"`
	InitialBalance   int        `json:",omitempty"`
	FinalBalance     int        `json:",omitempty"`
	TransactionCount int        `json:",omitempty"`
	ChunkCount       int        `json:",omitempty"`
	Created          *time.Time `json:",omitempty"`
	Updated          *time.Time `json:",omitempty"`
}

var resource = map[string]string{"name": "StrStatement"}

func Create(statement StrStatement, user user.User) (StrStatement, Error.StarkErrors) {
	//	Create a StrStatement
	//
	//	Ask STR for the statement of one treasury account over a time window. The struct is sent as it is:
	//	the SDK does not validate or convert it, and the API checks the window, answering with an error when it is
	//	missing, is not on a single movement date or is in the future. With omitempty, a zero field is not sent.
	//
	//	Errors: only a 400 whose body is the API's {"errors": [...]} list carries its codes in err.Errors, and that is
	//	a refusal. Every other failure leaves the outcome unknown, because the statement may have been created:
	//	"inputError" and "unknownError" for a 400 whose body is not that list (neither is a refusal),
	//	"internalServerError" (500) and "unknownError" (401, 403, 404, 429, 502, 503, any other status, a network
	//	failure, the 15 s timeout, and a response that cannot be decoded). After a failure that is not a 400 refusal,
	//	Query the statements before creating again, so the same window is not requested twice.
	//
	//	Parameters (required):
	//	- statement [StrStatement struct]: StrStatement struct to be created in the API
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- StrStatement struct with updated attributes
	create, err := utils.Single(resource, statement, user)
	if err.Errors != nil {
		return StrStatement{}, err
	}
	var created *StrStatement
	unmarshalError := json.Unmarshal(create, &created)
	if unmarshalError != nil {
		return StrStatement{}, Error.UnknownError(unmarshalError.Error())
	}
	if created == nil {
		return StrStatement{}, Error.UnknownError("response without the statement envelope")
	}
	return *created, Error.StarkErrors{}
}

func Get(id string, user user.User) (StrStatement, Error.StarkErrors) {
	//	Retrieve a specific StrStatement
	//
	//	Receive a single StrStatement struct previously created in the Stark Infra API by its id
	//
	//	Parameters (required):
	//	- id [string]: Struct unique id. ex: "9902000000000001"
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- strStatement struct with updated attributes
	get, err := utils.Get(resource, id, nil, user)
	if err.Errors != nil {
		return StrStatement{}, err
	}
	var strStatement *StrStatement
	unmarshalError := json.Unmarshal(get, &strStatement)
	if unmarshalError != nil {
		return StrStatement{}, Error.UnknownError(unmarshalError.Error())
	}
	if strStatement == nil {
		return StrStatement{}, Error.UnknownError("response without the statement envelope")
	}
	return *strStatement, Error.StarkErrors{}
}

func Query(params map[string]interface{}, user user.User) (chan StrStatement, chan Error.StarkErrors) {
	//	Retrieve StrStatements
	//
	//	Receive a channel of StrStatement structs previously created in the Stark Infra API, most recent first.
	//	The route has no list filter besides limit.
	//
	//	Parameters (optional):
	//	- params [map[string]interface{}, default nil]: map of parameters for the query. The Core only encodes string, []string, int, bool and map values: any other type (int64, []interface{}, time.Time) is sent empty.
	//		- limit [int, default nil]: Maximum number of structs to be retrieved. Unlimited if nil. ex: 35
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- channel of StrStatement structs with updated attributes
	statements := make(chan StrStatement)
	statementsError := make(chan Error.StarkErrors)
	query, errorChannel := utils.Query(resource, params, user)
	go func() {
		for content := range query {
			var strStatement StrStatement
			contentByte, _ := json.Marshal(content)
			err := json.Unmarshal(contentByte, &strStatement)
			if err != nil {
				statementsError <- Error.UnknownError(err.Error())
				continue
			}
			statements <- strStatement
		}
		for err := range errorChannel {
			statementsError <- err
		}
		close(statements)
		close(statementsError)
	}()
	return statements, statementsError
}

func Page(params map[string]interface{}, user user.User) ([]StrStatement, string, Error.StarkErrors) {
	//	Retrieve paged StrStatements
	//
	//	Receive a slice of up to 100 StrStatement structs previously created in the Stark Infra API, most recent first, and the cursor to the next page.
	//	Use this function instead of Query if you want to manually page your statements.
	//
	//	Parameters (optional):
	//	- params [map[string]interface{}, default nil]: map of parameters for the query. The Core only encodes string, []string, int, bool and map values: any other type (int64, []interface{}, time.Time) is sent empty.
	//		- cursor [string, default nil]: Cursor returned on the previous page function call
	//		- limit [int, default 100]: Maximum number of structs to be retrieved. Max = 100. ex: 35
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- slice of StrStatement structs with updated attributes
	//	- cursor to retrieve the next page of StrStatement structs
	page, cursor, err := utils.Page(resource, params, user)
	if err.Errors != nil {
		return nil, "", err
	}
	var strStatements []StrStatement
	unmarshalError := json.Unmarshal(page, &strStatements)
	if unmarshalError != nil {
		return nil, "", Error.UnknownError(unmarshalError.Error())
	}
	if strStatements == nil {
		return nil, "", Error.UnknownError("response without the statements envelope")
	}
	return strStatements, cursor, Error.StarkErrors{}
}

func Csv(id string, user user.User) ([]byte, Error.StarkErrors) {
	//	Download a StrStatement as .csv
	//
	//	Get every chunk of a StrStatement concatenated into a single gzipped CSV attachment. The header row of each chunk after the first is stripped.
	//	The StrStatement must have reached status "success". The body is returned untouched: any 200 response is a success, even with an empty body. A non-200 answer that carries no error entries (a 400 with {} or an empty errors list) comes back as "unknownError", never as an empty success.
	//
	//	Parameters (required):
	//	- id [string]: Struct unique id. ex: "9902000000000001"
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- bytes of the StrStatement as a .csv file, gzip-compressed as the API serves it, exactly as received. The Core does not set Accept-Encoding, so Go's HTTP transport asks for gzip itself and, only when the response carries Content-Encoding: gzip, decompresses it before the bytes reach you.
	content, err := utils.GetContent(resource, id, nil, user, "csv")
	return downloaded(content, err)
}

func Chunk(id string, number int, user user.User) ([]byte, Error.StarkErrors) {
	//	Download one chunk of a StrStatement
	//
	//	Get a single gzipped chunk of a StrStatement. Chunks are numbered from 1 up to the StrStatement's ChunkCount.
	//	The StrStatement must have reached status "success". The body is returned untouched: any 200 response is a success, even with an empty body. A non-200 answer that carries no error entries (a 400 with {} or an empty errors list) comes back as "unknownError", never as an empty success.
	//
	//	Parameters (required):
	//	- id [string]: Struct unique id. ex: "9902000000000001"
	//	- number [int]: Chunk number, from 1 up to the StrStatement's ChunkCount. ex: 1
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- bytes of one chunk of the StrStatement in .csv format, gzip-compressed as the API serves it, exactly as received. The Core does not set Accept-Encoding, so Go's HTTP transport asks for gzip itself and, only when the response carries Content-Encoding: gzip, decompresses it before the bytes reach you.
	content, err := utils.GetContent(resource, id, nil, user, fmt.Sprintf("chunk/%v", number))
	return downloaded(content, err)
}

// downloaded tells a 200 with an empty body (empty non-nil bytes) from a non-200 whose error has no entries (nil bytes).
func downloaded(content []byte, err Error.StarkErrors) ([]byte, Error.StarkErrors) {
	if err.Errors == nil && content == nil {
		return nil, Error.UnknownError("response without content")
	}
	return content, err
}
