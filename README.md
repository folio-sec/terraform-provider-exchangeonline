# Terraform Provider Exchange Online

Manages Exchange Online resources.

> [!WARNING]
> This provider uses the undocumented REST API behind the Exchange Online PowerShell module. It can change without notice.

| Name | Description |
|---|---|
| `exchangeonline_unified_group` (resource) | Microsoft 365 group with its owners and members |
| `exchangeonline_unified_group_settings` (resource) | Exchange Online settings of an existing Microsoft 365 group |
| `exchangeonline_unified_group` (data source) | Reads a Microsoft 365 group |

See [docs](docs/index.md) for authentication and usage.

## Development

```sh
make check # format, lint, generate docs/, build and test
```

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/downloads)
- [Go](https://golang.org/doc/install)

## Contribution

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
