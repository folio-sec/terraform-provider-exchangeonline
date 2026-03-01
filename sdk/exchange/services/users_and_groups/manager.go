package users_and_groups

import "github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/command"

type manager struct {
	commandClient *command.Client
}
