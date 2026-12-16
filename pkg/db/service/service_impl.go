package service

import (
	aero "github.com/aerospike/aerospike-client-go/v8"
)

type DBServiceImpl struct {
	client *aero.Client
}

func NewDBService(client *aero.Client) *DBServiceImpl {
	return &DBServiceImpl{
		client: client,
	}
}
