package persist

import (
	"time"
)

type AuthorisedKeysRow struct {
	fingerprint []byte
	pubkey      []byte
	algorithm   string
	nickname    string
}

type RepositoryRow struct {
	id               uint64
	name             string
	creator_key_id   uint16
	objects_are_sha1 int
}

type SignatureRow struct {
	id    [28]byte
	name  string
	email string
	time  time.Time
}

type BlobsRow struct {
	repo    uint64
	id      []byte
	content []byte
}

type TreesRow struct {
	Repo uint64
	Id   []byte
}

type TreeEntriesRow struct {
	Repo   uint64
	Tree   []byte
	Object []byte
	Mode   int
	Name   string
}

type CommitsRow struct {
	repo uint64
	id   []byte

	tree      []byte
	author    [28]byte
	committer [28]byte
	message   string

	gpgsig      []byte
	gpgsigCrc24 [3]byte
}
