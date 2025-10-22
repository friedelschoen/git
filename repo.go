// Package git
package git

import "hash"

type Repository struct {
	GitDir   string
	Hasher   func() hash.Hash
	HashSize int
}
