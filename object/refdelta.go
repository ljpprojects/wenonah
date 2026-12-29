package object

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"io"
)

type RefDeltaObject struct {
	BaseObjId         ObjectId
	BaseSize          uint64
	ReconstructedSize uint64
	Instructions      []DeltaInst
}

func (RefDeltaObject) objectMarker()       {}
func (RefDeltaObject) ObjectKind() ObjKind { return RefDeltaObjKind }

func (r RefDeltaObject) NoncompressibleHeader() []byte { return r.BaseObjId.Bytes() } // This is directly prepended to the compressed body
func (r RefDeltaObject) CompressibleBody() []byte {
	body := make([]byte, 0)

	body = binary.AppendUvarint(body, r.BaseSize)
	body = binary.AppendUvarint(body, r.ReconstructedSize)

	for _, inst := range r.Instructions {
		body = append(body, inst.ToBytes()...)
	}

	return body
}

func RefDeltaObjFromBytes(data []byte, isSha1 bool) (RefDeltaObject, uint, error) {
	read := uint(0)
	idEnd := 32
	if isSha1 {
		idEnd = 20
	}

	baseObjId, _ := ObjectIdFromBytes(data[:idEnd], isSha1)
	read += uint(idEnd)

	csReader := countingReader{r: bytes.NewReader(data[idEnd:])}
	zlibReader, err := zlib.NewReader(&csReader)
	if err != nil {
		return RefDeltaObject{}, read, err
	}
	defer zlibReader.Close()

	dcBytes, err := io.ReadAll(zlibReader)
	read += csReader.read
	if err != nil {
		return RefDeltaObject{}, read, err
	}

	baseSize, n1 := binary.Uvarint(dcBytes)
	reconstructedSize, n2 := binary.Uvarint(dcBytes[n1:])
	insts, _, err := DeltaInstsFromBytes(dcBytes[n1+n2:])
	if err != nil {
		return RefDeltaObject{}, read, err
	}

	return RefDeltaObject{
		BaseObjId:         baseObjId,
		BaseSize:          baseSize,
		ReconstructedSize: reconstructedSize,
		Instructions:      insts,
	}, read, nil
}
