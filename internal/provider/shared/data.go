package shared

import "github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange"

type ProviderData struct {
	ExchangeOnlineClient *exchange.ExchangeOnlineClient
}
