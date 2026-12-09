package service

import (
	"context"

	coremeshv1 "github.com/abhi022002/Coremesh/proto/gen/coremesh/v1"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("VaultService", func() {

	var vaultService *VaultService

	BeforeEach(func() {
		vaultService = NewVaultService()
	})

	It("should create a vault", func() {
		resp, err := vaultService.CreateVault(
			context.Background(),
			&coremeshv1.CreateVaultRequest{
				Name: "test-vault",
			},
		)

		Expect(err).To(BeNil())
		Expect(resp).NotTo(BeNil())
		Expect(resp.VaultId).NotTo(BeEmpty())
	})

	It("should get a vault ID", func() {
		resp, err := vaultService.GetVault(
			context.Background(),
			&coremeshv1.GetVaultRequest{
				VaultId: "test-id",
			},
		)

		Expect(err).To(BeNil())
		Expect(resp.VaultId).To(Equal("test-id"))
	})

	It("should delete a vault ID", func() {
		resp, err := vaultService.DeleteVault(
			context.Background(),
			&coremeshv1.DeleteVaultRequest{
				VaultId: "test-id",
			},
		)

		Expect(err).To(BeNil())
		Expect(resp.VaultId).To(Equal("test-id"))
	})
})
