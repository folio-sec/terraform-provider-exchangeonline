# AGENTS.md

Terraform provider for Exchange Online, built with terraform-plugin-framework.

## Commands

```sh
make check    # everything below, run it before every commit
make fmt
make lint
make generate # updates docs/, CI fails if it is outdated
make build
make test
```

Fix what the linter reports. Do not relax `.golangci.yml` and do not add `//nolint` to get a change through, unless the report is wrong. Then give the reason.

## Structure

- `sdk/exchange/command`: runs cmdlets over HTTP. Errors, retries and headers belong here.
- `sdk/exchange/services/<category>`: one manager per kind of object. The categories are those of the [Exchange PowerShell documentation](https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/).
- `sdk/graph`: what Exchange cannot do itself, such as creating groups. A thin wrapper around `go-azure-sdk/microsoft-graph`, which handles retries.
- `internal/provider`: provider configuration, credentials and the list of resources and data sources.
- `internal/services/<category>/<object>`: one package per object, with the same categories as the SDK. `users_and_groups/unified_group` is the reference for new ones:

| File | Content |
|---|---|
| `*resource.go`, `data_source.go` | Framework glue only |
| `schema.go` | Attributes shared by the resource and the data source |
| `model.go`, `convert.go` | Pure functions: plan to parameters, response to state, comparison |
| `updater.go` | Calls to the service, waiting and confirmation. Depends on a small interface, not on the SDK client |

- `internal/providerdata`: what the provider passes to them. A separate package, because `internal/provider` imports the services.
- `internal/poll`, `internal/validate`: helpers that are not specific to an object.
- `internal/testutil`: runs resources through Terraform against fake services.

## Adding a resource

1. Check what other providers such as azuread already manage. Cover what they cannot do, and split the resource if the object belongs to them.
2. Find out how the cmdlet behaves, see below. The documentation is often incomplete.
3. Add the manager to the SDK, then schema, model, updater, resource and data source. Register them in `internal/provider/provider.go`. DLP cmdlets use `NewComplianceClient`. It is not part of `providerdata.Data` yet, needs the initial domain of the tenant and does not support the Azure CLI.
4. Add `examples/`, including `import.sh`, `import-by-string-id.tf` and `import-by-identity.tf`.
5. Add the name to the subcategories in `templates/resources.md.tmpl` and `templates/data-sources.md.tmpl`, and run `make generate`.

### Questions to answer against a real tenant

`-Verbose` in the ExchangeOnlineManagement module shows the requests of a cmdlet.

- Does it work with app-only access?
- How long does a new object answer with 404 or 500? Does something reset values afterwards?
- Which other properties change when one is changed?
- In which form does a value come back (sizes, HTML, case, trimmed text)?
- What do null, an empty string and an omitted parameter do?
- Does a change outside of Exchange (Entra, Graph) overwrite it, and when does it appear there?

Name test objects with a recognizable prefix and delete them afterwards, including soft-deleted groups. Never commit tenant IDs, domains or credentials.

## Libraries

- Prefer the standard library, then an established third-party library. Write your own code only if neither fits, and give the reason in a comment.
- Never write security-related code yourself: authentication, token requests, cryptography, certificates, TLS, and the parsing or validation of tokens. Use `go-azure-sdk`, `golang.org/x/oauth2` and the standard library. If they lack something, ask before adding code or a dependency.
- Check the standard library of the Go version in `go.mod` with `go doc`, not from memory: it grows, for example `uuid` since Go 1.27. Then look at what is already in `go.mod`, such as `terraform-plugin-framework-validators` and `terraform-plugin-framework-timeouts`.
- Before adding a dependency, check that it is maintained, its license and its known vulnerabilities.

## Design decisions

**State and plan**

- Settings are Optional and Computed without defaults. What is not configured is not sent and not changed.
- After apply, keep planned values and fill only unknown ones from the response. Terraform rejects anything else; drift shows up in the next refresh.
- Plan unknown for values that Exchange may change as a side effect. If sending the current value prevents the side effect, send it instead.
- Keep the notation of the state if the remote or a newly configured value means the same (`1 GB` and `1024MB`).
- Reject values that Exchange would rewrite. They could never be confirmed.
- Destroying a settings resource changes nothing.

**Service behavior**

- After a change, read until the new values are visible. Name the missing ones in the timeout error.
- A 404 is temporary for a new object. For an existing one, remove it from the state only after several.
- Check that the returned object is the requested one. Exchange resolves an identity by ID, alias, name and address.
- Create groups through Graph, not with `New-UnifiedGroup`: those groups did not appear in Graph within 3 minutes.
- Graph returns old and new states in turn for about 15 seconds, including a 404 for a new group. Confirm a change with several equal reads in a row, see `groupTiming`.
- Save a new object to the state before anything else can fail.
- If azuread has the same setting, support it anyway and document `ignore_changes`.
- New groups: see `settleAlias` for the alias reset.

**SDK**

- Optional parameters are pointers with `omitempty`. A null is not "unchanged": `MaxSendSize: null` sets 0 bytes.
- Retries are done by `go-retryablehttp`, only the policy is our own: retry `Get-` and `Set-` on transient errors, everything else only on 429. A repeated `New-` could create a second object.
- Use `command.Invoke`, which fails if a result has more than one page. Only `UnifiedGroupManager` uses it so far. Change the other managers before a resource uses them, and return an `APIError` for a missing object, so that `command.IsNotFound` works.
- The tenant ID has to be a UUID, see `anchorMailbox`.

## Tests

- CI must not depend on a tenant. There are no acceptance tests. The SDK integration tests create and delete objects in a real tenant. They only run with `EXCHANGE_INTEGRATION_TEST=true` and are started manually, never by an agent unless it was asked to.
- Test pure functions and the updater directly, and the lifecycle through Terraform with `testutil.Factories` and a fake service (`fake_test.go`).
- The fake uses literal responses of the real service, never the code under test.
- Cover: drift, changes during apply, unknown values, 404 after creation, timeouts, warnings, import, a deleted object, and that only changed settings are sent.
- Write expected attribute and parameter names down in the test. Otherwise swapped fields are not detected.
- Break the code on purpose to see that a test fails.
- Pass waiting times in as values. Use short timeouts, so that a regression fails instead of hanging. Do not expect a number of calls within a period, a slow machine can need longer.

## Writing

- Documentation: short, only what users need. No introductions, no repetition of the schema.
- Comments: explain why, not what. For undocumented behavior, write down what was observed and when, and why an obvious alternative was not chosen. Do not present a guess as a fact.
- Everything in the repository is in English.

## Commits

- Commits need a DCO sign-off (`git commit -s`) that matches the author.
- Use conventional commit prefixes (`feat:`, `fix:`, `docs:`).
