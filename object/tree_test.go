package object

import (
	"bytes"
	"compress/zlib"
	"encoding/hex"
	"fmt"
	"testing"
)

func TestTreeReconstruction(t *testing.T) {
	zeroIdSha1 := make([]byte, 20)

	original := TreeObject{
		Entries: []TreeEntry{
			{Mode: 0o100644, Name: "HLAkHLAKFHJ", ObjId: zeroIdSha1},
			{Mode: 0o100644, Name: "lmnop", ObjId: zeroIdSha1},
		},
	}

	var compressed bytes.Buffer
	zlibWriter := zlib.NewWriter(&compressed)

	if _, err := zlibWriter.Write(original.CompressibleBody()); err != nil {
		t.Fatal(err)
	}

	zlibWriter.Close()

	reconstructed, _, err := TreeObjFromBytes(compressed.Bytes(), true)
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println("--- Original tree entries ---")
	for _, entry := range original.Entries {
		fmt.Printf("\t%06o %s\t%s\n", entry.Mode, entry.Name, hex.EncodeToString(entry.ObjId))
	}

	fmt.Println()
	fmt.Println("--- Reconstructed tree entries ---")
	for _, entry := range reconstructed.Entries {
		fmt.Printf("\t%06o %s\t%s\n", entry.Mode, entry.Name, hex.EncodeToString(entry.ObjId))
	}
}
