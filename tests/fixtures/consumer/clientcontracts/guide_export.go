package clientcontracts

import (
	"context"

	"github.com/alexchangmy/anvil/cli"
	"github.com/alexchangmy/anvil/contract/manifest"
	"github.com/alexchangmy/anvil/i18n"
	"github.com/alexchangmy/anvil/openapi"
	"github.com/alexchangmy/anvil/typescript"
)

// doc-example:begin export-contracts
func ExportClient(ctx context.Context, source *manifest.Manifest, dir string) (typescript.Report, error) {
	return typescript.Generate(ctx, source, typescript.Options{
		Dir:     dir,
		OpenAPI: openapi.Options{Title: "Consumer", APIVersion: "1"},
	})
}

// doc-example:end export-contracts

// doc-example:begin export-command
func ClientExportCommand(sources typescript.Sources) (cli.Declaration, error) {
	return typescript.ExportCommand("contracts:export",
		openapi.Options{Title: "Consumer", APIVersion: "1"}, sources)
}

// doc-example:end export-command

// doc-example:begin type-json-schema
func PayloadJSONSchema(ctx context.Context, catalog *i18n.Catalog) ([]byte, error) {
	schema, err := PayloadJSON().Description()
	if err != nil {
		return nil, err
	}
	return openapi.JSONSchema(ctx, schema, catalog)
}

// doc-example:end type-json-schema
