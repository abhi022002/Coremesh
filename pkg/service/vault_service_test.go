package service

import (
	"context"
	"time"

	"github.com/abhi022002/Coremesh/pkg/db/entity"
	dbservice "github.com/abhi022002/Coremesh/pkg/db/service"
	"github.com/abhi022002/Coremesh/pkg/validation"
	coremeshv1 "github.com/abhi022002/Coremesh/proto/gen/coremesh/v1"
	aero "github.com/aerospike/aerospike-client-go/v8"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("VaultService", func() {
	var vaultService *VaultService

	BeforeEach(func() {
		db := dbservice.NewDBService(dbClient)

		vaultService = NewVaultService(
			db,
			validation.NewValidator(),
			namespace,
		)
	})

	It("should create and persist a vault", func() {
		resp, err := vaultService.CreateVault(
			context.Background(),
			&coremeshv1.CreateVaultRequest{
				Name:  "test-vault",
				Table: "students",
				Columns: []*coremeshv1.Column{
					{Name: "name", DataType: "string"},
					{Name: "age", DataType: "int"},
				},
			},
		)

		Expect(err).NotTo(HaveOccurred())
		Expect(resp).NotTo(BeNil())
		Expect(resp.GetVaultId()).NotTo(BeEmpty())

		key, keyErr := aero.NewKey(namespace, entity.VaultSetName, resp.GetVaultId())
		Expect(keyErr).NotTo(HaveOccurred())

		record, getErr := dbClient.Get(nil, key)
		Expect(getErr).NotTo(HaveOccurred())
		Expect(record).NotTo(BeNil())

		Expect(record.Bins[entity.VaultNameBin]).To(Equal("test-vault"))
		Expect(record.Bins[entity.VaultVersionBin]).To(Equal(1))
		Expect(record.Bins[entity.VaultCreateTimeBin]).NotTo(BeZero())

		DeferCleanup(func() {
			_, deleteErr := dbClient.Delete(nil, key)
			Expect(deleteErr).NotTo(HaveOccurred())
		})
	})

	It("should reject duplicate column names", func() {
		_, err := vaultService.CreateVault(
			context.Background(),
			&coremeshv1.CreateVaultRequest{
				Name:  "duplicate-test",
				Table: "students",
				Columns: []*coremeshv1.Column{
					{Name: "Email", DataType: "string"},
					{Name: "email", DataType: "string"},
				},
			},
		)

		Expect(err).To(HaveOccurred())
	})

	It("should get a vault ID", func() {
		resp, err := vaultService.GetVault(
			context.Background(),
			&coremeshv1.GetVaultRequest{VaultId: "test-id"},
		)

		Expect(err).NotTo(HaveOccurred())
		Expect(resp.GetVaultId()).To(Equal("test-id"))
	})

	It("should delete a vault ID", func() {
		resp, err := vaultService.DeleteVault(
			context.Background(),
			&coremeshv1.DeleteVaultRequest{VaultId: "test-id"},
		)

		Expect(err).NotTo(HaveOccurred())
		Expect(resp.GetVaultId()).To(Equal("test-id"))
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

	_ = time.Now
})
