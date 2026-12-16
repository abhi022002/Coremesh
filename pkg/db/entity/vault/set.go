package vault

import (
	"fmt"

	aero "github.com/aerospike/aerospike-client-go/v8"

	"github.com/abhi022002/Coremesh/pkg/db/entity"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault/columns"
	"github.com/abhi022002/Coremesh/pkg/db/entity/vault/table"
)

type Set struct {
	namespace  string
	vaultID    string
	name       string
	version    int
	createTime int64
	tableBin   *table.Bin
	columnsBin *columns.Bin
}

type SetOptions struct {
	Namespace  string
	VaultID    string
	Name       string
	Version    int
	CreateTime int64
	TableBin   *table.Bin
	ColumnsBin *columns.Bin
}

func NewSet(opts *SetOptions) *Set {
	return &Set{
		namespace:  opts.Namespace,
		vaultID:    opts.VaultID,
		name:       opts.Name,
		version:    opts.Version,
		createTime: opts.CreateTime,
		tableBin:   opts.TableBin,
		columnsBin: opts.ColumnsBin,
	}
}

func FromAero(rec *aero.Record) (*Set, error) {
	if rec == nil {
		return nil, fmt.Errorf("aerospike record is nil")
	}

	if rec.Key == nil {
		return nil, fmt.Errorf("aerospike record key is nil")
	}

	keyValue := rec.Key.Value().GetObject()

	vaultID, ok := keyValue.(string)
	if !ok {
		return nil, fmt.Errorf("invalid vault ID in record key")
	}

	name, ok := rec.Bins[entity.VaultNameBin].(string)
	if !ok {
		return nil, fmt.Errorf("invalid vault name")
	}

	version, ok := rec.Bins[entity.VaultVersionBin].(int)
	if !ok {
		return nil, fmt.Errorf("invalid vault version")
	}

	createTimeValue, ok := rec.Bins[entity.VaultCreateTimeBin].(int)
	if !ok {
		return nil, fmt.Errorf("invalid vault create time")
	}
	createTime := int64(createTimeValue)

	tableBin, err := table.FromAero(rec.Bins[entity.VaultTableBin])
	if err != nil {
		return nil, fmt.Errorf("decode table bin: %w", err)
	}

	columnsBin, err := columns.FromAero(rec.Bins[entity.VaultColumnsBin])
	if err != nil {
		return nil, fmt.Errorf("decode columns bin: %w", err)
	}

	return NewSet(&SetOptions{
		Namespace:  rec.Key.Namespace(),
		VaultID:    vaultID,
		Name:       name,
		Version:    version,
		CreateTime: createTime,
		TableBin:   tableBin,
		ColumnsBin: columnsBin,
	}), nil
}

func (s *Set) ToAero() []*aero.Bin {
	return []*aero.Bin{
		aero.NewBin(entity.VaultNameBin, s.name),
		aero.NewBin(entity.VaultVersionBin, s.version),
		aero.NewBin(entity.VaultCreateTimeBin, s.createTime),
		s.tableBin.ToAero(entity.VaultTableBin),
		s.columnsBin.ToAero(entity.VaultColumnsBin),
	}
}

func (s *Set) AeroKey() (*aero.Key, error) {
	if s.vaultID == "" {
		return nil, fmt.Errorf("vault ID is empty")
	}

	return aero.NewKey(s.namespace, entity.VaultSetName, s.vaultID)
}

func (s *Set) Namespace() string        { return s.namespace }
func (s *Set) VaultID() string          { return s.vaultID }
func (s *Set) Name() string             { return s.name }
func (s *Set) Version() int             { return s.version }
func (s *Set) CreateTime() int64        { return s.createTime }
func (s *Set) TableBin() *table.Bin     { return s.tableBin }
func (s *Set) ColumnsBin() *columns.Bin { return s.columnsBin }
