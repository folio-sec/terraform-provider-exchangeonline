# Terraform Provider Exchange Online

Manages Exchange Online settings that other providers, such as `hashicorp/azuread`, cannot change.

> [!WARNING]
> This provider uses the REST endpoint behind the Exchange Online PowerShell module (`adminapi/beta`).
> Microsoft does not document it for direct use, so it can change without notice.

| Name | Description |
|---|---|
| `exchangeonline_unified_group_settings` (resource) | Exchange Online settings of an existing Microsoft 365 group |
| `exchangeonline_unified_group` (data source) | Reads a Microsoft 365 group |

See [docs](docs/index.md) for the usage.

## Permissions

The service principal needs the application permission `Exchange.ManageAsApp` of Office 365 Exchange Online
and the Entra role Exchange Administrator. Only the public cloud is supported, and managed identities are not supported.

## Development

```sh
make build
make test
make generate # updates docs/
make testacc  # creates real groups, see below
```

The acceptance tests need `ENTRA_TENANT_ID`, `ENTRA_INITIAL_DOMAIN`, `ENTRA_CLIENT_ID` and `ENTRA_CLIENT_SECRET`
(or `ENTRA_USE_OIDC`). The service principal additionally needs the Microsoft Graph permission `Group.ReadWrite.All`.

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/downloads)
- [Go](https://golang.org/doc/install)

## Contribution

See also [CONTRIBUTING.md](CONTRIBUTING.md).

### DCO Sign-Off Methods

The sign-off is a simple line at the end of the explanation for the patch, which certifies that you wrote it or otherwise have the right to pass it on as an open-source patch.

The DCO requires a sign-off message in the following format appear on each commit in the pull request:

```txt
Signed-off-by: Sample Developer sample@example.com
```

The text can either be manually added to your commit body, or you can add either `-s` or `--signoff` to your usual `git` commit commands.

#### Auto sign-off

You can set up a `prepare-commit-msg` hook to automatically add the sign-off to every commit. This is optional but recommended.

Create `.git/hooks/prepare-commit-msg` with the following content and make it executable:

```sh
#!/bin/sh

name=$(git config user.name)
email=$(git config user.email)

if [ -z "${name}" ]; then
  echo "empty git config user.name"
  exit 1
fi

if [ -z "${email}" ]; then
  echo "empty git config user.email"
  exit 1
fi

git interpret-trailers --if-exists doNothing --trailer \
    "Signed-off-by: ${name} <${email}>" \
    --in-place "$1"
```

```sh
chmod +x .git/hooks/prepare-commit-msg
```
