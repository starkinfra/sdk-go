package sdk

import (
	"testing"

	StrNotification "github.com/starkinfra/sdk-go/starkinfra/strnotification"
	"github.com/stretchr/testify/assert"
)

func TestStrNotificationQuery(t *testing.T) {
	requireStrSandbox(t)

	notifications, errorChannel := StrNotification.Query(map[string]interface{}{"limit": 5}, nil)

	got := drainStr(t, notifications, errorChannel)

	for _, notification := range got {
		assert.NotEmpty(t, notification.Id)
	}
	assert.True(t, len(got) <= 5)
}

func TestStrNotificationPage(t *testing.T) {
	requireStrSandbox(t)

	notifications, _, err := StrNotification.Page(map[string]interface{}{"limit": 2}, nil)

	requireNoStarkErrors(t, err)
	assert.True(t, len(notifications) <= 2)
}

func TestStrNotificationGet(t *testing.T) {
	requireStrSandbox(t)
	notifications, _, err := StrNotification.Page(map[string]interface{}{"limit": 1}, nil)
	requireNoStarkErrors(t, err)
	if len(notifications) == 0 {
		t.Skip("no notification in the sandbox")
	}

	notification, err := StrNotification.Get(notifications[0].Id, nil)

	requireNoStarkErrors(t, err)
	assert.Equal(t, notifications[0].Id, notification.Id)
}
