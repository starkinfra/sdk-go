package sdk

import (
	"testing"

	StrInternalRequestScheduler "github.com/starkinfra/sdk-go/starkinfra/strinternalrequestscheduler"
	SchedulerLog "github.com/starkinfra/sdk-go/starkinfra/strinternalrequestscheduler/log"
	"github.com/stretchr/testify/assert"
)

// activeScheduler returns the active scheduler of the sandbox, or skips the test: the status filter may not be
// available yet, so the active one is picked client-side.
func activeScheduler(t *testing.T) StrInternalRequestScheduler.StrInternalRequestScheduler {
	schedulers, errorChannel := StrInternalRequestScheduler.Query(map[string]interface{}{"limit": 5}, nil)
	for _, scheduler := range drainStr(t, schedulers, errorChannel) {
		if scheduler.Status == "active" {
			return scheduler
		}
	}
	t.Skip("no active scheduler in the sandbox")
	return StrInternalRequestScheduler.StrInternalRequestScheduler{}
}

// keepSide copies the value in use of one account into the Update map.
func keepSide(configuration map[string]interface{}, side string, percentage string, amount int) {
	if percentage != "" {
		configuration[side+"Percentage"] = percentage
		return
	}
	if amount != 0 {
		configuration[side+"Amount"] = amount
	}
}

func TestStrInternalRequestSchedulerQuery(t *testing.T) {
	requireStrSandbox(t)

	schedulers, errorChannel := StrInternalRequestScheduler.Query(map[string]interface{}{"limit": 5}, nil)

	got := drainStr(t, schedulers, errorChannel)

	for _, scheduler := range got {
		assert.NotEmpty(t, scheduler.Id)
	}
	assert.True(t, len(got) <= 5)
}

func TestStrInternalRequestSchedulerPage(t *testing.T) {
	requireStrSandbox(t)

	schedulers, _, err := StrInternalRequestScheduler.Page(map[string]interface{}{"limit": 2}, nil)

	requireNoStarkErrors(t, err)
	assert.True(t, len(schedulers) <= 2)
}

func TestStrInternalRequestSchedulerGet(t *testing.T) {
	requireStrSandbox(t)
	active := activeScheduler(t)

	scheduler, err := StrInternalRequestScheduler.Get(active.Id, nil)

	requireNoStarkErrors(t, err)
	assert.Equal(t, active.Id, scheduler.Id)
}

func TestStrInternalRequestSchedulerUpdate(t *testing.T) {
	requireStrSandboxWrites(t)
	active := activeScheduler(t)
	logs, _, err := SchedulerLog.Page(map[string]interface{}{"schedulerIds": []string{active.Id}, "limit": 1}, nil)
	requireNoStarkErrors(t, err)
	if len(logs) > 0 && logs[0].Type == "updating" {
		t.Skip("an update is still pending for this scheduler")
	}
	// Re-sending the current configuration keeps it unchanged; it still queues an update to the BCB.
	// One non-empty value per account, never both.
	configuration := map[string]interface{}{}
	keepSide(configuration, "settlement", active.SettlementPercentage, active.SettlementAmount)
	keepSide(configuration, "electronic", active.ElectronicPercentage, active.ElectronicAmount)
	if len(configuration) == 0 {
		t.Skip("the active scheduler has no configured value to re-send")
	}

	scheduler, err := StrInternalRequestScheduler.Update(active.Id, configuration, nil)

	requireNoStarkErrors(t, err)
	assert.Equal(t, active.Id, scheduler.Id)
	assert.Equal(t, active.SettlementPercentage, scheduler.SettlementPercentage)
	assert.Equal(t, active.SettlementAmount, scheduler.SettlementAmount)
	assert.Equal(t, active.ElectronicPercentage, scheduler.ElectronicPercentage)
	assert.Equal(t, active.ElectronicAmount, scheduler.ElectronicAmount)
}
