package columns

import (
	"fmt"

	aero "github.com/aerospike/aerospike-client-go/v8"
)

type Column struct {
	ID       string
	Name     string
	DataType string
}

type Bin struct {
	columns []Column
}

func NewBin(cols []Column) *Bin {
	return &Bin{columns: cols}
}

func FromAero(v any) (*Bin, error) {
	if v == nil {
		return nil, nil
	}

	var list []interface{}

	switch value := v.(type) {
	case aero.ListValue:
		raw, ok := value.GetObject().([]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid columns list contents: %T", value.GetObject())
		}
		list = raw

	case []interface{}:
		list = value

	default:
		return nil, fmt.Errorf("invalid columns bin type: %T", v)
	}

	cols := make([]Column, 0, len(list))

	for i, item := range list {
		m, ok := item.(map[interface{}]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid column at index %d: %T", i, item)
		}

		id, ok := m["id"].(string)
		if !ok {
			return nil, fmt.Errorf("invalid column id at index %d", i)
		}

		name, ok := m["name"].(string)
		if !ok {
			return nil, fmt.Errorf("invalid column name at index %d", i)
		}

		dataType, ok := m["data_type"].(string)
		if !ok {
			return nil, fmt.Errorf("invalid column data_type at index %d", i)
		}

		cols = append(cols, Column{
			ID:       id,
			Name:     name,
			DataType: dataType,
		})
	}

	return NewBin(cols), nil
}

func (b *Bin) ToAero(binName string) *aero.Bin {
	list := make([]interface{}, 0, len(b.columns))

	for _, col := range b.columns {
		list = append(list, map[interface{}]interface{}{
			"id":        col.ID,
			"name":      col.Name,
			"data_type": col.DataType,
		})
	}

	return aero.NewBin(binName, list)
}

func (b *Bin) Columns() []Column {
	return b.columns
}
