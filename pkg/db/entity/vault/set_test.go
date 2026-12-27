package vault_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	aero "github.com/aerospike/aerospike-client-go/v8"

	"github.com/abhi022002/Coremesh/pkg/db/entity"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault/columns"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault/table"
)

var _ = Describe("Vault Set", func() {
	var set *vault.Set

	BeforeEach(func() {
		set = vault.NewSet(&vault.SetOptions{
			Namespace:  "coremesh",
			VaultID:    "vault-123",
			Name:       "customers",
			Version:    1,
			CreateTime: 123456789,
			TableBin:   table.NewBin("t_12345678", "students"),
			ColumnsBin: columns.NewBin([]columns.Column{
				{ID: "c_12345678", Name: "name", DataType: "string"},
				{ID: "c_87654321", Name: "age", DataType: "int"},
			}),
		})
	})

	It("converts a vault to Aerospike and back", func() {
		key, keyErr := aero.NewKey("coremesh", entity.VaultSetName, "vault-123")
		Expect(keyErr).NotTo(HaveOccurred())

		bins := make(map[string]interface{})

		for _, bin := range set.ToAero() {
			bins[bin.Name] = bin.Value.GetObject()
		}

		bins[entity.VaultCreateTimeBin] = int(123456789)

		record := &aero.Record{
			Key:  key,
			Bins: bins,
		}

		result, decodeErr := vault.FromAero(record)

		Expect(decodeErr).NotTo(HaveOccurred())
		Expect(result).NotTo(BeNil())

		Expect(result.Namespace()).To(Equal("coremesh"))
		Expect(result.VaultID()).To(Equal("vault-123"))
		Expect(result.Name()).To(Equal("customers"))
		Expect(result.Version()).To(Equal(1))
		Expect(result.CreateTime()).To(Equal(int64(123456789)))

		Expect(result.TableBin().ID()).To(Equal("t_12345678"))
		Expect(result.TableBin().Name()).To(Equal("students"))
		Expect(result.ColumnsBin().Columns()).To(Equal(set.ColumnsBin().Columns()))
	})

	It("rejects a nil record", func() {
		_, err := vault.FromAero(nil)
		Expect(err).To(HaveOccurred())
	})

	It("rejects a record with a nil key", func() {
		record := &aero.Record{
			Bins: map[string]interface{}{},
		}

		_, err := vault.FromAero(record)
		Expect(err).To(HaveOccurred())
	})

	It("rejects an empty vault ID when creating an Aerospike key", func() {
		emptyIDSet := vault.NewSet(&vault.SetOptions{
			Namespace: "coremesh",
			VaultID:   "",
		})

		key, err := emptyIDSet.AeroKey()

		Expect(err).To(HaveOccurred())
		Expect(key).To(BeNil())
	})

	It("creates an Aerospike key with the correct namespace, set and ID", func() {
		key, err := set.AeroKey()

		Expect(err).NotTo(HaveOccurred())
		Expect(key.Namespace()).To(Equal("coremesh"))
		Expect(key.SetName()).To(Equal(entity.VaultSetName))
		Expect(key.Value().GetObject()).To(Equal("vault-123"))
	})
})
