package service

import (
	"context"

	coremeshv1 "github.com/abhi022002/Coremesh/proto/gen/coremesh/v1"
	as "github.com/aerospike/aerospike-client-go/v8"
	"github.com/google/uuid"
)

type VaultService struct {
	coremeshv1.UnimplementedSchemaServiceServer
	client *as.Client
}

func NewVaultService(client *as.Client) *VaultService {
	return &VaultService{
		client: client,
	}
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

// UpdateVault updates an existing vault.
func (s *VaultService) UpdateVault(
	ctx context.Context,
	req *coremeshv1.UpdateVaultRequest,
) (*coremeshv1.UpdateVaultResponse, error) {

	return &coremeshv1.UpdateVaultResponse{
		Vault: &coremeshv1.GetVaultResponse{
			VaultId:     req.GetVaultId(),
			DisplayName: req.GetDisplayName(),
			Table:       req.GetTable(),
			Columns:     req.GetColumns(),
		},
	}, nil
}

// create list vaults
func (s *VaultService) ListVaults(
	ctx context.Context,
	req *coremeshv1.ListVaultsRequest,
) (*coremeshv1.ListVaultsResponse, error) {

	return &coremeshv1.ListVaultsResponse{
		Vaults: []*coremeshv1.GetVaultResponse{
			{
				VaultId: "vault-1",
				Name:    "Vault 1",
			},
			{
				VaultId: "vault-2",
				Name:    "Vault 2",
			},
		},
	}, nil
}
