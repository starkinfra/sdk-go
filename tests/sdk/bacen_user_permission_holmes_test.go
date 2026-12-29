package sdk

import (
	"os"
	"testing"

	BacenUserPermissionHolmes "github.com/starkinfra/sdk-go/starkinfra/bacenuserpermissionholmes"
	Example "github.com/starkinfra/sdk-go/tests/utils/generator"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBacenUserPermissionHolmesQuery(t *testing.T) {
	requireStrSandbox(t)

	holmes, errorChannel := BacenUserPermissionHolmes.Query(map[string]interface{}{"limit": 5}, nil)

	got := drainStr(t, holmes, errorChannel)

	for _, entity := range got {
		assert.NotEmpty(t, entity.Id)
	}
	assert.True(t, len(got) <= 5)
}

func TestBacenUserPermissionHolmesPage(t *testing.T) {
	requireStrSandbox(t)

	holmes, _, err := BacenUserPermissionHolmes.Page(map[string]interface{}{"limit": 2}, nil)

	requireNoStarkErrors(t, err)
	assert.True(t, len(holmes) <= 2)
}

func TestBacenUserPermissionHolmesGet(t *testing.T) {
	requireStrSandbox(t)
	holmes, _, err := BacenUserPermissionHolmes.Page(map[string]interface{}{"limit": 1}, nil)
	requireNoStarkErrors(t, err)
	if len(holmes) == 0 {
		t.Skip("no permission query in the sandbox")
	}

	got, err := BacenUserPermissionHolmes.Get(holmes[0].Id, nil)

	requireNoStarkErrors(t, err)
	assert.Equal(t, holmes[0].Id, got.Id)
}

func TestBacenUserPermissionHolmesCreate(t *testing.T) {
	requireStrSandboxWrites(t)
	taxId := os.Getenv("STR_SANDBOX_HOLMES_TAX_ID")
	if taxId == "" {
		t.Skip("set STR_SANDBOX_HOLMES_TAX_ID to a sandbox test tax id")
	}
	holmes := Example.BacenUserPermissionHolmes(taxId)

	created, err := BacenUserPermissionHolmes.Create(holmes, nil)

	requireNoStarkErrors(t, err)
	require.Len(t, created, 1)
	assert.Equal(t, "created", created[0].Status)
	assert.Equal(t, taxId, created[0].TaxId)
	assert.Equal(t, holmes[0].Tags, created[0].Tags)
}
