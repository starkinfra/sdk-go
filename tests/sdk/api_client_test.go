package sdk

import (
	"github.com/starkinfra/core-go/starkcore/key"
	"github.com/starkinfra/core-go/starkcore/user/apiclient"
	"github.com/starkinfra/sdk-go/starkinfra"
	PixRequest "github.com/starkinfra/sdk-go/starkinfra/pixrequest"
	"github.com/starkinfra/sdk-go/tests/utils"
	"github.com/stretchr/testify/assert"
	"os"
	"testing"
)

func newApiClient(workspaceId string) apiclient.ApiClient {
	privateKey, _ := key.Create("")
	return apiclient.ApiClient{
		Id:          "5656565656565656",
		PrivateKey:  privateKey,
		Environment: utils.Environment,
		WorkspaceId: workspaceId,
	}
}

func TestApiClientAccessIdWithoutWorkspace(t *testing.T) {

	assert.Equal(t, "api-client/5656565656565656", newApiClient("").GetAcessId())
}

func TestApiClientAccessIdWithWorkspace(t *testing.T) {

	assert.Equal(t, "api-client/5656565656565656/workspace/4848484848484848", newApiClient("4848484848484848").GetAcessId())
}

func TestApiClientReplace(t *testing.T) {

	original := newApiClient("4848484848484848")

	replaced := original.Replace("1212121212121212")

	assert.IsType(t, apiclient.ApiClient{}, replaced)
	assert.Equal(t, "1212121212121212", replaced.WorkspaceId)
	assert.Equal(t, "4848484848484848", original.WorkspaceId)
}

func TestApiClientAsUserParameter(t *testing.T) {

	fake := useFakeApi(t, `{"requests": [], "cursor": ""}`)

	_, _, err := PixRequest.Page(map[string]interface{}{"limit": 1}, newApiClient("4848484848484848"))

	assert.Nil(t, err.Errors)
	assert.Equal(t, 1, len(fake.recorded))
	assert.Equal(t, "api-client/5656565656565656/workspace/4848484848484848", fake.recorded[0].Header.Get("Access-Id"))
}

func TestApiClientAsDefaultUser(t *testing.T) {

	fake := useFakeApi(t, `{"requests": [], "cursor": ""}`)
	starkinfra.User = newApiClient("")

	_, _, err := PixRequest.Page(map[string]interface{}{"limit": 1}, nil)

	assert.Nil(t, err.Errors)
	assert.Equal(t, 1, len(fake.recorded))
	assert.Equal(t, "api-client/5656565656565656", fake.recorded[0].Header.Get("Access-Id"))
}

func TestApiClientPixRequestPage(t *testing.T) {

	if os.Getenv("SANDBOX_API_CLIENT_ID") == "" || os.Getenv("SANDBOX_API_CLIENT_PRIVATE_KEY") == "" {
		t.Skip("SANDBOX_API_CLIENT_ID and SANDBOX_API_CLIENT_PRIVATE_KEY are required")
	}

	_, _, err := PixRequest.Page(map[string]interface{}{"limit": 1}, utils.ExampleApiClient)
	if err.Errors != nil {
		for _, e := range err.Errors {
			t.Errorf("code: %s, message: %s", e.Code, e.Message)
		}
	}
}
