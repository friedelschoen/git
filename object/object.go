// Package object contains various Git object types and its different representations
package object

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/friedelschoen/git"
)

// OID represents the raw representation of an object hash not encoded as hexadecimal
type OID []byte

func (oid OID) String() string {
	return hex.EncodeToString(oid)
}

func OIDFromString(s string) (OID, error) {
	return hex.DecodeString(s)
}

type ObjectType byte

const (
	ObjectInvalid  ObjectType = 0
	ObjectCommit   ObjectType = 1
	ObjectTree     ObjectType = 2
	ObjectBlob     ObjectType = 3
	ObjectTag      ObjectType = 4
	ObjectDeltaOFS ObjectType = 6
	ObjectDeltaRef ObjectType = 7
)

func TypeFromName(name string) ObjectType {
	switch name {
	case "commit":
		return ObjectCommit
	case "tree":
		return ObjectTree
	case "blob":
		return ObjectBlob
	case "tag":
		return ObjectTag
	default:
		return ObjectInvalid
	}
}

func (t ObjectType) String() string {
	switch t {
	case ObjectCommit:
		return "commit"
	case ObjectTree:
		return "tree"
	case ObjectBlob:
		return "blob"
	case ObjectTag:
		return "tag"
	default:
		return ""
	}
}

type Object struct {
	io.Reader

	Repo *git.Repository
	ID   OID
	Type ObjectType
	Size int64

	hasher hash.Hash
}

var ErrInvalidHeader = errors.New("invalid object header")
var ErrObjectType = errors.New("invalid object type")

func readUntil(r io.Reader, term byte) ([]byte, error) {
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

func NewObject(repo *git.Repository, id OID, r io.Reader, typ ObjectType, size int64) *Object {
	r = io.LimitReader(r, size)
	obj := &Object{
		Reader: r,
		Repo:   repo,
		ID:     id,
		Type:   typ,
		Size:   size,

		hasher: repo.Hasher(),
	}
	obj.Reader = io.TeeReader(r, obj.hasher)
	return obj
}

// Validate discards all remaining data and returns whether the SHA-sum is according to the objects ID.
// This function might return an error if an error occurs while discarding.
func (obj *Object) Validate() (bool, error) {
	// hsize is the hasher's blocksize TIMES 2 as it is represented using hexadecimal which uses two hexdigits to represent one byte
	hsize := obj.hasher.Size()
	if hsize != len(obj.ID) {
		return false, nil
	}
	if _, err := io.Copy(io.Discard, obj); err != nil {
		return false, err
	}
	dst := make([]byte, hsize)
	obj.hasher.Sum(dst)
	return bytes.Equal(obj.ID, dst), nil
}

type Signature struct {
	Name  string
	Email string
	Time  time.Time
}

func parseZone(zs string) (int64, error) {
	zonemin, err := strconv.ParseInt(zs[len(zs)-2:], 10, 64)
	if err != nil {
		return 0, err
	}
	zonehr, err := strconv.ParseInt(zs[len(zs)-4:len(zs)-2], 10, 64)
	if err != nil {
		return 0, err
	}
	zonewest := zs[:len(zs)-4] == "-"

	zoneoff := zonehr*60*60 + zonemin*60
	if zonewest {
		zoneoff *= -1
	}
	return zoneoff, nil
}

// parseSigField pakt "John Doe <john@ex> 1713552233 +0200"
func parseSignature(b string) (Signature, error) {
	// zoek laatste '>' voor email; timestamp en tz komen daarna
	p := Signature{}
	lb := strings.LastIndexByte(b, '>')
	if lb < 0 {
		// fallback: everything's a name
		p.Name = b
		return p, nil
	}
	// vind '<' voor email
	la := strings.LastIndexByte(b[:lb], '<')
	if la < 0 {
		p.Name = strings.TrimSpace(b[:lb+1])
		return p, nil
	}
	p.Name = strings.TrimSpace(b[:la])
	p.Email = b[la+1 : lb]

	rest := strings.TrimSpace(b[lb+1:])
	parts := strings.Fields(rest)
	if len(parts) >= 2 {
		tz, err := parseZone(parts[1])
		if err != nil {
			return Signature{}, fmt.Errorf("invalid timezone `%s`: %w", parts[1], err)
		}
		stamp, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil {
			return Signature{}, err
		}
		p.Time = time.Unix(stamp+tz, 0)
	}
	return p, nil
}
