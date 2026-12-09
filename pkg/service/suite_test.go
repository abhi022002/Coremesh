package service

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestVaultService(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "VaultService Suite")
}
