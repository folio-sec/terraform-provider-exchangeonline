package unified_group

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/command"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/types"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/users_and_groups"
)

var (
	errMissing  = &command.APIError{StatusCode: http.StatusNotFound, ExceptionType: "ManagementObjectNotFoundException"}
	errNotReady = &command.APIError{StatusCode: http.StatusInternalServerError, Message: "We failed to update the unified group. Please try again later."}
	errFatal    = &command.APIError{StatusCode: http.StatusInternalServerError, Message: "boom"}
)

// stubGroups answers the calls in order. The last answer is repeated.
type stubGroups struct {
	gets, updates       []error
	group               users_and_groups.UnifiedGroupResponse
	getCalls, setCalls  int
	onGet               func(call int, g *users_and_groups.UnifiedGroupResponse)
	messages            []string
	ignoreUpdatedValues bool
	// sent and deadline record the last update, and the deadline of the last call.
	sent     users_and_groups.UnifiedGroupRequestUpdateParameters
	deadline time.Time
}

func answer(errs []error, call int) error {
	if len(errs) == 0 {
		return nil
	}
	return errs[min(call, len(errs)-1)]
}

func (s *stubGroups) Get(ctx context.Context, _ string) (*users_and_groups.UnifiedGroupResponse, error) {
	s.deadline, _ = ctx.Deadline()
	err := answer(s.gets, s.getCalls)
	s.getCalls++
	if err != nil {
		return nil, err
	}
	if s.onGet != nil {
		s.onGet(s.getCalls, &s.group)
	}
	g := s.group
	return &g, nil
}

func (s *stubGroups) Update(_ context.Context, p users_and_groups.UnifiedGroupRequestUpdateParameters) ([]string, error) {
	s.sent = p
	err := answer(s.updates, s.setCalls)
	s.setCalls++
	if err == nil && !s.ignoreUpdatedValues {
		if p.Alias != nil {
			s.group.Alias = *p.Alias
		}
		if p.HiddenFromExchangeClientsEnabled != nil {
			s.group.HiddenFromExchangeClientsEnabled = *p.HiddenFromExchangeClientsEnabled
			s.group.HiddenFromAddressListsEnabled = *p.HiddenFromExchangeClientsEnabled
		}
		if p.HiddenFromAddressListsEnabled != nil {
			s.group.HiddenFromAddressListsEnabled = *p.HiddenFromAddressListsEnabled
		}
	}
	return s.messages, err
}

func newStub() (*stubGroups, *updater) {
	s := &stubGroups{group: users_and_groups.UnifiedGroupResponse{ExternalDirectoryObjectId: "id", Alias: "old"}}
	return s, &updater{groups: s, timing: timing{pollInterval: time.Millisecond, aliasSettlePeriod: 50 * time.Millisecond}}
}

func aliasParameters() users_and_groups.UnifiedGroupRequestUpdateParameters {
	alias := "new"
	return users_and_groups.UnifiedGroupRequestUpdateParameters{Identity: "id", Alias: &alias}
}

func short(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	t.Cleanup(cancel)
	return ctx
}

func TestUpdater_waitForGroup(t *testing.T) {
	t.Parallel()
	s, u := newStub()
	s.gets = []error{errMissing, errMissing, nil}
	group, err := u.waitForGroup(context.Background(), "ID", time.Minute)
	require.NoError(t, err)
	require.Equal(t, "old", group.Alias)
	require.Equal(t, 3, s.getCalls)

	s, u = newStub()
	s.gets = []error{errFatal}
	_, err = u.waitForGroup(context.Background(), "id", time.Minute)
	require.ErrorIs(t, err, errFatal)
	require.Equal(t, 1, s.getCalls)

	s, u = newStub()
	s.gets = []error{errMissing}
	_, err = u.waitForGroup(short(t), "id", time.Minute)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.True(t, command.IsNotFound(err), "the reason must be part of the error")
}

func TestUpdater_waitForGroup_limit(t *testing.T) {
	t.Parallel()
	s, u := newStub()
	s.gets = []error{errMissing}
	_, err := u.waitForGroup(context.Background(), "id", 20*time.Millisecond)
	require.True(t, command.IsNotFound(err))
	require.NotErrorIs(t, err, context.DeadlineExceeded)
	require.Greater(t, s.getCalls, 1)

	// The limit only applies to a missing group. A call that is slow, for example because it is throttled, can finish.
	s, u = newStub()
	s.onGet = func(int, *users_and_groups.UnifiedGroupResponse) { time.Sleep(20 * time.Millisecond) }
	_, err = u.waitForGroup(context.Background(), "id", time.Millisecond)
	require.NoError(t, err)
	require.Zero(t, s.deadline)
}

func TestUpdater_find(t *testing.T) {
	t.Parallel()
	s, u := newStub()
	s.gets = []error{errMissing, nil}
	group, err := u.find(context.Background(), "id")
	require.NoError(t, err)
	require.NotNil(t, group)

	s, u = newStub()
	s.gets = []error{errMissing}
	group, err = u.find(context.Background(), "id")
	require.NoError(t, err)
	require.Nil(t, group)
	require.Equal(t, readNotFoundAttempts, s.getCalls)

	s, u = newStub()
	s.gets = []error{errFatal}
	_, err = u.find(context.Background(), "id")
	require.ErrorIs(t, err, errFatal)
}

func TestUpdater_apply(t *testing.T) {
	t.Parallel()
	t.Run("waits until the group is ready", func(t *testing.T) {
		s, u := newStub()
		s.updates = []error{errMissing, errNotReady, nil}
		s.messages = []string{"careful", "no settings of 'x' have been modified"}
		group, warnings, err := u.apply(context.Background(), aliasParameters(), true)
		require.NoError(t, err)
		require.Equal(t, "new", group.Alias)
		require.Equal(t, 3, s.setCalls)
		require.Equal(t, []warning{{"Exchange Online returned a warning", "careful"}}, warnings)
	})
	t.Run("a missing group is an error for an existing resource", func(t *testing.T) {
		s, u := newStub()
		s.updates = []error{errMissing}
		_, _, err := u.apply(short(t), aliasParameters(), false)
		require.True(t, command.IsNotFound(err))
		require.Equal(t, 1, s.setCalls)
	})
	t.Run("other errors are not repeated", func(t *testing.T) {
		s, u := newStub()
		s.updates = []error{errFatal}
		_, _, err := u.apply(context.Background(), aliasParameters(), true)
		require.ErrorIs(t, err, errFatal)
		require.Equal(t, 1, s.setCalls)
	})
	t.Run("waits for an outdated read", func(t *testing.T) {
		s, u := newStub()
		s.ignoreUpdatedValues = true
		s.onGet = func(call int, g *users_and_groups.UnifiedGroupResponse) {
			if call == 3 {
				g.Alias = "new"
			}
		}
		_, _, err := u.apply(context.Background(), aliasParameters(), false)
		require.NoError(t, err)
		require.Equal(t, 3, s.getCalls)
		require.Equal(t, 1, s.setCalls)
	})
	t.Run("tolerates that a new group is missing after the update", func(t *testing.T) {
		s, u := newStub()
		s.gets = []error{errMissing, nil}
		_, _, err := u.apply(context.Background(), aliasParameters(), true)
		require.NoError(t, err)

		s, u = newStub()
		s.gets = []error{errMissing, nil}
		_, _, err = u.apply(short(t), aliasParameters(), false)
		require.True(t, command.IsNotFound(err))
	})
	t.Run("names the setting that was not confirmed", func(t *testing.T) {
		s, u := newStub()
		s.ignoreUpdatedValues = true
		s.messages = []string{"not allowed"}
		_, warnings, err := u.apply(short(t), aliasParameters(), false)
		require.ErrorContains(t, err, "new value of alias")
		require.Equal(t, []warning{{"Exchange Online returned a warning", "not allowed"}}, warnings, "the warning can contain the reason")
	})
}

func TestUpdater_settleAlias(t *testing.T) {
	t.Parallel()
	created := func(age time.Duration) *types.MultiFormatTime {
		return &types.MultiFormatTime{Time: time.Now().Add(-age)}
	}

	// watch ends the watching at the given read, so that the tests do not depend on
	// the number of reads within a period. It adds a warning about the timeout.
	watch := func(t *testing.T, s *stubGroups, u *updater, end int, onGet func(call int, g *users_and_groups.UnifiedGroupResponse)) context.Context {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		t.Cleanup(cancel)
		u.timing.aliasSettlePeriod = time.Hour
		s.group.WhenCreatedUTC = created(0)
		s.onGet = func(call int, g *users_and_groups.UnifiedGroupResponse) {
			if onGet != nil {
				onGet(call, g)
			}
			if call == end {
				cancel()
			}
		}
		return ctx
	}

	t.Run("a new group without a configured alias is not watched", func(t *testing.T) {
		s, u := newStub()
		s.group.WhenCreatedUTC = created(0)
		_, _, err := u.update(context.Background(), users_and_groups.UnifiedGroupRequestUpdateParameters{Identity: "id"}, true)
		require.NoError(t, err)
		require.Equal(t, 1, s.getCalls)
	})
	t.Run("an old group is not watched", func(t *testing.T) {
		s, u := newStub()
		s.group.WhenCreatedUTC = created(time.Hour)
		_, _, err := u.update(context.Background(), aliasParameters(), false)
		require.NoError(t, err)
		require.Equal(t, 1, s.getCalls)
	})
	t.Run("sets the alias again", func(t *testing.T) {
		s, u := newStub()
		ctx := watch(t, s, u, 6, func(call int, g *users_and_groups.UnifiedGroupResponse) {
			if call == 4 {
				g.Alias = "old"
			}
		})
		// The group can be missing on another server when the alias is set again.
		s.updates = []error{nil, errMissing, nil}
		s.messages = []string{"careful"}
		group, warnings, err := u.update(ctx, aliasParameters(), true)
		require.NoError(t, err)
		require.Equal(t, "new", group.Alias)
		require.Equal(t, 3, s.setCalls)
		require.Len(t, warnings, 3, "the warnings of both updates are kept, and one is about the end")
	})
	t.Run("keeps other changes when the alias is set again", func(t *testing.T) {
		s, u := newStub()
		ctx := watch(t, s, u, 6, func(call int, g *users_and_groups.UnifiedGroupResponse) {
			if call == 4 {
				g.Alias, g.HiddenFromAddressListsEnabled = "old", true
			}
		})
		parameters, hidden, clients, address := aliasParameters(), false, true, ""
		parameters.HiddenFromAddressListsEnabled, parameters.HiddenFromExchangeClientsEnabled = &hidden, &clients
		parameters.PrimarySmtpAddress = &address
		group, _, err := u.update(ctx, parameters, true)
		require.NoError(t, err)
		require.Equal(t, 2, s.setCalls)
		require.Equal(t, "new", group.Alias)
		require.True(t, group.HiddenFromAddressListsEnabled)
		require.Equal(t, users_and_groups.UnifiedGroupRequestUpdateParameters{
			Identity: "id", Alias: parameters.Alias, PrimarySmtpAddress: &address,
		}, s.sent)
	})
	t.Run("tolerates a missing group", func(t *testing.T) {
		s, u := newStub()
		ctx := watch(t, s, u, 3, nil)
		s.gets = []error{nil, errMissing, nil}
		_, _, err := u.update(ctx, aliasParameters(), true)
		require.NoError(t, err)
		require.Equal(t, 3, s.getCalls)
	})
	// The settings are already applied, so an error would only lose the resource.
	t.Run("continues after a failed read", func(t *testing.T) {
		s, u := newStub()
		ctx := watch(t, s, u, 3, nil)
		s.gets = []error{nil, errFatal, nil}
		_, _, err := u.update(ctx, aliasParameters(), true)
		require.NoError(t, err)
		require.Equal(t, 3, s.getCalls)
	})
	for name, failure := range map[string]error{"failing": errFatal, "missing": errMissing} {
		t.Run("warns if the last reads were "+name, func(t *testing.T) {
			s, u := newStub()
			s.group.WhenCreatedUTC = created(-time.Hour)
			s.gets = []error{nil, failure}
			group, warnings, err := u.update(context.Background(), aliasParameters(), true)
			require.NoError(t, err)
			require.Equal(t, "new", group.Alias)
			require.Len(t, warnings, 1)
			require.Contains(t, warnings[0].detail, failure.Error())
		})
	}
	t.Run("fails if the alias cannot be set again", func(t *testing.T) {
		s, u := newStub()
		ctx := watch(t, s, u, 6, func(call int, g *users_and_groups.UnifiedGroupResponse) {
			if call == 2 {
				g.Alias = "old"
			}
		})
		s.updates = []error{nil, errFatal}
		_, _, err := u.update(ctx, aliasParameters(), true)
		require.ErrorIs(t, err, errFatal)
	})
	t.Run("a timeout is only a warning", func(t *testing.T) {
		s, u := newStub()
		u.timing.aliasSettlePeriod = time.Hour
		s.group.WhenCreatedUTC = created(0)
		group, warnings, err := u.update(short(t), aliasParameters(), true)
		require.NoError(t, err)
		require.Equal(t, "new", group.Alias)
		require.Len(t, warnings, 1)
	})
}

func TestRemainingSettleTime(t *testing.T) {
	now := time.Now()
	group := func(created time.Time) *users_and_groups.UnifiedGroupResponse {
		return &users_and_groups.UnifiedGroupResponse{WhenCreatedUTC: &types.MultiFormatTime{Time: created}}
	}
	require.Equal(t, 40*time.Second, remainingSettleTime(group(now.Add(-20*time.Second)), now, time.Minute))
	require.Zero(t, remainingSettleTime(group(now.Add(-time.Hour)), now, time.Minute))
	require.Equal(t, time.Minute, remainingSettleTime(group(now.Add(time.Hour)), now, time.Minute), "a wrong clock must not extend the period")
	require.Zero(t, remainingSettleTime(&users_and_groups.UnifiedGroupResponse{}, now, time.Minute))
}

func TestIsNotReady(t *testing.T) {
	for _, message := range []string{
		"We failed to update the unified group. Please try again later.",
		"The group 'x' isn't ready for management yet.",
		"Another group update is in progress.",
	} {
		require.True(t, isNotReady(&command.APIError{StatusCode: http.StatusInternalServerError, Message: message}), message)
		require.False(t, isNotReady(&command.APIError{StatusCode: http.StatusBadRequest, Message: message}), message)
		require.False(t, isNotReady(errors.New(message)), message)
	}
	require.False(t, isNotReady(errFatal))
}

// The defaults have to cover what was measured: a new group appears after about
// 10 seconds, and its alias is reset about 16 seconds after the creation.
func TestDefaultTiming(t *testing.T) {
	require.GreaterOrEqual(t, defaultTiming.aliasSettlePeriod, 30*time.Second)
	require.GreaterOrEqual(t, defaultTiming.dataSourceWait, 20*time.Second)
	require.GreaterOrEqual(t, defaultTiming.pollInterval, time.Second, "do not flood the service")

	require.Equal(t, defaultTiming, NewSettingsResource().(*settingsResource).updater.timing)
	require.Equal(t, defaultTiming, NewDataSource().(*groupDataSource).updater.timing)
}
