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
		vaultService = NewVaultService(nil)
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
	It("should update a vault's display name, table and columns", func() {
		columns := []*coremeshv1.Column{
			{Name: "name", DataType: "string"},
			{Name: "age", DataType: "int32"},
			{Name: "email", DataType: "string"},
		}

		resp, err := vaultService.UpdateVault(
			context.Background(),
			&coremeshv1.UpdateVaultRequest{
				VaultId:     "vault-1",
				DisplayName: "Updated Vault",
				Table:       "students",
				Columns:     columns,
			},
		)

		Expect(err).NotTo(HaveOccurred())
		Expect(resp.GetVault().GetVaultId()).To(Equal("vault-1"))
		Expect(resp.GetVault().GetDisplayName()).To(Equal("Updated Vault"))
		Expect(resp.GetVault().GetTable()).To(Equal("students"))
		Expect(resp.GetVault().GetColumns()).To(Equal(columns))
	})

	It("should list all vaults", func() {
		resp, err := vaultService.ListVaults(
			context.Background(),
			&coremeshv1.ListVaultsRequest{},
		)

		Expect(err).NotTo(HaveOccurred())
		Expect(resp.GetVaults()).To(HaveLen(2))
	})
})
