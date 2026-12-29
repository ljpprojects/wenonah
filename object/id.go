package object

import (
	"crypto/sha1"
	"crypto/sha256"
	"fmt"
)

func ComputeObjId(o Object, isSha1 bool) []byte {
	data := []byte(fmt.Sprintf("%s %d\000",
		o.ObjectKind().ToString(),
		len(o.CompressibleBody()),
	))

	data = append(data, o.CompressibleBody()...)

	if isSha1 {
		sum := sha1.Sum(data)
		return sum[:]
	} else {
		sum := sha256.Sum256(data)
		return sum[:]
	}
}
