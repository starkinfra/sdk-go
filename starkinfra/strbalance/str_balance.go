package strbalance

import (
	"encoding/json"
	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/user"
	"github.com/starkinfra/sdk-go/starkinfra/utils"
	"time"
)

//	StrBalance struct
//
//	The StrBalance represents the current balance of your settlement and electronic accounts at the Central Bank of Brazil (BCB).
//	Balances are refreshed periodically by balance queries answered by the BCB, so each one reflects the last value it returned.
//	The resource is read only.
//
//	Attributes (return-only):
//	- Id [string]: Unique id of the balance. ex: "9901000000000001"
//	- Amount [int]: Current balance amount in cents. ex: 1234 (R$ 12.34)
//	- Type [string]: Treasury account the balance belongs to. Options: "settlement", "electronic"
//	- Currency [string]: Currency of the balance amount. ex: "BRL"
//	- Updated [time.Time]: Latest update datetime for the StrBalance. ex: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC)

type StrBalance struct {
	Id       string     `json:",omitempty"`
	Amount   int        `json:",omitempty"`
	Type     string     `json:",omitempty"`
	Currency string     `json:",omitempty"`
	Updated  *time.Time `json:",omitempty"`
}

var resource = map[string]string{"name": "StrBalance"}

func Query(user user.User) (chan StrBalance, chan Error.StarkErrors) {
	//	Retrieve StrBalances
	//
	//	Receive a channel of StrBalance structs, one for each treasury account, retrieved from the Stark Infra API.
	//	This route is not paginated: it always returns every account at once.
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkinfra.User was set before function call
	//
	//	Return:
	//	- channel of StrBalance structs with updated attributes
	balances := make(chan StrBalance)
	balancesError := make(chan Error.StarkErrors)
	query, errorChannel := utils.Query(resource, nil, user)
	go func() {
		for content := range query {
			var strBalance StrBalance
			contentByte, _ := json.Marshal(content)
			err := json.Unmarshal(contentByte, &strBalance)
			if err != nil {
				balancesError <- Error.UnknownError(err.Error())
				continue
			}
			balances <- strBalance
		}
		for err := range errorChannel {
			balancesError <- err
		}
		close(balances)
		close(balancesError)
	}()
	return balances, balancesError
}
