package sdk

import (
	"github.com/starkinfra/sdk-go/starkinfra"
	PublicKey "github.com/starkinfra/sdk-go/starkinfra/publickey"
	"github.com/starkinfra/sdk-go/tests/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"strings"
	"testing"
)

func TestPublicKeyQuery(t *testing.T) {

	starkinfra.User = utils.ExampleProject

	publicKeys, errorChannel := PublicKey.Query(nil, nil)
	var previous *PublicKey.PublicKey
	count := 0
loop:
	for {
		select {
		case err := <-errorChannel:
			for _, e := range err.Errors {
				t.Errorf("code: %s, message: %s", e.Code, e.Message)
			}
		case publicKey, ok := <-publicKeys:
			if !ok {
				break loop
			}
			count++
			assert.Contains(t, publicKey.Content, "BEGIN PUBLIC KEY")
			require.NotNil(t, publicKey.Created)
			if previous != nil {
				assert.False(t, publicKey.Created.After(*previous.Created))
			}
			current := publicKey
			previous = &current
		}
	}
	assert.GreaterOrEqual(t, count, 1)
}

func TestPublicKeyQueryLimit(t *testing.T) {

	starkinfra.User = utils.ExampleProject

	var first PublicKey.PublicKey
	all, errorChannel := PublicKey.Query(nil, nil)
	select {
	case err := <-errorChannel:
		t.Fatalf("errors: %v", err.Errors)
	case first = <-all:
	}
	for range all {
	}

	var params = map[string]interface{}{}
	params["limit"] = 1

	publicKeys, errorChannel := PublicKey.Query(params, nil)
	var limited []PublicKey.PublicKey
loop:
	for {
		select {
		case err := <-errorChannel:
			for _, e := range err.Errors {
				t.Errorf("code: %s, message: %s", e.Code, e.Message)
			}
		case publicKey, ok := <-publicKeys:
			if !ok {
				break loop
			}
			limited = append(limited, publicKey)
		}
	}
	require.Len(t, limited, 1)
	assert.Equal(t, first.Content, limited[0].Content)
}

func TestPublicKeyQueryFail(t *testing.T) {

	starkinfra.User = utils.ExampleProject

	var params = map[string]interface{}{}
	params["limit"] = 150

	publicKeys, errorChannel := PublicKey.Query(params, nil)

	err := <-errorChannel
	assert.Equal(t, 1, len(err.Errors))
	assert.Equal(t, "invalidLimit", err.Errors[0].Code)
	_, ok := <-publicKeys
	assert.False(t, ok)
}

func TestPublicKeyPage(t *testing.T) {

	starkinfra.User = utils.ExampleProject

	var params = map[string]interface{}{}
	params["limit"] = 1

	seen := map[string]bool{}
	for i := 0; i < 2; i++ {
		publicKeys, cursor, err := PublicKey.Page(params, nil)
		if err.Errors != nil {
			for _, e := range err.Errors {
				t.Errorf("code: %s, message: %s", e.Code, e.Message)
			}
			break
		}
		for _, publicKey := range publicKeys {
			assert.True(t, strings.Contains(publicKey.Content, "BEGIN PUBLIC KEY"))
			assert.False(t, seen[publicKey.Content])
			seen[publicKey.Content] = true
		}
		if cursor == "" {
			break
		}
		params["cursor"] = cursor
	}
	assert.GreaterOrEqual(t, len(seen), 1)
}
