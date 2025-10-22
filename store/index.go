package store

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path"

	"github.com/friedelschoen/git/common"
	"github.com/friedelschoen/git/object"
)

// IndexHeader is the expected header of an index file version >= 2 [\fft0c]
const IndexHeader = 0xff744f63

type PackIndexer interface {
	Get(id object.OID) (off int64, crc uint32, err error)
	Has(id object.OID) (ok bool)
}

type commonIndexer struct {
	fanout [256]uint32
}

func (idx *commonIndexer) getFanout(head byte) (lo, hi uint32) {
	if head == 0 {
		lo = 0
		hi = idx.fanout[0]
	} else {
		lo = idx.fanout[head-1]
		hi = idx.fanout[head]
	}
	return
}

func (idx *commonIndexer) total() uint32 {
	return idx.fanout[255]
}

func (store *PackObjectStore) loadIndex() (PackIndexer, error) {
	var fanout [256]uint32
	var version uint32 = 1

	indexFile, err := os.Open(path.Join(store.repo.GitDir, "objects/pack/pack-"+store.id+".idx"))
	if err != nil {
		return nil, err
	}

	var header [8]byte
	if _, err := io.ReadFull(indexFile, header[:]); err != nil {
		return nil, err
	}
	fanout[0] = binary.BigEndian.Uint32(header[0:4])
	fanout[1] = binary.BigEndian.Uint32(header[4:8])
	i := 2

	if fanout[0] == IndexHeader {
		version = fanout[1]
		i = 0
	}

	fanouts := make([]byte, 4*(len(fanout)-i))
	if _, err := io.ReadFull(indexFile, fanouts); err != nil {
		return nil, err
	}

	for ; i < len(fanout) && len(fanouts) > 0; i++ {
		fanout[i] = binary.BigEndian.Uint32(fanouts[:4])
		fanouts = fanouts[4:]
	}

	switch version {
	case 1:
		return newPackIndexer1(commonIndexer{fanout}, indexFile, store.repo.HashSize), nil
	case 2:
		return newPackIndexer2(commonIndexer{fanout}, indexFile, store.repo.HashSize), nil
	}
	return nil, fmt.Errorf("invalid index version %d", version)
}

type packIndexer1 struct {
	commonIndexer
	file     io.ReadSeekCloser
	parter   common.PartitionReader
	hashsize int
}

func newPackIndexer1(comm commonIndexer, file *os.File, hashsize int) PackIndexer {
	idx := &packIndexer1{commonIndexer: comm, file: file, hashsize: hashsize}

	idx.parter = common.PartitionReader{R: file, Start: 256 * 4, Size: uint32(4 + hashsize), Count: uint32(idx.total())}
	return idx
}

func (pi *packIndexer1) Get(oid object.OID) (int64, uint32, error) {
	lo, hi := pi.getFanout(oid[0])

	for i := lo; i < hi; i++ {
		row, err := pi.parter.ReadPartition(i)
		if err != nil {
			return 0, 0, err
		}

		if bytes.Equal(oid, row[4:]) {
			off := binary.BigEndian.Uint32(row)
			return int64(off), 0, nil
		}
	}
	return 0, 0, io.EOF
}

func (pi *packIndexer1) Has(oid object.OID) bool {
	lo, hi := pi.getFanout(oid[0])

	for i := lo; i < hi; i++ {
		row, err := pi.parter.ReadPartition(i)
		if err != nil {
			return false
		}

		if bytes.Equal(oid, row[4:]) {
			return true
		}
	}
	return false
}

type packIndexer2 struct {
	commonIndexer
	file          io.ReadSeekCloser
	hashsize      int
	hashFile      common.PartitionReader
	crcFile       common.PartitionReader
	offsetFile    common.PartitionReader
	bigOffsetFile common.PartitionReader
}

func newPackIndexer2(comm commonIndexer, file *os.File, hashsize int) PackIndexer {
	idx := &packIndexer2{commonIndexer: comm, file: file, hashsize: hashsize}

	idx.hashFile = common.PartitionReader{R: file, Start: 256*4 + 8, Size: uint32(hashsize), Count: uint32(idx.total())}
	idx.crcFile = common.PartitionReader{R: file, Start: idx.hashFile.End(), Size: 4, Count: uint32(idx.total())}
	idx.offsetFile = common.PartitionReader{R: file, Start: idx.crcFile.End(), Size: 4, Count: uint32(idx.total())}
	idx.bigOffsetFile = common.PartitionReader{R: file, Start: idx.offsetFile.End(), Size: 8, Count: 0}
	return idx
}

func (pi *packIndexer2) find(oid object.OID) (uint32, error) {
	lo, hi := pi.getFanout(oid[0])
	for i := lo; i < hi; i++ {
		target, err := pi.hashFile.ReadPartition(i)
		if err != nil {
			return 0, err
		}
		if bytes.Equal(oid, target) {
			return i, nil
		}
	}
	return 0, io.EOF
}

func (pi *packIndexer2) Get(oid object.OID) (int64, uint32, error) {
	index, err := pi.find(oid)
	if err != nil {
		return 0, 0, err
	}

	crcbytes, err := pi.crcFile.ReadPartition(index)
	if err != nil {
		return 0, 0, err
	}
	crc := binary.BigEndian.Uint32(crcbytes)
	fmt.Printf("crc: %d\n", crc)

	offbytes, err := pi.offsetFile.ReadPartition(index)
	if err != nil {
		return 0, 0, err
	}
	off := binary.BigEndian.Uint32(offbytes)
	fmt.Printf("off: %d\n", crc)

	boff := int64(off) // big offset
	if off&0x70 > 0 {
		boffbytes, err := pi.bigOffsetFile.ReadPartition(off)
		if err != nil {
			return 0, 0, err
		}
		boff = int64(binary.BigEndian.Uint64(boffbytes))
	}

	return boff, crc, nil
}

func (pi *packIndexer2) Has(oid object.OID) bool {
	_, err := pi.find(oid)
	return err == nil
}
