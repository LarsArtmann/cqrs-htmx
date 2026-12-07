package setup_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// TestSetupSuite is the module's one BDD suite bootstrap. The older tests in
// this package stay plain go test; new behavior specs land here as Ginkgo
// blocks, so a spec never competes with an existing test for one behavior.
func TestSetupSuite(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Setup Suite")
}
