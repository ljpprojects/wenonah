package object

// BEHOLD!!!!!! MY MAGNUM OPUS!

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const PackSignature = "PACK"

type PackHeader struct {
	Version  uint32
	ObjCount uint32
}

func PackHeaderFromBytes(data []byte) (PackHeader, uint, error) {
	if string(data[0:4]) != PackSignature {
		return PackHeader{}, 4, errors.New("this is not a pack file")
	}

	version := binary.BigEndian.Uint32(data[4:8])
	objCount := binary.BigEndian.Uint32(data[8:12])

	return PackHeader{
		Version:  version,
		ObjCount: objCount,
	}, 12, nil
}

type PackFile struct {
	Header  PackHeader
	Entries []ObjectEntry
}

func PackFileFromBytes(data []byte, isSha1 bool) (PackFile, error) {
	pf := PackFile{
		Entries: make([]ObjectEntry, 0),
	}

	header, r, err := PackHeaderFromBytes(data)
	if err != nil {
		return PackFile{}, err
	}

	pf.Header = header

	fmt.Println("PF DATA LEN", len(data))

	// Header is always 12 bytes
	for i := r; i < uint(len(data)) && len(pf.Entries) < int(header.ObjCount); {
		b := data[i:]
		entry, read, err := ObjectEntryFromBytes(b, isSha1)
		i += read
		if err != nil {
			return PackFile{}, err
		}

		pf.Entries = append(pf.Entries, entry)

		fmt.Println("READ: ", read, "| i:", i)
	}

	return pf, nil
}
