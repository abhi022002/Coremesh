package service_test

import (
	"context"
	"time"

	"github.com/google/uuid"

	cerrors "github.com/abhi022002/Coremesh/internal/errors"
	"github.com/abhi022002/Coremesh/pkg/db/entity"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault/columns"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault/table"
	dbservice "github.com/abhi022002/Coremesh/pkg/db/service"

	aero "github.com/aerospike/aerospike-client-go/v8"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("DBService CreateVault", func() {
	It("creates and persists a vault", func() {
		vaultID := uuid.NewString()
		createTime := time.Now().UnixNano()

		v := vault.NewSet(&vault.SetOptions{
			Namespace:  namespace,
			VaultID:    vaultID,
			Name:       "customers",
			Version:    1,
			CreateTime: createTime,
			TableBin:   table.NewBin("t_12345678", "students"),
			ColumnsBin: columns.NewBin([]columns.Column{
				{
					ID:       "c_12345678",
					Name:     "email",
					DataType: "string",
				},
			}),
		})

		db := dbservice.NewDBService(dbClient)
		Expect(db.CreateVault(context.Background(), v)).To(Succeed())

		key, err := aero.NewKey(namespace, entity.VaultSetName, vaultID)
		Expect(err).NotTo(HaveOccurred())

		DeferCleanup(func() {
			_, deleteErr := dbClient.Delete(nil, key)
			Expect(deleteErr).NotTo(HaveOccurred())
		})

		record, err := dbClient.Get(nil, key)
		Expect(err).NotTo(HaveOccurred())
		Expect(record).NotTo(BeNil())

		decoded, decodeErr := vault.FromAero(record)
		Expect(decodeErr).NotTo(HaveOccurred())

		// Vault bins
		Expect(decoded.VaultID()).To(Equal(vaultID))
		Expect(decoded.Name()).To(Equal("customers"))
		Expect(decoded.Version()).To(Equal(1))
		Expect(decoded.CreateTime()).To(Equal(createTime))

		// Table bin
		Expect(decoded.TableBin()).NotTo(BeNil())
		Expect(decoded.TableBin().ID()).To(Equal("t_12345678"))
		Expect(decoded.TableBin().Name()).To(Equal("students"))

		// Columns bin
		Expect(decoded.ColumnsBin()).NotTo(BeNil())
		Expect(decoded.ColumnsBin().Columns()).To(Equal([]columns.Column{
			{
				ID:       "c_12345678",
				Name:     "email",
				DataType: "string",
			},
		}))
	})

	It("returns ErrVaultExists when vault ID already exists", func() {
		vaultID := uuid.NewString()

		v := vault.NewSet(&vault.SetOptions{
			Namespace:  namespace,
			VaultID:    vaultID,
			Name:       "customers",
			Version:    1,
			CreateTime: time.Now().UnixNano(),
			TableBin:   table.NewBin("t_12345678", "students"),
			ColumnsBin: columns.NewBin([]columns.Column{
				{
					ID:       "c_12345678",
					Name:     "email",
					DataType: "string",
				},
			}),
		})

		db := dbservice.NewDBService(dbClient)
		Expect(db.CreateVault(context.Background(), v)).To(Succeed())

		key, err := aero.NewKey(namespace, entity.VaultSetName, vaultID)
		Expect(err).NotTo(HaveOccurred())

		DeferCleanup(func() {
			_, deleteErr := dbClient.Delete(nil, key)
			Expect(deleteErr).NotTo(HaveOccurred())
		})

		createErr := db.CreateVault(context.Background(), v)
		Expect(createErr).To(MatchError(cerrors.ErrVaultExists))
	})
})
