package columns_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/abhi022002/Coremesh/pkg/db/entity/vault/columns"
)

var _ = Describe("Columns Bin", func() {
	It("converts columns to Aerospike and back", func() {
		original := columns.NewBin([]columns.Column{
			{ID: "c_12345678", Name: "name", DataType: "string"},
			{ID: "c_87654321", Name: "age", DataType: "int"},
		})

		aeroBin := original.ToAero("columns")
		result, err := columns.FromAero(aeroBin.Value)

		Expect(err).NotTo(HaveOccurred())
		Expect(result).NotTo(BeNil())
		Expect(result.Columns()).To(Equal(original.Columns()))
	})

	It("returns nil for nil input", func() {
		result, err := columns.FromAero(nil)

		Expect(err).NotTo(HaveOccurred())
		Expect(result).To(BeNil())
	})

	It("rejects an invalid input type", func() {
		_, err := columns.FromAero("invalid")

		Expect(err).To(HaveOccurred())
	})

	It("rejects a column with missing ID", func() {
		_, err := columns.FromAero([]interface{}{
			map[interface{}]interface{}{
				"name":      "name",
				"data_type": "string",
			},
		})

		Expect(err).To(HaveOccurred())
	})

	It("rejects a column with missing name", func() {
		_, err := columns.FromAero([]interface{}{
			map[interface{}]interface{}{
				"id":        "c_12345678",
				"data_type": "string",
			},
		})

		Expect(err).To(HaveOccurred())
	})

	It("rejects a column with missing data type", func() {
		_, err := columns.FromAero([]interface{}{
			map[interface{}]interface{}{
				"id":   "c_12345678",
				"name": "name",
			},
		})

		Expect(err).To(HaveOccurred())
	})
})
