package object

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
	"slices"
	"strings"
)

type TreeEntry struct {
	Mode  uint
	Name  string
	ObjId ObjectId
}

func (t TreeEntry) ToBytes() []byte {
	arr := make([]byte, 0)

	ms := fmt.Sprintf("%06o", t.Mode)
	if t.Mode == 0o40000 {
		ms = "40000"
	}

	arr = append(arr, []byte(ms)...)
	arr = append(arr, ' ')

	arr = append(arr, []byte(t.Name)...)
	arr = append(arr, 0)

	arr = append(arr, t.ObjId.Bytes()...)

	return arr
}

func TreeEntryFromBytes(data []byte, isSha1 bool) (TreeEntry, uint, error) {
	read := uint(0)

	mode := uint(0)
	for {
		c := data[read]
		read++
		if c == ' ' {
			break
		}

		if c < '0' || c > '7' {
			return TreeEntry{}, read, fmt.Errorf("character '%c' is not an octal digit", c)
		}

		mode <<= 3
		mode |= uint(c - '0')
	}

	name := strings.Builder{}
	for {
		c := data[read]
		read++
		if c == 0 {
			break
		}

		name.WriteByte(c)
	}

	idLen := uint(32)
	if isSha1 {
		idLen = 20
	}

	id, _ := ObjectIdFromBytes(data[read:read+idLen], isSha1)
	read += idLen

	return TreeEntry{
		Mode:  mode,
		Name:  name.String(),
		ObjId: id,
	}, read, nil
}

type TreeObject struct {
	Entries []TreeEntry
}

func (TreeObject) objectMarker()                 {}
func (TreeObject) ObjectKind() ObjKind           { return TreeObjKind }
func (TreeObject) NoncompressibleHeader() []byte { return []byte{} } // All blob data is compressed
func (t TreeObject) CompressibleBody() []byte {
	body := make([]byte, 0)

	sorted := slices.IsSortedFunc(t.Entries, func(a TreeEntry, b TreeEntry) int {
		return strings.Compare(a.Name, b.Name)
	})
	fmt.Println("ENTRIES ARE SORTED: ", sorted)

	for _, entry := range t.Entries {
		body = append(body, entry.ToBytes()...)
	}
	return body
}

func TreeObjFromBytes(data []byte, isSha1 bool) (TreeObject, uint, error) {
	read := uint(0)
	obj := TreeObject{
		Entries: make([]TreeEntry, 0),
	}

	csReader := countingReader{r: bytes.NewReader(data)}
	zlibReader, err := zlib.NewReader(&csReader)
	if err != nil {
		return TreeObject{}, read, err
	}
	defer zlibReader.Close()

	dcBytes, err := io.ReadAll(zlibReader)
	read += csReader.read
	if err != nil {
		return TreeObject{}, read, err
	}

	for i := uint(0); i < uint(len(dcBytes)); {
		entry, r, err := TreeEntryFromBytes(dcBytes[i:], isSha1)
		i += r
		if err != nil {
			return TreeObject{}, read, err
		}

		obj.Entries = append(obj.Entries, entry)
	}

	return obj, read, nil
}
