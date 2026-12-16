package service

import (
	"context"
	"fmt"

	aero "github.com/aerospike/aerospike-client-go/v8"
	"github.com/aerospike/aerospike-client-go/v8/types"

	cerrors "github.com/abhi022002/Coremesh/internal/errors"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault"
)

func (db *DBServiceImpl) CreateVault(ctx context.Context, s *vault.Set) error {
	key, err := s.AeroKey()
	if err != nil {
		return fmt.Errorf("vault key: %w", err)
	}

	policy := aero.NewWritePolicy(0, 0)
	policy.RecordExistsAction = aero.CREATE_ONLY
	policy.SendKey = true

	if err := db.client.PutBins(policy, key, s.ToAero()...); err != nil {
		if err.Matches(types.KEY_EXISTS_ERROR) {
			return cerrors.ErrVaultExists
		}

		return fmt.Errorf("create vault %s: %w", s.VaultID(), err)
	}

	return nil
}
