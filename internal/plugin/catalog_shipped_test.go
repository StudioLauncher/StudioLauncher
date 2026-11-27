package plugin_test

import (
	"testing"

	"github.com/StudioLauncher/StudioLauncher/catalog"
	"github.com/StudioLauncher/StudioLauncher/internal/plugin"
)

// TestShippedCatalog ensures that the catalog embedded into the binary is
// well-formed and that no entry is silently dropped by Parse.
func TestShippedCatalog(t *testing.T) {
	c, err := plugin.Parse(catalog.Embedded)
	if err != nil {
		t.Fatal(err)
	}
	for _, err := range c.Validate() {
		t.Error(err)
	}
}
