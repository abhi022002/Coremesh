package service_test

import (
	"os"
	"strconv"
	"testing"

	aero "github.com/aerospike/aerospike-client-go/v8"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var (
	dbClient  *aero.Client
	namespace string
)

func TestDBService(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "DB Service Suite")
}

var _ = BeforeSuite(func() {
	host := os.Getenv("COREMESH_AEROSPIKE_HOST")
	if host == "" {
		host = "localhost"
	}

	port := 3000
	if value := os.Getenv("COREMESH_AEROSPIKE_PORT"); value != "" {
		var err error
		port, err = strconv.Atoi(value)
		Expect(err).NotTo(HaveOccurred())
	}

	namespace = "coremesh"

	var err error
	dbClient, err = aero.NewClient(host, port)
	Expect(err).NotTo(HaveOccurred())
	Expect(dbClient.IsConnected()).To(BeTrue())
})

var _ = AfterSuite(func() {
	if dbClient != nil {
		dbClient.Close()
	}
})
