package aerospike

import (
	"errors"
	"fmt"
	"time"

	"github.com/abhi022002/Coremesh/pkg/config"
	as "github.com/aerospike/aerospike-client-go/v8"
)

func New(cfg config.AerospikeConfig) (*as.Client, error) {
	policy := as.NewClientPolicy()
	policy.Timeout = 5 * time.Second

	client, err := as.NewClientWithPolicy(
		policy,
		cfg.Host,
		cfg.Port,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"connect to aerospike at %s:%d: %w",
			cfg.Host,
			cfg.Port,
			err,
		)
	}

	if !client.IsConnected() {
		client.Close()
		return nil, errors.New("aerospike client is not connected")
	}

	return client, nil
}
