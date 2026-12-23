package sdk

import (
	"testing"
	"time"

	StrStatement "github.com/starkinfra/sdk-go/starkinfra/strstatement"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStrStatementQuery(t *testing.T) {
	requireStrSandbox(t)

	statements, errorChannel := StrStatement.Query(map[string]interface{}{"limit": 5}, nil)

	got := drainStr(t, statements, errorChannel)

	for _, statement := range got {
		assert.NotEmpty(t, statement.Id)
	}
	assert.True(t, len(got) <= 5)
}

func TestStrStatementPage(t *testing.T) {
	requireStrSandbox(t)

	statements, _, err := StrStatement.Page(map[string]interface{}{"limit": 2}, nil)

	requireNoStarkErrors(t, err)
	assert.True(t, len(statements) <= 2)
}

func TestStrStatementGet(t *testing.T) {
	requireStrSandbox(t)
	statements, _, err := StrStatement.Page(map[string]interface{}{"limit": 1}, nil)
	requireNoStarkErrors(t, err)
	if len(statements) == 0 {
		t.Skip("no statement in the sandbox")
	}

	statement, err := StrStatement.Get(statements[0].Id, nil)

	requireNoStarkErrors(t, err)
	assert.Equal(t, statements[0].Id, statement.Id)
}

// successfulStatement returns a filled statement of the sandbox, or skips the test when there is none.
func successfulStatement(t *testing.T) StrStatement.StrStatement {
	requireStrSandbox(t)
	statements, _, err := StrStatement.Page(map[string]interface{}{"limit": 100}, nil)
	requireNoStarkErrors(t, err)
	for _, statement := range statements {
		if statement.Status == "success" && statement.ChunkCount > 0 {
			return statement
		}
	}
	t.Skip("no successful statement with chunks in the sandbox")
	return StrStatement.StrStatement{}
}

func TestStrStatementCsv(t *testing.T) {
	statement := successfulStatement(t)

	csv, err := StrStatement.Csv(statement.Id, nil)

	requireNoStarkErrors(t, err)
	assert.NotEmpty(t, csv)
}

func TestStrStatementChunk(t *testing.T) {
	statement := successfulStatement(t)

	chunk, err := StrStatement.Chunk(statement.Id, 1, nil)

	requireNoStarkErrors(t, err)
	assert.NotEmpty(t, chunk)
}

func TestStrStatementCreate(t *testing.T) {
	requireStrSandboxWrites(t)
	today := time.Now().UTC().Truncate(24 * time.Hour)
	after := today.AddDate(0, 0, -1)
	before := after.Add(23*time.Hour + 59*time.Minute + 59*time.Second)

	statement, err := StrStatement.Create(StrStatement.StrStatement{
		Type:   "settlement",
		After:  &after,
		Before: &before,
	}, nil)

	requireNoStarkErrors(t, err)
	require.NotEmpty(t, statement.Id)
	assert.Equal(t, "created", statement.Status)
}
