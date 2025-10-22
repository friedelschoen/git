// Package store contains different object storers and resolvers
package store

import (
	"errors"
	"io"

	"github.com/friedelschoen/git/object"
)

type ObjectStore interface {
	Open(oid object.OID) (*object.Object, error)
	Has(oid object.OID) bool
}

type LayerStore []ObjectStore

func (ls LayerStore) Open(oid object.OID) (*object.Object, error) {
	for _, s := range ls {
		obj, err := s.Open(oid)
		if !errors.Is(err, io.EOF) {
			return obj, err
		}
	}
	return nil, io.EOF
}

func (ls LayerStore) Has(oid object.OID) bool {
	for _, s := range ls {
		found := s.Has(oid)
		if found {
			return true
		}
	}
	return false
}
