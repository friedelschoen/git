package store

import (
	"compress/zlib"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"runtime"
	"strconv"

	"github.com/friedelschoen/git"
	"github.com/friedelschoen/git/common"
	"github.com/friedelschoen/git/object"
)

type LooseObjectStore struct {
	Repo *git.Repository
}

func (store *LooseObjectStore) Has(oid object.OID) bool {
	oidstr := oid.String()
	objpath := path.Join(store.Repo.GitDir, "objects", oidstr[:2], oidstr[2:])
	if _, err := os.Stat(objpath); err == nil {
		return true
	}
	return false
}

func (store *LooseObjectStore) Open(oid object.OID) (*object.Object, error) {
	oidstr := oid.String()
	objpath := path.Join(store.Repo.GitDir, "objects", oidstr[:2], oidstr[2:])
	file, err := os.Open(objpath)
	if errors.Is(err, os.ErrNotExist) {
		return nil, io.EOF
	}
	if err != nil {
		return nil, err
	}
	zr, err := zlib.NewReader(file)
	if err != nil {
		return nil, err
	}

	typ, size, err := parseHeader(zr)
	if err != nil {
		return nil, err
	}
	obj := object.NewObject(store.Repo, oid, zr, object.TypeFromName(typ), size)
	runtime.AddCleanup(obj, func(f *os.File) { file.Close() }, file)
	return obj, nil
}

func parseHeader(r io.Reader) (string, int64, error) {
	typ, err := common.ReadUntil(r, ' ')
	if err != nil {
		return "", 0, fmt.Errorf("%w: %w", object.ErrInvalidHeader, err)
	}

	sizestr, err := common.ReadUntil(r, 0)
	if err != nil {
		return "", 0, fmt.Errorf("%w: %w", object.ErrInvalidHeader, err)
	}
	size, err := strconv.ParseInt(string(sizestr), 10, 64)
	if err != nil {
		return "", 0, fmt.Errorf("%w: unable to parse size: %w", object.ErrInvalidHeader, err)
	}
	return string(typ), size, nil
}
