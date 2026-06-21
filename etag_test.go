package x_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.com/tozd/go/x"
)

func TestComputeEtagReader(t *testing.T) {
	t.Parallel()

	for _, data := range []string{"", "hello world", "some longer content for hashing"} {
		etag, n, errE := x.ComputeEtagReader(strings.NewReader(data))
		require.NoError(t, errE, "% -+#.1v", errE)
		// Streaming over the reader yields the same ETag as hashing the whole data at once.
		assert.Equal(t, x.ComputeEtag([]byte(data)), etag, "data %q", data)
		assert.Equal(t, int64(len(data)), n, "data %q", data)
	}
}
