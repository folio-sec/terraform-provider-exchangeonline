package provider

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/stretchr/testify/require"
)

var subcategoryPattern = regexp.MustCompile(`(?m)^subcategory: "(.*)"$`)

// Every page needs a subcategory. The templates derive it from the type name,
// and leave it empty for a name that they do not know.
func TestDocs_subcategory(t *testing.T) {
	ctx := context.Background()
	p := New("test")()
	var pages []string
	for _, f := range p.Resources(ctx) {
		var m resource.MetadataResponse
		f().Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "exchangeonline"}, &m)
		pages = append(pages, filepath.Join("resources", strings.TrimPrefix(m.TypeName, "exchangeonline_")))
	}
	for _, f := range p.DataSources(ctx) {
		var m datasource.MetadataResponse
		f().Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "exchangeonline"}, &m)
		pages = append(pages, filepath.Join("data-sources", strings.TrimPrefix(m.TypeName, "exchangeonline_")))
	}
	require.NotEmpty(t, pages)
	files, err := filepath.Glob(filepath.Join("..", "..", "docs", "*", "*.md"))
	require.NoError(t, err)
	require.Len(t, files, len(pages), "a resource or data source is not registered in the provider, or its page is missing")

	for _, page := range pages {
		data, err := os.ReadFile(filepath.Join("..", "..", "docs", page+".md"))
		require.NoError(t, err, "run make generate")
		match := subcategoryPattern.FindSubmatch(data)
		require.NotNil(t, match, page)
		require.NotEmpty(t, string(match[1]), "%s: add the name to templates/*.md.tmpl and run make generate", page)
	}
}
