// Package graph manages what Exchange Online cannot: groups created with
// New-UnifiedGroup did not appear in Microsoft Graph within 3 minutes.
package graph

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/hashicorp/go-azure-sdk/microsoft-graph/common-types/stable"
	"github.com/hashicorp/go-azure-sdk/microsoft-graph/groups/stable/group"
	"github.com/hashicorp/go-azure-sdk/microsoft-graph/groups/stable/member"
	"github.com/hashicorp/go-azure-sdk/microsoft-graph/groups/stable/owner"
	"github.com/hashicorp/go-azure-sdk/sdk/auth"
	"github.com/hashicorp/go-azure-sdk/sdk/environments"
	"github.com/hashicorp/go-azure-sdk/sdk/nullable"
	"github.com/hashicorp/go-azure-sdk/sdk/odata"
	"golang.org/x/oauth2"
)

// MaxReferencesOnCreate is the number of owners and members that a request to create a group can contain.
// See: https://learn.microsoft.com/en-us/graph/api/group-post-groups
const MaxReferencesOnCreate = 20

// pageSize is the largest page that Graph supports for owners and members.
const pageSize = int64(999)

// requestTimeout is only used if the context has no deadline, because the library requires one.
const requestTimeout = 5 * time.Minute

var groupProperties = []string{"id", "displayName", "description", "mailNickname", "mail", "visibility", "groupTypes"}

type Group struct {
	ID           string
	DisplayName  string
	Description  string
	MailNickname string
	Mail         string
	Visibility   string
	// Unified is false for security groups and distribution groups.
	Unified bool
}

type GroupCreateParameters struct {
	DisplayName  string
	MailNickname string
	Description  string
	// Visibility is chosen by Entra if it is empty.
	Visibility string
	Owners     []string
	Members    []string
}

// GroupUpdateParameters contains the properties to change. An empty description removes it.
type GroupUpdateParameters struct {
	DisplayName  *string
	MailNickname *string
	Description  *string
	Visibility   *string
}

// errNotRepeated stops the library. It is not returned to the caller.
var errNotRepeated = errors.New("the request must not be repeated")

type GroupManager struct {
	groups  *group.GroupClient
	owners  *owner.OwnerClient
	members *member.MemberClient
	baseURL string
}

// NewGroupManager does not request a token before the first call, so that the
// permissions for Graph are only needed if it is used.
func NewGroupManager(credentials auth.Credentials) (*GroupManager, error) {
	api := environments.AzurePublic().MicrosoftGraph
	return newGroupManager(api, &lazyAuthorizer{create: sync.OnceValues(func() (auth.Authorizer, error) {
		// Not the context of the first request: the authorizer is used longer.
		return auth.NewAuthorizerFromCredentials(context.Background(), credentials, api)
	})}, nil)
}

// NewGroupManagerForTest sends all requests to transport, with a fixed token.
func NewGroupManagerForTest(transport http.RoundTripper) (*GroupManager, error) {
	return newGroupManager(environments.AzurePublic().MicrosoftGraph, &lazyAuthorizer{create: func() (auth.Authorizer, error) {
		return staticAuthorizer{}, nil
	}}, transport)
}

func newGroupManager(api environments.Api, authorizer auth.Authorizer, transport http.RoundTripper) (*GroupManager, error) {
	endpoint, ok := api.Endpoint()
	if !ok {
		return nil, errors.New("the environment has no endpoint for Microsoft Graph")
	}
	groups, err := group.NewGroupClientWithBaseURI(api)
	if err != nil {
		return nil, fmt.Errorf("group.NewGroupClientWithBaseURI(): %w", err)
	}
	owners, err := owner.NewOwnerClientWithBaseURI(api)
	if err != nil {
		return nil, fmt.Errorf("owner.NewOwnerClientWithBaseURI(): %w", err)
	}
	members, err := member.NewMemberClientWithBaseURI(api)
	if err != nil {
		return nil, fmt.Errorf("member.NewMemberClientWithBaseURI(): %w", err)
	}
	groups.Client.Authorizer, owners.Client.Authorizer, members.Client.Authorizer = authorizer, authorizer, authorizer
	groups.Client.Transport, owners.Client.Transport, members.Client.Transport = transport, transport, transport
	return &GroupManager{groups: groups, owners: owners, members: members, baseURL: *endpoint + "/v1.0/directoryObjects/"}, nil
}

// Create creates a Microsoft 365 group.
func (m *GroupManager) Create(ctx context.Context, p GroupCreateParameters) (*Group, error) {
	ctx, cancel := withDeadline(ctx)
	defer cancel()

	input := stable.Group{
		DisplayName:     nullable.Value(p.DisplayName),
		MailNickname:    nullable.Value(p.MailNickname),
		MailEnabled:     nullable.Value(true),
		SecurityEnabled: nullable.Value(false),
		GroupTypes:      &[]string{"Unified"},
		Description:     nullable.NoZero(p.Description),
		Visibility:      nullable.NoZero(p.Visibility),
	}
	if p.Description == "" {
		input.Description = nil // Graph rejects an empty description
	}
	if p.Visibility == "" {
		input.Visibility = nil
	}
	if len(p.Owners) > 0 {
		input.Owners_ODataBind = m.references(p.Owners)
	}
	if len(p.Members) > 0 {
		input.Members_ODataBind = m.references(p.Members)
	}

	response, err := m.groups.CreateGroup(ctx, input, group.CreateGroupOperationOptions{
		// The library repeats a request after a server error. The group can exist
		// nevertheless, and then the repeated request fails because of the mail nickname.
		RetryFunc: func(r *http.Response, _ *odata.OData) (bool, error) {
			if r != nil && r.StatusCode >= http.StatusInternalServerError {
				return false, errNotRepeated
			}
			return false, nil
		},
	})
	if err != nil {
		// Without a response, the connection failed and the result is unknown as well.
		if r := response.HttpResponse; r == nil || r.StatusCode >= http.StatusInternalServerError {
			err = fmt.Errorf("%w. The group may have been created nevertheless", err)
		}
		return nil, newError("create the group", response.HttpResponse, err)
	}
	return convert(response.Model)
}

func (m *GroupManager) Get(ctx context.Context, id string) (*Group, error) {
	ctx, cancel := withDeadline(ctx)
	defer cancel()
	response, err := m.groups.GetGroup(ctx, stable.NewGroupID(id), group.GetGroupOperationOptions{Select: &groupProperties})
	if err != nil {
		return nil, newError("get the group", response.HttpResponse, err)
	}
	return convert(response.Model)
}

func (m *GroupManager) Update(ctx context.Context, id string, p GroupUpdateParameters) error {
	ctx, cancel := withDeadline(ctx)
	defer cancel()
	var input stable.Group
	if p.DisplayName != nil {
		input.DisplayName = nullable.Value(*p.DisplayName)
	}
	if p.MailNickname != nil {
		input.MailNickname = nullable.Value(*p.MailNickname)
	}
	if p.Description != nil {
		input.Description = nullable.NoZero(*p.Description) // null removes it, an empty string is rejected
	}
	if p.Visibility != nil {
		input.Visibility = nullable.Value(*p.Visibility)
	}
	response, err := m.groups.UpdateGroup(ctx, stable.NewGroupID(id), input, group.DefaultUpdateGroupOperationOptions())
	if err != nil {
		return newError("update the group", response.HttpResponse, err)
	}
	return nil
}

// Delete moves the group to the deleted groups, from which it can be restored for 30 days.
func (m *GroupManager) Delete(ctx context.Context, id string) error {
	ctx, cancel := withDeadline(ctx)
	defer cancel()
	response, err := m.groups.DeleteGroup(ctx, stable.NewGroupID(id), group.DefaultDeleteGroupOperationOptions())
	if err != nil {
		return newError("delete the group", response.HttpResponse, err)
	}
	return nil
}

func (m *GroupManager) ListOwners(ctx context.Context, id string) ([]string, error) {
	ctx, cancel := withDeadline(ctx)
	defer cancel()
	size := pageSize
	response, err := m.owners.ListOwners(ctx, stable.NewGroupID(id), owner.ListOwnersOperationOptions{Select: &[]string{"id"}, Top: &size})
	if err != nil {
		return nil, newError("list the owners", response.HttpResponse, err)
	}
	return ids(response.Model)
}

func (m *GroupManager) ListMembers(ctx context.Context, id string) ([]string, error) {
	ctx, cancel := withDeadline(ctx)
	defer cancel()
	size := pageSize
	response, err := m.members.ListMembers(ctx, stable.NewGroupID(id), member.ListMembersOperationOptions{Select: &[]string{"id"}, Top: &size})
	if err != nil {
		return nil, newError("list the members", response.HttpResponse, err)
	}
	return ids(response.Model)
}

func (m *GroupManager) AddOwner(ctx context.Context, id, objectID string) error {
	ctx, cancel := withDeadline(ctx)
	defer cancel()
	response, err := m.owners.AddOwnerRef(ctx, stable.NewGroupID(id), m.reference(objectID), owner.DefaultAddOwnerRefOperationOptions())
	return referenceError("add the owner "+objectID, response.HttpResponse, err)
}

func (m *GroupManager) AddMember(ctx context.Context, id, objectID string) error {
	ctx, cancel := withDeadline(ctx)
	defer cancel()
	response, err := m.members.AddMemberRef(ctx, stable.NewGroupID(id), m.reference(objectID), member.DefaultAddMemberRefOperationOptions())
	return referenceError("add the member "+objectID, response.HttpResponse, err)
}

func (m *GroupManager) RemoveOwner(ctx context.Context, id, objectID string) error {
	ctx, cancel := withDeadline(ctx)
	defer cancel()
	response, err := m.owners.RemoveOwnerRef(ctx, stable.NewGroupIdOwnerID(id, objectID), owner.DefaultRemoveOwnerRefOperationOptions())
	return referenceError("remove the owner "+objectID, response.HttpResponse, err)
}

func (m *GroupManager) RemoveMember(ctx context.Context, id, objectID string) error {
	ctx, cancel := withDeadline(ctx)
	defer cancel()
	response, err := m.members.RemoveMemberRef(ctx, stable.NewGroupIdMemberID(id, objectID), member.DefaultRemoveMemberRefOperationOptions())
	return referenceError("remove the member "+objectID, response.HttpResponse, err)
}

func (m *GroupManager) reference(objectID string) stable.ReferenceCreate {
	url := m.baseURL + objectID
	return stable.ReferenceCreate{ODataId: &url}
}

func (m *GroupManager) references(objectIDs []string) *[]string {
	urls := make([]string, 0, len(objectIDs))
	for _, id := range objectIDs {
		urls = append(urls, m.baseURL+id)
	}
	return &urls
}

// Error is returned when Graph answers with an HTTP error status.
type Error struct {
	StatusCode int
	operation  string
	err        error
}

func (e *Error) Error() string { return "failed to " + e.operation + ": " + e.err.Error() }
func (e *Error) Unwrap() error { return e.err }

// IsNotFound reports whether the group or a referenced object does not exist.
// Shortly after the creation of a group, this is also the answer if it exists.
func IsNotFound(err error) bool {
	var graphErr *Error
	return errors.As(err, &graphErr) && graphErr.StatusCode == http.StatusNotFound
}

// IsLastOwner reports whether an owner was not removed because the group would
// have none. Graph has no separate error code for it.
func IsLastOwner(err error) bool {
	var graphErr *Error
	return errors.As(err, &graphErr) && graphErr.StatusCode == http.StatusBadRequest &&
		strings.Contains(err.Error(), "must have at least one owner")
}

func newError(operation string, response *http.Response, err error) error {
	result := &Error{operation: operation, err: err}
	if response != nil {
		result.StatusCode = response.StatusCode
	}
	return result
}

// referenceError ignores that the object was already added or removed. Graph has no
// separate error code for it, so that only the message distinguishes it.
//
// The answer for a removed object is a 404, or this error from a server that did
// not know the removal yet.
func referenceError(operation string, response *http.Response, err error) error {
	if err == nil {
		return nil
	}
	if response != nil && response.StatusCode == http.StatusBadRequest &&
		(strings.Contains(err.Error(), "added object references already exist") || strings.Contains(err.Error(), "removed object references do not exist")) {
		return nil
	}
	return newError(operation, response, err)
}

func convert(g *stable.Group) (*Group, error) {
	if g == nil || g.Id == nil || *g.Id == "" {
		return nil, errors.New("the response contains a group without an ID")
	}
	return &Group{
		ID:           *g.Id,
		DisplayName:  g.DisplayName.GetOrZero(),
		Description:  g.Description.GetOrZero(),
		MailNickname: g.MailNickname.GetOrZero(),
		Mail:         g.Mail.GetOrZero(),
		Visibility:   g.Visibility.GetOrZero(),
		Unified:      g.GroupTypes != nil && slices.Contains(*g.GroupTypes, "Unified"),
	}, nil
}

func ids(objects *[]stable.DirectoryObject) ([]string, error) {
	result := []string{}
	if objects == nil {
		return result, nil
	}
	for _, object := range *objects {
		id := object.DirectoryObject().Id
		if id == nil {
			return nil, errors.New("the response contains an object without an ID")
		}
		result = append(result, *id)
	}
	return result, nil
}

func withDeadline(ctx context.Context) (context.Context, context.CancelFunc) {
	if _, ok := ctx.Deadline(); ok {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, requestTimeout)
}

type lazyAuthorizer struct {
	create func() (auth.Authorizer, error)
}

func (a *lazyAuthorizer) Token(ctx context.Context, request *http.Request) (*oauth2.Token, error) {
	authorizer, err := a.create()
	if err != nil {
		return nil, err
	}
	token, err := authorizer.Token(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("unable to get a token for Microsoft Graph: %w", err)
	}
	return token, nil
}

func (a *lazyAuthorizer) AuxiliaryTokens(ctx context.Context, request *http.Request) ([]*oauth2.Token, error) {
	authorizer, err := a.create()
	if err != nil {
		return nil, err
	}
	tokens, err := authorizer.AuxiliaryTokens(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("unable to get auxiliary tokens for Microsoft Graph: %w", err)
	}
	return tokens, nil
}

type staticAuthorizer struct{}

func (staticAuthorizer) Token(context.Context, *http.Request) (*oauth2.Token, error) {
	return &oauth2.Token{AccessToken: "test-token"}, nil
}

func (staticAuthorizer) AuxiliaryTokens(context.Context, *http.Request) ([]*oauth2.Token, error) {
	return nil, nil
}
