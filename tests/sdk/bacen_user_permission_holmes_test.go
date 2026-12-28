package sdk

import (
	"fmt"
	"os"
	"testing"
	"time"

	BacenUserPermissionHolmes "github.com/starkinfra/sdk-go/starkinfra/bacenuserpermissionholmes"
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
	// A tag unique to the call finds the result if the answer is lost.
	tag := fmt.Sprintf("permission-holmes-test-%d", time.Now().UnixNano())

	created, err := BacenUserPermissionHolmes.Create([]BacenUserPermissionHolmes.BacenUserPermissionHolmes{{
		TaxId: taxId,
		Tags:  []string{tag},
	}}, nil)

	requireNoStarkErrors(t, err)
	require.Len(t, created, 1)
	assert.Equal(t, "created", created[0].Status)
	assert.Equal(t, taxId, created[0].TaxId)
	assert.Equal(t, []string{tag}, created[0].Tags)
}
