package persist

import (
	"database/sql"
	"errors"
	"time"

	"github.com/ProtonMail/gopenpgp/v3/crypto"
)

var db *sql.DB

func DbInit(dsn string) error {
	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		return err
	}

	if err := db.Ping(); err != nil {
		return err
	}

	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(3 * time.Minute)
	db.SetConnMaxIdleTime(3 * time.Minute)

	return nil
}

var FetchNoSuchObjectError = errors.New("fetch: no such object")

func FetchAuthorisedKeyInfo(key *crypto.Key) (BlobsRow, error) {
	fingerprint := key.GetFingerprintBytes()
	key.GetPublicKey()

	q := "select pubkey, algorithm, nickname from blobs where repo = ? and id = ?"
	row := db.QueryRow(q, repo, id)
	blobRow := BlobsRow{
		repo: repo,
		id:   id,
	}

	// A66D126B57AC6FAAF79F80FA0A4337502072B407

	err := row.Scan(&blobRow.content)
	if errors.Is(err, sql.ErrNoRows) {
		return BlobsRow{}, FetchNoSuchObjectError
	} else if err != nil {
		return BlobsRow{}, err
	}

	return blobRow, nil
}

func FetchBlob(repo uint64, id []byte) (BlobsRow, error) {
	q := "select content from blobs where repo = ? and id = ?"
	row := db.QueryRow(q, repo, id)
	blobRow := BlobsRow{
		repo: repo,
		id:   id,
	}

	err := row.Scan(&blobRow.content)
	if errors.Is(err, sql.ErrNoRows) {
		return BlobsRow{}, FetchNoSuchObjectError
	} else if err != nil {
		return BlobsRow{}, err
	}

	return blobRow, nil
}
