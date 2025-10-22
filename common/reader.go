// Package common describes common functions and interfaces used by other packages
package common

import (
	"errors"
	"io"
)

func ReadUntil(r io.Reader, term byte) ([]byte, error) {
	var res []byte
	var buf [1]byte
	for {
		n, err := r.Read(buf[:])
		if buf[0] == term || n != 1 || errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		res = append(res, buf[0])
	}
	return res, nil
}

type PartitionReader struct {
	R     io.ReadSeeker
	Start int64
	Size  uint32
	Count uint32
}

func (pr *PartitionReader) ReadPartition(idx uint32) ([]byte, error) {
	if pr.Count != 0 && idx >= pr.Count {
		return nil, io.EOF
	}
	off := pr.Start + int64(pr.Size*idx)
	if _, err := pr.R.Seek(off, io.SeekStart); err != nil {
		return nil, err
	}

	dest := make([]byte, pr.Size)
	_, err := io.ReadFull(pr.R, dest)
	return dest, err
}

func (pr *PartitionReader) End() int64 {
	return pr.Start + int64(pr.Size*pr.Count)
}
