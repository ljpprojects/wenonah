package object

import (
	"bytes"
	"compress/zlib"
	"io"
)

type BlobObject struct {
	BlobData []byte
}

func (BlobObject) objectMarker()                 {}
func (BlobObject) ObjectKind() ObjKind           { return BlobObjKind }
func (BlobObject) NoncompressibleHeader() []byte { return []byte{} } // All blob data is compressed
func (b BlobObject) CompressibleBody() []byte    { return b.BlobData }

func BlobObjFromBytes(data []byte) (BlobObject, uint, error) {
	read := uint(0)

	csReader := countingReader{r: bytes.NewReader(data)}
	zlibReader, err := zlib.NewReader(&csReader)
	if err != nil {
		return BlobObject{}, read, err
	}
	defer zlibReader.Close()

	dcBytes, err := io.ReadAll(zlibReader)
	read += csReader.read
	if err != nil {
		return BlobObject{}, read, err
	}

	return BlobObject{BlobData: dcBytes}, read, nil
}
