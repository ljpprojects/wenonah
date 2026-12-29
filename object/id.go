package object

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

type ObjectId struct {
	data   []byte
	isSha1 bool
}

func (id ObjectId) HexString() string { return hex.EncodeToString(id.data) }
func (id ObjectId) Bytes() []byte     { return id.data }
func (id ObjectId) IsSha1() bool      { return id.isSha1 }
func (id ObjectId) Equal(other ObjectId) bool {
	return bytes.Equal(id.data, other.data)
}

func ObjectIdFromHexString(s string, isSha1 bool) (ObjectId, error) {
	if len(s) < 40 {
		return ObjectId{}, fmt.Errorf("'%s' is not an object id", s)
	} else if len(s) < 64 && !isSha1 {
		return ObjectId{}, fmt.Errorf("'%s' is not a SHA256 object id", s)
	}

	data, err := hex.DecodeString(s)
	if err != nil {
		return ObjectId{}, err
	}

	return ObjectId{data, len(data) == 20}, nil
}

func ObjectIdFromBytes(b []byte, isSha1 bool) (ObjectId, error) {
	if len(b) < 20 {
		return ObjectId{}, fmt.Errorf("'%x' is not an object id", b)
	} else if len(b) < 32 && !isSha1 {
		return ObjectId{}, fmt.Errorf("'%x' is not a SHA256 object id", b)
	}

	return ObjectId{b, len(b) == 20}, nil
}

func ComputeObjId(o Object, isSha1 bool) ObjectId {
	cb := o.CompressibleBody()
	data := fmt.Appendf(nil, "%s %d\000",
		o.ObjectKind().ToString(),
		len(cb),
	)

	// 4b825dc642cb6eb9a060e54bf8d69288fbee4904
	// 4b825dc642cb6eb9a060e54bf8d69288fbee4904

	data = append(data, cb...)

	if isSha1 {
		sum := sha1.Sum(data)
		return ObjectId{data: sum[:], isSha1: true}
	} else {
		sum := sha256.Sum256(data)
		return ObjectId{data: sum[:], isSha1: false}
	}
}
