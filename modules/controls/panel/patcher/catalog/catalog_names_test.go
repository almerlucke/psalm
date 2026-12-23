package catalog

import (
	"slices"
	"testing"

	"github.com/almerlucke/psalm/modules/patchbay/kinds"
)

// the catalog wraps and places kinds of the patchbay by their names: they have to be there
func TestCatalogKnowsTheKinds(t *testing.T) {
	var names []string
	for _, k := range kinds.Kinds(kinds.Config{}) {
		names = append(names, k.Name)
	}
	for _, want := range []string{"dx", "audiolooper", "shaper", "keyboard"} {
		if !slices.Contains(names, want) {
			t.Errorf("kinds has no %q: the catalog would not wrap or place it", want)
		}
	}
}
