package object

import (
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"iter"
	"strconv"
)

type Tree struct {
	Object
}

type TreeEntry struct {
	Mode fs.FileMode
	Name string
	ID   OID
}

func (obj *Object) AsTree() (*Tree, error) {
	if obj.Type != ObjectTree {
		return nil, ErrObjectType
	}

	return &Tree{Object: *obj}, nil
}

func (tree *Tree) ReadEntry() (TreeEntry, error) {
	modebytes, err := readUntil(tree, ' ')
	if err != nil {
		return TreeEntry{}, err
	}
	mode, err := strconv.ParseUint(string(modebytes), 10, 32)
	if err != nil {
		return TreeEntry{}, err
	}

	name, err := readUntil(tree, 0)
	if err != nil {
		return TreeEntry{}, err
	}

	idbytes := make([]byte, tree.Repo.HashSize)
	if _, err := io.ReadFull(tree, idbytes); err != nil {
		return TreeEntry{}, err
	}
	return TreeEntry{
		Mode: fs.FileMode(mode),
		Name: string(name),
		ID:   OID(hex.EncodeToString(idbytes)),
	}, nil
}

func (tree *Tree) ReadEntries() iter.Seq2[TreeEntry, error] {
	return func(yield func(TreeEntry, error) bool) {
		for {
			entry, err := tree.ReadEntry()
			if errors.Is(err, io.EOF) {
				return
			}
			if !yield(entry, err) {
				return
			}
		}
	}
}
