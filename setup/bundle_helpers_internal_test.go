package setup

import "testing"

// mustNewBundle builds a bundle and closes it when the test ends.
func mustNewBundle(t *testing.T, cfg Config) *Bundle {
	t.Helper()

	bundle, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = bundle.Close() })

	return bundle
}
