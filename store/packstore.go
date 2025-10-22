package store

import (
	"compress/zlib"
	"errors"
	"io"
	"os"
	"path"

	"github.com/friedelschoen/git"
	"github.com/friedelschoen/git/object"
)

var (
	ErrDeltaUnsupported = errors.New("delta objects (OFS/REF) not yet supported")
)

type PackObjectStore struct {
	PackIndexer
	repo *git.Repository
	id   string

	packFile *os.File
}

func NewPackObjectStore(repo *git.Repository, id string) (*PackObjectStore, error) {
	store := &PackObjectStore{repo: repo, id: id}

	var err error
	store.packFile, err = os.Open(path.Join(store.repo.GitDir, "objects/pack/pack-"+store.id+".pack"))
	if err != nil {
		return nil, err
	}

	store.PackIndexer, err = store.loadIndex()
	if err != nil {
		return nil, err
	}

	return store, nil
}

func readPackObjectHeader(r io.Reader) (object.ObjectType, int64, error) {
	var b [1]byte
	if _, err := io.ReadFull(r, b[:]); err != nil {
		return 0, 0, err
	}
	v := b[0]
	typCode := (v >> 4) & 0x07
	size := int64(v & 0x0f)
	shift := uint(4)
	for (v & 0x80) != 0 {
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return 0, 0, err
		}
		v = b[0]
		size |= int64(v&0x7f) << shift
		shift += 7
	}
	return object.ObjectType(typCode), size, nil
}

func (store *PackObjectStore) Open(oid object.OID) (*object.Object, error) {
	off, _, err := store.Get(oid)
	if errors.Is(err, io.EOF) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	secr := io.NewSectionReader(store.packFile, off, 1<<62)

	typ, size, err := readPackObjectHeader(secr)
	if err != nil {
		return nil, err
	}
	zr, err := zlib.NewReader(secr)
	if err != nil {
		return nil, err
	}

	return object.NewObject(store.repo, oid, zr, typ, size), nil
}
