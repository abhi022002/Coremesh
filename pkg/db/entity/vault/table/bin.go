package table

import (
	"fmt"

	aero "github.com/aerospike/aerospike-client-go/v8"
)

type Bin struct {
	id   string
	name string
}

func NewBin(id, name string) *Bin {
	return &Bin{
		id:   id,
		name: name,
	}
}

func FromAero(v any) (*Bin, error) {
	if v == nil {
		return nil, nil
	}

	var m map[interface{}]interface{}

	switch value := v.(type) {
	case aero.MapValue:
		raw, ok := value.GetObject().(map[interface{}]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid table map contents: %T", value.GetObject())
		}
		m = raw

	case map[interface{}]interface{}:
		m = value

	default:
		return nil, fmt.Errorf("invalid table bin type: %T", v)
	}

	id, ok := m["id"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid table id")
	}

	name, ok := m["name"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid table name")
	}

	return NewBin(id, name), nil
}

func (b *Bin) ToAero(binName string) *aero.Bin {
	return aero.NewBin(binName, map[interface{}]interface{}{
		"id":   b.id,
		"name": b.name,
	})
}

func (b *Bin) ID() string {
	return b.id
}

func (b *Bin) Name() string {
	return b.name
}
