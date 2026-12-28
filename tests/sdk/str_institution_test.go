package sdk

import (
	"testing"

	StrInstitution "github.com/starkinfra/sdk-go/starkinfra/strinstitution"
	"github.com/stretchr/testify/assert"
)

func TestStrInstitutionQueryLimit(t *testing.T) {
	requireStrSandbox(t)

	institutions, errorChannel := StrInstitution.Query(map[string]interface{}{"limit": 5}, nil)

	got := drainStr(t, institutions, errorChannel)

	assert.True(t, len(got) <= 5)
}

func TestStrInstitutionQueryCodes(t *testing.T) {
	requireStrSandbox(t)

	institutions, errorChannel := StrInstitution.Query(map[string]interface{}{"codes": []string{"341"}}, nil)

	got := drainStr(t, institutions, errorChannel)

	for _, institution := range got {
		assert.Equal(t, "341", institution.Code)
	}
}
