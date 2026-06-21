package x

import (
	"crypto/sha256"
	"encoding/base64"
	"io"

	"gitlab.com/tozd/go/errors"
)

// ComputeEtag computes strong ETag for the given data.
func ComputeEtag(data ...[]byte) string {
	hash := sha256.New()
	for _, d := range data {
		_, _ = hash.Write(d)
	}
	return `"` + base64.RawURLEncoding.EncodeToString(hash.Sum(nil)) + `"`
}

// ComputeEtagReader computes the strong ETag for all data read from r, streaming it through the hash
// without buffering it. It returns the ETag and the number of bytes read.
func ComputeEtagReader(r io.Reader) (string, int64, errors.E) {
	hash := sha256.New()
	n, err := io.Copy(hash, r)
	if err != nil {
		return "", n, errors.WithStack(err)
	}
	return `"` + base64.RawURLEncoding.EncodeToString(hash.Sum(nil)) + `"`, n, nil
}
