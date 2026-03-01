# CLAUDE.md

This is a Terraform provider for Microsoft Exchange Online, built with the [Terraform Plugin Framework](https://developer.hashicorp.com/terraform/plugin/framework).

## Project Structure

```
.
├── main.go                          # Entry point with go:generate directives
├── version                          # Version file (semver)
├── GNUmakefile                      # Build, test, lint, and generate commands
├── sdk/exchange/                    # Exchange Online SDK (HTTP client layer)
│   ├── exchange_client.go           # Main client (Exchange endpoint)
│   ├── compliance_client.go         # Compliance client (Security & Compliance endpoint)
│   ├── command/                     # HTTP command client with Azure auth
│   │   ├── client.go               # Base client (auth, base URL discovery)
│   │   ├── request.go              # HTTP request/response handling
│   │   ├── payload.go              # Generic RequestPayload[T] for cmdlets
│   │   └── client_option.go        # Client options
│   ├── endpoint/                    # Endpoint discovery and management
│   └── services/                    # Service managers per API domain
│       ├── users_and_groups/        # Distribution groups, members
│       ├── policyandcompliancedlp/  # DLP policies, rules, dictionaries
│       └── types/                   # Custom types (MultiFormatTime, etc.)
├── internal/
│   ├── provider/                    # Terraform provider configuration
│   │   ├── provider.go             # Schema, metadata, auth examples
│   │   ├── configure_clients.go    # Client initialization and auth
│   │   ├── model.go                # Provider config model
│   │   ├── resources.go            # Resource registration
│   │   ├── datasources.go          # Data source registration
│   │   ├── set_configuration.go    # Env var and config resolution
│   │   └── shared/                 # ProviderData, description helpers
│   ├── services/                    # Terraform resources by service domain
│   │   └── users_and_groups/
│   │       ├── distribution_group/
│   │       └── distribution_group_members/
│   ├── mocks/                       # Test mock infrastructure
│   └── acceptance/                  # Acceptance test helpers
├── templates/                       # tfplugindocs templates
├── examples/                        # Terraform example configurations
├── docs/                            # Generated documentation
└── tools/                           # Build tools (update-doc-subcategory)
```

## Resource File Convention

Each resource follows a strict modular pattern under `internal/services/{domain}/{resource_name}/`:

| File | Purpose |
|------|---------|
| `resource.go` | Schema definition, metadata, configure (implements `resource.Resource`, etc.) |
| `model.go` | Terraform state model struct with `tfsdk` tags |
| `crud.go` | Create/Read/Update/Delete lifecycle methods |
| `state.go` | `stateFromResponse()` - SDK response to Terraform model conversion |
| `construct.go` | `constructCreateParams()`/`constructUpdateParams()` - model to SDK params |
| `resource_test.go` | Unit tests (using httpmock) |
| `resource_acc_test.go` | Acceptance tests (real API calls) |
| `tests/mocks/responders.go` | Mock HTTP responders implementing `MockRegistrar` |
| `tests/responses/` | JSON fixture files for mock responses |
| `tests/terraform/unit/` | Terraform config fixtures for unit tests |
| `tests/terraform/acceptance/` | Terraform config fixtures for acceptance tests |

## SDK Service Convention

Each SDK service under `sdk/exchange/services/{domain}/`:

- `manager.go` - Manager type definition (wraps `commandClient`)
- `{entity}.go` - Entity CRUD methods (List, Read, Create, Update, Delete)
- `{entity}_test.go` - Unit tests for SDK methods

SDK methods use `RequestPayload[T]` with Exchange Online PowerShell cmdlet names (e.g., `New-DistributionGroup`, `Get-DistributionGroup`).

## Development Commands

```bash
make build           # Build the provider binary
make test            # Run unit tests with race detection
make testacc         # Run acceptance tests (requires TF_ACC=1 and credentials)
make lint            # Run golangci-lint
make lintfix         # Run golangci-lint with --fix
make fmt             # Format code
make generate        # Generate docs (terraform fmt + tfplugindocs)
make tidy            # go mod tidy
```

## Testing

### Unit Tests

Unit tests use `httpmock` to intercept HTTP calls. The mock system:
1. Each resource has `tests/mocks/responders.go` implementing `MockRegistrar`
2. Mocks are registered via `internal/mocks/registry.go` (`GlobalRegistry`)
3. Provider runs with `unitTestMode=true` to skip real authentication
4. Test fixtures in `tests/responses/` and `tests/terraform/unit/`

Run: `make test` or `go test ./internal/services/... -v -count=1`

### Acceptance Tests

Require real Exchange Online credentials:
- Environment variables: `ENTRA_INITIAL_DOMAIN`, `ENTRA_TENANT_ID`, `ENTRA_CLIENT_ID`
- Authentication via OIDC, client secret, or client certificate

Run: `make testacc`

### SDK Tests

SDK-level tests under `sdk/exchange/services/` test the API client layer independently.

Run: `go test ./sdk/... -v -count=1`

## Naming Conventions

- **Terraform resource type**: `exchangeonline_{resource_name}` (e.g., `exchangeonline_distribution_group`)
- **Go packages**: snake_case directory names matching resource names
- **Model structs**: `{resourceName}ResourceModel` (unexported, camelCase prefix)
- **SDK managers**: `{EntityName}Manager` (exported)
- **SDK parameters**: `{EntityName}Request{Operation}Parameters`
- **SDK responses**: `{EntityName}Response`
- **Test functions**: `TestUnit{Resource}Resource_{scenario}` / `TestAcc{Resource}Resource_{scenario}`

## Authentication

The provider supports 4 authentication methods:
1. **Client Secret** - Service principal with client credentials
2. **Client Certificate** - PKCS#12 certificate bundles
3. **OIDC** - OpenID Connect (GitHub Actions federated credentials)
4. **Azure CLI** - Existing Azure CLI session

Environment variable prefix: `ENTRA_` (e.g., `ENTRA_TENANT_ID`, `ENTRA_CLIENT_ID`)

## CI/CD

GitHub Actions workflows in `.github/workflows/`:
- `ci.yml` - Build, lint, unit tests, SDK integration tests, acceptance tests
- `action-lint.yml` - GitHub Actions workflow linting
- `labeler.yml` - Auto-labeling PRs by changed files

CI must pass: `go build`, `go fmt`, `golangci-lint run`, `go test ./...`

## Key Dependencies

- `github.com/hashicorp/terraform-plugin-framework` - Terraform Plugin Framework
- `github.com/hashicorp/terraform-plugin-testing` - Terraform testing framework
- `github.com/hashicorp/go-azure-sdk/sdk` - Azure SDK for authentication
- `github.com/jarcoal/httpmock` - HTTP mocking for unit tests
- `github.com/stretchr/testify` - Test assertions
- `github.com/hashicorp/terraform-plugin-docs` - Documentation generation

## Important Notes

- The SDK communicates with Exchange Online via PowerShell cmdlet-based REST API (not Microsoft Graph)
- Use `terraform-plugin-framework` (not the older `terraform-plugin-sdk/v2`) - enforced by `depguard` linter rule
- All sensitive provider attributes must be marked with `Sensitive: true` in schema
- The `.env` file contains credentials and must NEVER be committed
