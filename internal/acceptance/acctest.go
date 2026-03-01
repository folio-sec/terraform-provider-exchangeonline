package acceptance

import (
	"github.com/folio-sec/terraform-provider-exchangeonline/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

const (
	ProviderConfig = `
provider "exchangeonline" {}`
)

var Provider, _ = provider.NewExchangeOnlineProvider("test", false)().(*provider.ExchangeOnlineProvider)
var TestAccProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"exchangeonline": providerserver.NewProtocol6WithError(Provider),
}
