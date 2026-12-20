package setup_test

import (
	"testing"

	"github.com/larsartmann/cqrs-htmx/setup/v4"
)

// mustNewBundle builds a bundle the way a consumer does and closes it when
// the test ends.
func mustNewBundle(t *testing.T, cfg setup.Config) *setup.Bundle {
	t.Helper()

	bundle, err := setup.New(cfg)
	if err != nil {
		t.Fatalf("setup.New: %v", err)
	}
	t.Cleanup(func() { _ = bundle.Close() })

	return bundle
}
