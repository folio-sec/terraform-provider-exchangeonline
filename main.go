package main

//go:generate terraform fmt -recursive ./examples/
//go:generate go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs generate --provider-name exchangeonline

import (
	"context"
	_ "embed"
	"flag"
	"log"

	"github.com/folio-sec/terraform-provider-exchangeonline/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	//go:embed version
	version string
)

func main() {
	var debug bool

	flag.BoolVar(&debug, "debug", false, "set to true to run the provider with support for debuggers like delve")
	flag.Parse()

	ctx := context.Background()

	tflog.Info(ctx, "Starting Exchange Online provider", map[string]any{
		"version": version,
	})

	opts := providerserver.ServeOpts{
		Address: "registry.terraform.io/folio-sec/exchangeonline",
		Debug:   debug,
	}

	err := providerserver.Serve(ctx, provider.NewExchangeOnlineProvider(version, false), opts)
	if err != nil {
		log.Fatal(err.Error())
	}
}
