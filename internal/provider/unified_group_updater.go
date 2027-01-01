package provider

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/command"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/users_and_groups"
)

const readNotFoundAttempts = 3

// unifiedGroupClient is implemented by users_and_groups.UnifiedGroupManager.
type unifiedGroupClient interface {
	Get(ctx context.Context, identity string) (*users_and_groups.UnifiedGroupResponse, error)
	Update(ctx context.Context, parameters users_and_groups.UnifiedGroupRequestUpdateParameters) ([]string, error)
}

// timing controls how long the provider waits for Exchange Online.
type timing struct {
	pollInterval time.Duration
	// aliasSettlePeriod is how long the alias of a new group is watched. Entra
	// resets it once, about 16 seconds after the group was created.
	aliasSettlePeriod time.Duration
	// dataSourceWait is how long the data source waits for a group that is not in Exchange Online yet.
	dataSourceWait time.Duration
}

var defaultTiming = timing{pollInterval: 2 * time.Second, aliasSettlePeriod: time.Minute, dataSourceWait: 30 * time.Second}

// unifiedGroupUpdater reads and changes groups, and hides the delays of Exchange Online.
type unifiedGroupUpdater struct {
	groups unifiedGroupClient
	timing timing
}

// warning is a problem that does not fail the operation.
type warning struct{ summary, detail string }

// get reads the group and makes sure that the identity was resolved as an object ID.
func (u *unifiedGroupUpdater) get(ctx context.Context, groupID string) (*users_and_groups.UnifiedGroupResponse, error) {
	group, err := u.groups.Get(ctx, groupID)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(group.ExternalDirectoryObjectId, groupID) {
		return nil, fmt.Errorf("requested the group %s, but Exchange Online returned %s", groupID, group.ExternalDirectoryObjectId)
	}
	return group, nil
}

// waitForGroup waits until a group that was just created in Entra appears in
// Exchange Online. It gives up when the group is still missing after limit.
func (u *unifiedGroupUpdater) waitForGroup(ctx context.Context, groupID string, limit time.Duration) (*users_and_groups.UnifiedGroupResponse, error) {
	var group *users_and_groups.UnifiedGroupResponse
	start := time.Now()
	err := poll(ctx, u.timing.pollInterval, func() (bool, error) {
		var err error
		group, err = u.get(ctx, groupID)
		return err == nil, ignoreIf(err, func(err error) bool { return command.IsNotFound(err) && time.Since(start) < limit })
	})
	return group, err
}

// find reads an existing group. It returns nil if the group is missing repeatedly.
func (u *unifiedGroupUpdater) find(ctx context.Context, groupID string) (*users_and_groups.UnifiedGroupResponse, error) {
	var group *users_and_groups.UnifiedGroupResponse
	attempts := 0
	err := poll(ctx, u.timing.pollInterval, func() (bool, error) {
		attempts++
		var err error
		group, err = u.get(ctx, groupID)
		if command.IsNotFound(err) {
			return attempts >= readNotFoundAttempts, nil
		}
		return err == nil, err
	})
	if err != nil {
		return nil, err
	}
	return group, nil
}

// update changes the group, confirms the new values and protects the alias of a new group.
// isNew tolerates that the group is not visible on every server yet.
func (u *unifiedGroupUpdater) update(ctx context.Context, parameters users_and_groups.UnifiedGroupRequestUpdateParameters, isNew bool) (*users_and_groups.UnifiedGroupResponse, []warning, error) {
	group, warnings, err := u.apply(ctx, parameters, isNew)
	if err != nil || parameters.Alias == nil {
		return group, warnings, err
	}
	group, more, err := u.settleAlias(ctx, group, parameters)
	return group, append(warnings, more...), err
}

// apply changes the group and waits until the new values can be read.
func (u *unifiedGroupUpdater) apply(ctx context.Context, parameters users_and_groups.UnifiedGroupRequestUpdateParameters, isNew bool) (*users_and_groups.UnifiedGroupResponse, []warning, error) {
	isMissing := func(err error) bool { return isNew && command.IsNotFound(err) }

	var messages []string
	err := poll(ctx, u.timing.pollInterval, func() (bool, error) {
		var err error
		messages, err = u.groups.Update(ctx, parameters)
		return err == nil, ignoreIf(err, func(err error) bool { return isNotReady(err) || isMissing(err) })
	})
	if err != nil {
		return nil, nil, err
	}

	var group *users_and_groups.UnifiedGroupResponse
	var pending []string
	err = poll(ctx, u.timing.pollInterval, func() (bool, error) {
		var err error
		group, err = u.get(ctx, parameters.Identity)
		if err != nil {
			return false, ignoreIf(err, isMissing)
		}
		pending = pendingParameters(parameters, group)
		return len(pending) == 0, nil
	})
	if err != nil {
		if len(pending) > 0 {
			return nil, updateWarnings(messages), fmt.Errorf("the settings were sent, but Exchange Online does not return the new value of %s: %w", strings.Join(pending, ", "), err)
		}
		return nil, updateWarnings(messages), fmt.Errorf("the settings were sent, but could not be confirmed: %w", err)
	}
	return group, updateWarnings(messages), nil
}

// settleAlias keeps the alias of a recently created group until Entra no longer resets it.
func (u *unifiedGroupUpdater) settleAlias(ctx context.Context, group *users_and_groups.UnifiedGroupResponse, parameters users_and_groups.UnifiedGroupRequestUpdateParameters) (*users_and_groups.UnifiedGroupResponse, []warning, error) {
	var warnings []warning
	deadline := time.Now().Add(remainingSettleTime(group, time.Now(), u.timing.aliasSettlePeriod))

	for time.Now().Before(deadline) {
		err := wait(ctx, u.timing.pollInterval)
		if err == nil {
			var current *users_and_groups.UnifiedGroupResponse
			current, err = u.get(ctx, parameters.Identity)
			if err == nil {
				group = current
			}
		}
		switch {
		case err != nil && ctx.Err() != nil:
			// All settings were confirmed before, only the observation is incomplete.
			return group, append(warnings, warning{"The alias of the new group was not watched long enough",
				"The timeout ended before it was certain that Entra does not reset the alias. Run a plan later to check it, or use a longer timeout."}), nil
		case command.IsNotFound(err):
			continue
		case err != nil:
			return nil, warnings, err
		case group.Alias != *parameters.Alias:
			tflog.Info(ctx, "the alias was reset after the group was created, setting it again")
			var more []warning
			group, more, err = u.apply(ctx, parameters, true)
			warnings = append(warnings, more...)
			if err != nil {
				return nil, warnings, err
			}
		}
	}
	return group, warnings, nil
}

// remainingSettleTime returns how long the alias of the group still has to be
// watched. It never exceeds period, even if the clocks differ.
func remainingSettleTime(group *users_and_groups.UnifiedGroupResponse, now time.Time, period time.Duration) time.Duration {
	if group.WhenCreatedUTC == nil {
		return 0
	}
	return max(0, min(period, period-now.Sub(group.WhenCreatedUTC.Time)))
}

// updateWarnings drops the message that nothing had to be changed.
func updateWarnings(messages []string) []warning {
	var warnings []warning
	for _, message := range messages {
		if !strings.Contains(message, "no settings of") {
			warnings = append(warnings, warning{"Exchange Online returned a warning", message})
		}
	}
	return warnings
}

// isNotReady reports whether the update failed because the group is still being provisioned or updated.
func isNotReady(err error) bool {
	var apiErr *command.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusInternalServerError {
		return false
	}
	for _, message := range []string{
		"We failed to update the unified group",
		"isn't ready for management",
		"group update is in progress",
	} {
		if strings.Contains(apiErr.Message, message) {
			return true
		}
	}
	return false
}
