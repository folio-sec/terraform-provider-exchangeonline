package shared

// WithSubcategory prepends a subcategory to a resource or data source description.
// The doc template (templates/resources.md.tmpl) parses the " --- " separator to
// extract the subcategory for documentation frontmatter.
func WithSubcategory(subcategory, description string) string {
	return subcategory + " --- " + description
}
