package table_test

import (
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault/table"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Table Bin", func() {
	Describe("ToAero and FromAero", func() {
		It("should preserve table ID and name", func() {
			original := table.NewBin("t_12345678", "students")

			aeroBin := original.ToAero("table")

			decoded, err := table.FromAero(aeroBin.Value)
			Expect(err).NotTo(HaveOccurred())
			Expect(decoded.ID()).To(Equal("t_12345678"))
			Expect(decoded.Name()).To(Equal("students"))
		})
	})

	Describe("FromAero", func() {
		It("should return nil for nil input", func() {
			decoded, err := table.FromAero(nil)

			Expect(err).NotTo(HaveOccurred())
			Expect(decoded).To(BeNil())
		})

		It("should return an error for an invalid input type", func() {
			decoded, err := table.FromAero("invalid")

			Expect(err).To(HaveOccurred())
			Expect(decoded).To(BeNil())
		})

		It("should return an error when table ID is missing", func() {
			decoded, err := table.FromAero(map[interface{}]interface{}{
				"name": "students",
			})

			Expect(err).To(HaveOccurred())
			Expect(decoded).To(BeNil())
		})

		It("should return an error when table name is missing", func() {
			decoded, err := table.FromAero(map[interface{}]interface{}{
				"id": "t_12345678",
			})

			Expect(err).To(HaveOccurred())
			Expect(decoded).To(BeNil())
		})
	})
})
