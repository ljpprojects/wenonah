package pack

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

type ObjKind int

const (
	CommitObjKind   ObjKind = 1
	TreeObjKind             = 2
	BlobObjKind             = 3
	TagObjKind              = 4
	OfsDeltaObjKind         = 6
	RefDeltaObjKind         = 7
)

type ObjectEntry struct {
	Kind             ObjKind
	Length           uint64 // Technically the object length is unconstrained, but if you have an 18 exabyte object... well...
	DecompressedData []byte
}

func ObjectEntryFromBytes(data []byte) (ObjectEntry, uint, error) {
	read := uint(0)

	header, n := binary.Uvarint(data)
	read += uint(n)

	objKind := ObjKind((header >> 4) & 7)
	length := (header & 0xF) | ((header >> 7) << 4)

	fmt.Println("KIND", objKind)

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

	return ObjectEntry{
		Kind:             objKind,
		Length:           length,
		DecompressedData: dcBytes,
	}, read, nil
}

const PackSignature = "PACK"

type PackHeader struct {
	Version  uint32
	ObjCount uint32
}

func PackHeaderFromBytes(data []byte) (PackHeader, error) {
	if string(data[0:4]) != PackSignature {
		return PackHeader{}, errors.New("this is not a pack file")
	}

	version := binary.BigEndian.Uint32(data[4:8])
	objCount := binary.BigEndian.Uint32(data[8:12])

	return PackHeader{
		Version:  version,
		ObjCount: objCount,
	}, nil
}

type PackFile struct {
	Header  PackHeader
	Entries []ObjectEntry
}

func PackFileFromBytes(data []byte) (PackFile, error) {
	pf := PackFile{
		Entries: make([]ObjectEntry, 0),
	}

	header, err := PackHeaderFromBytes(data)
	if err != nil {
		return PackFile{}, err
	}

	pf.Header = header

	fmt.Println("PF DATA LEN", len(data))

	// Header is always 12 bytes
	for i := uint(12); i < uint(len(data)) && len(pf.Entries) < int(header.ObjCount); {
		b := data[i:]
		entry, read, err := ObjectEntryFromBytes(b)
		i += read
		if err != nil {
			return PackFile{}, err
		}

		pf.Entries = append(pf.Entries, entry)

		fmt.Println("READ: ", read, "| i:", i)
	}

	return pf, nil
}
