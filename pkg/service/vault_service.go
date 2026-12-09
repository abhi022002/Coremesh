package service

import (
	"context"

	coremeshv1 "github.com/abhi022002/Coremesh/proto/gen/coremesh/v1"
	"github.com/google/uuid"
)

type VaultService struct {
	coremeshv1.UnimplementedSchemaServiceServer
}

func NewVaultService() *VaultService {
	return &VaultService{}
}

// CreateVault creates a new vault.
func (s *VaultService) CreateVault(
	ctx context.Context,
	req *coremeshv1.CreateVaultRequest,
) (*coremeshv1.CreateVaultResponse, error) {

	vaultID := uuid.NewString()

	return &coremeshv1.CreateVaultResponse{
		VaultId: vaultID,
	}, nil
}

// GetVault retrieves a vault.
func (s *VaultService) GetVault(
	ctx context.Context,
	req *coremeshv1.GetVaultRequest,
) (*coremeshv1.GetVaultResponse, error) {

	return &coremeshv1.GetVaultResponse{
		VaultId: req.GetVaultId(),
	}, nil
}

// DeleteVault deletes a vault.
func (s *VaultService) DeleteVault(
	ctx context.Context,
	req *coremeshv1.DeleteVaultRequest,
) (*coremeshv1.DeleteVaultResponse, error) {

	return &coremeshv1.DeleteVaultResponse{
		VaultId: req.GetVaultId(),
	}, nil
}
