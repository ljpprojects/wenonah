package object

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

func ComputeObjId(o Object, isSha1 bool) []byte {
	cb := o.CompressibleBody()
	data := []byte(fmt.Sprintf("%s %d\000",
		o.ObjectKind().ToString(),
		len(cb),
	))

	fmt.Println("HEADER STR:", fmt.Sprintf("%s %d\000",
		o.ObjectKind().ToString(),
		len(cb),
	))

	// git:                    31303036343420524541444d452e7478740011b5cb097c55ea0ebe7dc10ed6112b4d179df522
	// COMPRESSIBLE BODY HEX:  31303036343420524541444d452e7478740011b5cb097c55ea0ebe7dc10ed6112b4d179df522

	// The original git and Wenonah reconstruction for the uncompressed body of
	// the tree are identical (see above)...
	//
	// So that means that something is wrong with the header?
	// But the header works for computing blob IDs perfectly?
	// ????????
	// Oh wait I'm stupid TreeObject.ObjectKind() still returns BlobObjKind

	fmt.Println("COMPRESSIBLE BODY HEX: ", hex.EncodeToString(cb))

	data = append(data, cb...)

	if isSha1 {
		sum := sha1.Sum(data)
		return sum[:]
	} else {
		sum := sha256.Sum256(data)
		return sum[:]
	}
}
