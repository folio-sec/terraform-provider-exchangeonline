package unified_group

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/folio-sec/terraform-provider-exchangeonline/internal/poll"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/command"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/users_and_groups"
)

// readNotFoundAttempts guards against a single wrong 404: servers do not see a
// new group at the same time, and a missing group is removed from the state.
const readNotFoundAttempts = 3

type client interface {
	Get(ctx context.Context, identity string) (*users_and_groups.UnifiedGroupResponse, error)
	Update(ctx context.Context, parameters users_and_groups.UnifiedGroupRequestUpdateParameters) ([]string, error)
}

// timing is a field and not a set of constants, so that tests do not have to wait.
type timing struct {
	pollInterval time.Duration
	// aliasSettlePeriod is counted from the creation of the group, see settleAlias.
	aliasSettlePeriod time.Duration
	// dataSourceWait limits how long a missing group is tolerated. A new group
	// appeared in Exchange Online after 6 to 10 seconds. A longer wait would
	// only delay the error for a wrong ID.
	dataSourceWait time.Duration
}

var defaultTiming = timing{pollInterval: 2 * time.Second, aliasSettlePeriod: time.Minute, dataSourceWait: 30 * time.Second}

// updater hides that changes in Exchange Online are eventually consistent.
type updater struct {
	groups client
	timing timing
}

type warning struct{ summary, detail string }

// get checks the ID of the result, because Exchange also resolves an identity
// as an alias, name or address and could return another group.
func (u *updater) get(ctx context.Context, groupID string) (*users_and_groups.UnifiedGroupResponse, error) {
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
// Exchange Online. limit only applies to a missing group and is not a timeout,
// so that a throttled request can still wait for its Retry-After.
func (u *updater) waitForGroup(ctx context.Context, groupID string, limit time.Duration) (*users_and_groups.UnifiedGroupResponse, error) {
	var group *users_and_groups.UnifiedGroupResponse
	start := time.Now()
	err := poll.Until(ctx, u.timing.pollInterval, func() (bool, error) {
		var err error
		group, err = u.get(ctx, groupID)
		return err == nil, poll.RetryIf(err, func(err error) bool { return command.IsNotFound(err) && time.Since(start) < limit })
	})
	return group, err
}

// find returns nil if the group does not exist.
func (u *updater) find(ctx context.Context, groupID string) (*users_and_groups.UnifiedGroupResponse, error) {
	var group *users_and_groups.UnifiedGroupResponse
	attempts := 0
	err := poll.Until(ctx, u.timing.pollInterval, func() (bool, error) {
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

// update changes the group and confirms the new values. For a new group
// (isNew), a 404 means that the server does not know it yet. For an existing
// group, it means that the group was deleted.
func (u *updater) update(ctx context.Context, parameters users_and_groups.UnifiedGroupRequestUpdateParameters, isNew bool) (*users_and_groups.UnifiedGroupResponse, []warning, error) {
	group, warnings, err := u.apply(ctx, parameters, isNew)
	if err != nil || parameters.Alias == nil {
		return group, warnings, err
	}
	group, more, err := u.settleAlias(ctx, group, parameters)
	return group, append(warnings, more...), err
}

// apply waits until the new values can be read. Otherwise the next plan could
// read an old value and show a change that nobody made.
func (u *updater) apply(ctx context.Context, parameters users_and_groups.UnifiedGroupRequestUpdateParameters, isNew bool) (*users_and_groups.UnifiedGroupResponse, []warning, error) {
	isMissing := func(err error) bool { return isNew && command.IsNotFound(err) }

	var messages []string
	err := poll.Until(ctx, u.timing.pollInterval, func() (bool, error) {
		var err error
		messages, err = u.groups.Update(ctx, parameters)
		return err == nil, poll.RetryIf(err, func(err error) bool { return isNotReady(err) || isMissing(err) })
	})
	if err != nil {
		return nil, nil, err
	}

	var group *users_and_groups.UnifiedGroupResponse
	var pending []string
	err = poll.Until(ctx, u.timing.pollInterval, func() (bool, error) {
		var err error
		group, err = u.get(ctx, parameters.Identity)
		if err != nil {
			return false, poll.RetryIf(err, isMissing)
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

// settleAlias watches the alias of a new group and sets it again if it was reset.
//
// Exchange Online resets the alias of a group that was created in Entra to its
// original value once, about 16 seconds after the creation. Without this, apply
// succeeds and the next plan shows the old alias. This is not documented. It was
// measured in January 2027: all 4 new groups were reset once, and the alias that
// was set again stayed. On older groups the alias was not reset, not even by an
// update of the group in Entra.
//
// Waiting before the first change would be simpler, but it would delay every
// creation and could not tell whether the reset has already happened.
func (u *updater) settleAlias(ctx context.Context, group *users_and_groups.UnifiedGroupResponse, parameters users_and_groups.UnifiedGroupRequestUpdateParameters) (*users_and_groups.UnifiedGroupResponse, []warning, error) {
	var warnings []warning
	deadline := time.Now().Add(remainingSettleTime(group, time.Now(), u.timing.aliasSettlePeriod))

	var readErr error
	for time.Now().Before(deadline) {
		err := poll.Wait(ctx, u.timing.pollInterval)
		if err == nil {
			var current *users_and_groups.UnifiedGroupResponse
			current, err = u.get(ctx, parameters.Identity)
			if err == nil {
				group = current
			}
			readErr = err
		}
		switch {
		case err != nil && ctx.Err() != nil:
			// The settings are already applied. After an error, the new resource would
			// be missing in the state, although probably nothing is wrong.
			return group, append(warnings, warning{"The alias of the new group was not watched long enough",
				"The timeout ended before it was certain that the alias is not reset. Run a plan later to check it, or use a longer timeout."}), nil
		case err != nil:
			continue // for the same reason; the group can also be missing on some servers
		case group.Alias != *parameters.Alias:
			tflog.Info(ctx, "the alias was reset after the group was created, setting it again")
			var more []warning
			// Only the alias was reset. Sending the other settings again could overwrite
			// a change that was made in the meantime. The address is an exception,
			// because an email address policy can derive it from the alias.
			group, more, err = u.apply(ctx, users_and_groups.UnifiedGroupRequestUpdateParameters{
				Identity:           parameters.Identity,
				Alias:              parameters.Alias,
				PrimarySmtpAddress: parameters.PrimarySmtpAddress,
			}, true)
			warnings = append(warnings, more...)
			if err != nil {
				return nil, warnings, err
			}
		}
	}
	if readErr != nil && !command.IsNotFound(readErr) {
		warnings = append(warnings, warning{"The alias of the new group could not be watched",
			"Run a plan later to check that the alias was not reset. The last error was: " + readErr.Error()})
	}
	return group, warnings, nil
}

// remainingSettleTime is limited to period, because the local clock can be behind
// the one of Exchange Online.
func remainingSettleTime(group *users_and_groups.UnifiedGroupResponse, now time.Time, period time.Duration) time.Duration {
	if group.WhenCreatedUTC == nil {
		return 0
	}
	return max(0, min(period, period-now.Sub(group.WhenCreatedUTC.Time)))
}

// updateWarnings drops the message that no settings were modified. It is expected
// when a value is already set, for example after a retry.
func updateWarnings(messages []string) []warning {
	var warnings []warning
	for _, message := range messages {
		if !strings.Contains(message, "no settings of") {
			warnings = append(warnings, warning{"Exchange Online returned a warning", message})
		}
	}
	return warnings
}

// isNotReady recognizes the temporary errors of a group that is still being
// provisioned. Exchange reports them as a generic status 500, so that only the
// message distinguishes them from other errors.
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
