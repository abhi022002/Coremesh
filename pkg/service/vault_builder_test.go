package service

import (
	"regexp"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	coremeshv1 "github.com/abhi022002/Coremesh/proto/gen/coremesh/v1"
)

var _ = Describe("Vault Builder", func() {
	It("builds a vault with the correct fields", func() {
		before := time.Now().UnixNano()

		req := &coremeshv1.CreateVaultRequest{
			Name:  "customers",
			Table: "students",
			Columns: []*coremeshv1.Column{
				{Name: "name", DataType: "string"},
				{Name: "age", DataType: "int"},
				{Name: "email", DataType: "string"},
			},
		}

		result, err := buildVault("coremesh", req)
		after := time.Now().UnixNano()

		Expect(err).NotTo(HaveOccurred())
		Expect(result).NotTo(BeNil())

		Expect(result.Namespace()).To(Equal("coremesh"))
		Expect(result.VaultID()).NotTo(BeEmpty())
		Expect(result.Name()).To(Equal("customers"))
		Expect(result.Version()).To(Equal(1))
		Expect(result.CreateTime()).To(BeNumerically(">=", before))
		Expect(result.CreateTime()).To(BeNumerically("<=", after))

		Expect(result.TableBin()).NotTo(BeNil())
		Expect(result.TableBin().Name()).To(Equal("students"))
		Expect(regexp.MustCompile(`^t_[a-z0-9]{8}$`).MatchString(result.TableBin().ID())).To(BeTrue())

		builtColumns := result.ColumnsBin().Columns()
		Expect(builtColumns).To(HaveLen(3))

		usedIDs := make(map[string]bool)

		for i, col := range builtColumns {
			Expect(col.Name).To(Equal(req.Columns[i].Name))
			Expect(col.DataType).To(Equal(req.Columns[i].DataType))
			Expect(regexp.MustCompile(`^c_[a-z0-9]{8}$`).MatchString(col.ID)).To(BeTrue())
			Expect(usedIDs).NotTo(HaveKey(col.ID))
			usedIDs[col.ID] = true
		}
	})

	It("builds a vault with no columns when the request has none", func() {
		req := &coremeshv1.CreateVaultRequest{
			Name:  "customers",
			Table: "students",
		}

		result, err := buildVault("coremesh", req)

		Expect(err).NotTo(HaveOccurred())
		Expect(result).NotTo(BeNil())
		Expect(result.ColumnsBin().Columns()).To(BeEmpty())
	})
})
