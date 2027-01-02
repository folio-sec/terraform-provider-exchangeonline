package unified_group

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/folio-sec/terraform-provider-exchangeonline/internal/poll"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/graph"
)

type graphClient interface {
	Create(ctx context.Context, parameters graph.GroupCreateParameters) (*graph.Group, error)
	Get(ctx context.Context, id string) (*graph.Group, error)
	Update(ctx context.Context, id string, parameters graph.GroupUpdateParameters) error
	Delete(ctx context.Context, id string) error
	ListOwners(ctx context.Context, id string) ([]string, error)
	ListMembers(ctx context.Context, id string) ([]string, error)
	AddOwner(ctx context.Context, id, objectID string) error
	AddMember(ctx context.Context, id, objectID string) error
	RemoveOwner(ctx context.Context, id, objectID string) error
	RemoveMember(ctx context.Context, id, objectID string) error
}

// groupTiming is a field of groupUpdater, so that tests do not have to wait.
type groupTiming struct {
	pollInterval time.Duration
	// stableReads is how often in a row a result has to be read until it counts.
	//
	// The servers of Graph do not see a change at the same time. Measured in January
	// 2027: for up to 15 seconds after a creation or an update, reads returned the new
	// and the old state in turn, with up to 5 new ones in a row before an old one.
	// The same applies to a 404: a DELETE still failed with it 14 seconds after the creation.
	stableReads int
	// referenceWait is how long a change of an owner or member is repeated if the new
	// member does not exist, or if the last owner would be removed. Both can be the
	// answer of a server that does not know a change that was made a moment ago.
	referenceWait time.Duration
}

var defaultGroupTiming = groupTiming{pollInterval: time.Second, stableReads: 10, referenceWait: 30 * time.Second}

// groupUpdater hides that changes in Graph are eventually consistent.
type groupUpdater struct {
	groups graphClient
	timing groupTiming
}

// references are the owners and members. They are nil if they are not managed.
type references struct{ owners, members []string }

type snapshot struct {
	group *graph.Group
	references
}

// read only lists what is managed. A large group has many members.
func (u *groupUpdater) read(ctx context.Context, id string, want references) (snapshot, error) {
	var s snapshot
	var err error
	if s.group, err = u.groups.Get(ctx, id); err != nil {
		return s, err
	}
	if !s.group.Unified {
		return s, fmt.Errorf("the group %s is not a Microsoft 365 group", id)
	}
	if want.owners != nil {
		if s.owners, err = u.groups.ListOwners(ctx, id); err != nil {
			return s, err
		}
	}
	if want.members != nil {
		if s.members, err = u.groups.ListMembers(ctx, id); err != nil {
			return s, err
		}
	}
	return s, nil
}

// find returns false if the group does not exist.
func (u *groupUpdater) find(ctx context.Context, id string, managed references) (snapshot, bool, error) {
	var s snapshot
	missing := 0
	err := poll.Until(ctx, u.timing.pollInterval, func() (bool, error) {
		var err error
		s, err = u.read(ctx, id, managed)
		if graph.IsNotFound(err) {
			missing++
			return missing >= u.timing.stableReads, nil
		}
		return err == nil, err
	})
	return s, missing < u.timing.stableReads, err
}

// initialReferences returns the owners and members that fit into the request
// that creates the group. Owners are first, because an organization can require them.
func initialReferences(want references) references {
	owners := want.owners[:min(len(want.owners), graph.MaxReferencesOnCreate)]
	return references{owners, want.members[:min(len(want.members), graph.MaxReferencesOnCreate-len(owners))]}
}

// settle waits until the group and its references are as wanted. It sends what is
// still different after several equal reads in a row, for these reasons:
//   - The references of a new group (isNew) can only be changed once all servers know it.
//   - The list of references that update used can have been outdated.
//   - Exchange copies its changes to Entra, and that can undo an update in Graph. Measured
//     in January 2027: after Set-UnifiedGroup, 2 of 4 updates were lost within a minute,
//     and none of 4 without it. Updates that were sent again stayed.
func (u *groupUpdater) settle(ctx context.Context, id string, want graph.GroupUpdateParameters, refs references, isNew bool) (snapshot, error) {
	var s snapshot
	var pending []string
	known, matched := 0, 0
	isMissing := func(err error) bool { return isNew && graph.IsNotFound(err) }
	err := poll.Until(ctx, u.timing.pollInterval, func() (bool, error) {
		var err error
		s, err = u.read(ctx, id, refs)
		if err != nil {
			known, matched = 0, 0
			return false, poll.RetryIf(err, isMissing)
		}
		known++
		remaining := remainingParameters(want, s.group)
		if pending = pendingNames(remaining, refs, s.references); len(pending) == 0 {
			known, matched = 0, matched+1
			return matched >= u.timing.stableReads, nil
		}
		matched = 0
		if known < u.timing.stableReads {
			return false, nil
		}
		known = 0
		if remaining != (graph.GroupUpdateParameters{}) {
			if err := u.groups.Update(ctx, id, remaining); err != nil {
				return false, poll.RetryIf(err, isMissing)
			}
		}
		return false, u.syncReferences(ctx, id, refs, s.references)
	})
	if err != nil && len(pending) > 0 {
		return s, fmt.Errorf("the group does not have the expected %s: %w", strings.Join(pending, ", "), err)
	}
	return s, err
}

// remainingParameters returns the wanted properties that the group does not have.
func remainingParameters(want graph.GroupUpdateParameters, g *graph.Group) graph.GroupUpdateParameters {
	str := func(want *string, got string) *string {
		if want != nil && *want == got {
			return nil
		}
		return want
	}
	return graph.GroupUpdateParameters{
		DisplayName:  str(want.DisplayName, g.DisplayName),
		MailNickname: str(want.MailNickname, g.MailNickname),
		Description:  str(want.Description, g.Description),
		Visibility:   str(want.Visibility, g.Visibility),
	}
}

func pendingNames(remaining graph.GroupUpdateParameters, want, got references) []string {
	var names []string
	add := func(name string, pending bool) {
		if pending {
			names = append(names, name)
		}
	}
	differ := func(want, got []string) bool {
		return want != nil && (len(missing(want, got)) > 0 || len(missing(got, want)) > 0)
	}
	add("display_name", remaining.DisplayName != nil)
	add("mail_nickname", remaining.MailNickname != nil)
	add("description", remaining.Description != nil)
	add("visibility", remaining.Visibility != nil)
	add("owners", differ(want.owners, got.owners))
	add("members", differ(want.members, got.members))
	return names
}

// syncReferences adds before it removes, because a group must keep at least one owner.
func (u *groupUpdater) syncReferences(ctx context.Context, id string, want, current references) error {
	for _, change := range []struct {
		want, current []string
		add, remove   func(ctx context.Context, id, objectID string) error
	}{
		{want.owners, current.owners, u.groups.AddOwner, u.groups.RemoveOwner},
		{want.members, current.members, u.groups.AddMember, u.groups.RemoveMember},
	} {
		if change.want == nil {
			continue
		}
		for _, objectID := range missing(change.want, change.current) {
			start := time.Now()
			err := poll.Until(ctx, u.timing.pollInterval, func() (bool, error) {
				err := change.add(ctx, id, objectID)
				return err == nil, poll.RetryIf(err, func(err error) bool {
					return graph.IsNotFound(err) && time.Since(start) < u.timing.referenceWait
				})
			})
			if err != nil {
				return err
			}
		}
		for _, objectID := range missing(change.current, change.want) {
			start := time.Now()
			err := poll.Until(ctx, u.timing.pollInterval, func() (bool, error) {
				err := change.remove(ctx, id, objectID)
				// A server that does not know the new owner yet refuses to remove the old one.
				return err == nil, poll.RetryIf(err, func(err error) bool {
					return graph.IsLastOwner(err) && time.Since(start) < u.timing.referenceWait
				})
			})
			// A 404 means that someone else removed it. If not, settle tries it again.
			if err != nil && !graph.IsNotFound(err) {
				return err
			}
		}
	}
	return nil
}

// update changes an existing group.
func (u *groupUpdater) update(ctx context.Context, id string, parameters graph.GroupUpdateParameters, refs references) (snapshot, error) {
	if parameters != (graph.GroupUpdateParameters{}) {
		if err := u.groups.Update(ctx, id, parameters); err != nil {
			return snapshot{}, err
		}
	}
	if refs.owners != nil || refs.members != nil {
		current, err := u.read(ctx, id, refs)
		if err != nil {
			return current, err
		}
		if err := u.syncReferences(ctx, id, refs, current.references); err != nil {
			return current, err
		}
	}
	return u.settle(ctx, id, parameters, refs, false)
}

// delete waits until the group is gone, so that a replacement can use the same mail nickname.
func (u *groupUpdater) delete(ctx context.Context, id string) error {
	gone := 0
	err := poll.Until(ctx, u.timing.pollInterval, func() (bool, error) {
		err := u.groups.Delete(ctx, id)
		if graph.IsNotFound(err) {
			gone++ // or a server that does not know a new group yet
			return gone >= u.timing.stableReads, nil
		}
		return err == nil, err
	})
	if err != nil || gone >= u.timing.stableReads {
		return err
	}

	gone = 0
	err = poll.Until(ctx, u.timing.pollInterval, func() (bool, error) {
		_, err := u.groups.Get(ctx, id)
		if graph.IsNotFound(err) {
			gone++
			return gone >= u.timing.stableReads, nil
		}
		gone = 0
		return false, err
	})
	if err != nil {
		return fmt.Errorf("the group was deleted, but this could not be confirmed: %w", err)
	}
	return nil
}

// missing returns the elements of a that are not in b.
func missing(a, b []string) []string {
	return slices.DeleteFunc(slices.Clone(a), func(s string) bool { return slices.Contains(b, s) })
}
