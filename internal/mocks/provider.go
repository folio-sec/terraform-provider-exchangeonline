package mocks

import (
	"github.com/folio-sec/terraform-provider-exchangeonline/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

// TestUnitTestProtoV6ProviderFactories provides provider factories configured
// for unit testing. The provider is created with unitTestMode=true, which
// bypasses real authentication and uses http.DefaultClient (interceptable by httpmock).
var TestUnitTestProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"exchangeonline": providerserver.NewProtocol6WithError(provider.NewExchangeOnlineProvider("test", true)()),
}

// TestAccProtoV6ProviderFactories provides provider factories configured
// for acceptance testing with real API calls and credentials.
var TestAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"exchangeonline": providerserver.NewProtocol6WithError(provider.NewExchangeOnlineProvider("test", false)()),
}
