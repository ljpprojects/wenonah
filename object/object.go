package object

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"io"
)

type Object interface {
	objectMarker()
	ObjectKind() ObjKind
	NoncompressibleHeader() []byte // If applicable, a header that should not be compressed when serialising
	CompressibleBody() []byte
}

type ObjKind int

const (
	CommitObjKind   ObjKind = 1
	TreeObjKind     ObjKind = 2
	BlobObjKind     ObjKind = 3
	TagObjKind      ObjKind = 4
	OfsDeltaObjKind ObjKind = 6
	RefDeltaObjKind ObjKind = 7
)

func (v ObjKind) ToString() string {
	switch v {
	case CommitObjKind:
		return "commit"
	case TreeObjKind:
		return "tree"
	case BlobObjKind:
		return "blob"
	case TagObjKind:
		return "tag"
	default:
		return "invalid"
	}
}

type ObjectEntry struct {
	Length uint64 // Technically the object length is unconstrained, but if you have an 18 exabyte object... well...
	Object Object
}

func ObjectEntryFromBytes(data []byte, isSha1 bool) (ObjectEntry, uint, error) {
	read := uint(0)

	header, n := binary.Uvarint(data)
	read += uint(n)

	objKind := ObjKind((header >> 4) & 7)
	length := (header & 0xF) | ((header >> 7) << 4)

	fmt.Println("KIND", objKind)

	if objKind == RefDeltaObjKind {
		obj, r, err := RefDeltaObjFromBytes(data[n:], isSha1)
		read += r
		if err != nil {
			return ObjectEntry{}, read, err
		}

		return ObjectEntry{Object: obj}, read, nil
	} else if objKind == BlobObjKind {
		obj, r, err := BlobObjFromBytes(data[n:])
		read += r
		if err != nil {
			return ObjectEntry{}, read, err
		}

		return ObjectEntry{Object: obj}, read, nil
	} else if objKind == TreeObjKind {
		obj, r, err := TreeObjFromBytes(data[n:], isSha1)
		read += r
		if err != nil {
			return ObjectEntry{}, read, err
		}

		return ObjectEntry{Object: obj}, read, nil
	} else if objKind == CommitObjKind {
		obj, r, err := CommitObjFromBytes(data[n:], isSha1)
		read += r
		if err != nil {
			return ObjectEntry{}, read, err
		}

		return ObjectEntry{Object: obj}, read, nil
	}

	csReader := countingReader{r: bytes.NewReader(data[n:])}
	zlibReader, err := zlib.NewReader(&csReader)
	if err != nil {
		return ObjectEntry{}, read, err
	}
	defer zlibReader.Close()

	dcBytes, err := io.ReadAll(zlibReader)
	if err != nil {
		return ObjectEntry{}, read, err
	}

	read += csReader.read

	// TODO: properly handle unimplemented object kinds
	return ObjectEntry{
		Length: length,
		Object: BlobObject{BlobData: dcBytes},
	}, read, nil
}
