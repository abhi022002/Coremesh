package service

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"

	"github.com/abhi022002/Coremesh/pkg/db/entity/vault"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault/columns"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault/table"
	coremeshv1 "github.com/abhi022002/Coremesh/proto/gen/coremesh/v1"
)

const charset = "abcdefghijklmnopqrstuvwxyz0123456789"

func generateID(prefix string) (string, error) {
	id := make([]byte, 8)

	for i := range id {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", fmt.Errorf("generate ID: %w", err)
		}

		id[i] = charset[n.Int64()]
	}

	return prefix + string(id), nil
}

func buildVault(namespace string, req *coremeshv1.CreateVaultRequest) (*vault.Set, error) {
	tableID, err := generateID("t_")
	if err != nil {
		return nil, err
	}

	columnList := make([]columns.Column, 0, len(req.GetColumns()))
	usedIDs := make(map[string]struct{}, len(req.GetColumns()))

	for _, col := range req.GetColumns() {
		var columnID string

		for {
			columnID, err = generateID("c_")
			if err != nil {
				return nil, err
			}

			if _, exists := usedIDs[columnID]; !exists {
				usedIDs[columnID] = struct{}{}
				break
			}
		}

		columnList = append(columnList, columns.Column{
			ID:       columnID,
			Name:     col.GetName(),
			DataType: col.GetDataType(),
		})
	}

	return vault.NewSet(&vault.SetOptions{
		Namespace:  namespace,
		VaultID:    uuid.NewString(),
		Name:       req.GetName(),
		Version:    1,
		CreateTime: time.Now().UnixNano(),
		TableBin:   table.NewBin(tableID, req.GetTable()),
		ColumnsBin: columns.NewBin(columnList),
	}), nil
}
