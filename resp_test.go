package greq_test

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/greq"
)

func TestResponse_String(t *testing.T) {
	resp, err := greq.New(testBaseURL).
		UserAgent("custom-cli/1.0").
		GetDo("/get")

	assert.NoErr(t, err)
	assert.True(t, resp.IsOK())
	assert.False(t, resp.IsFail())
	assert.NotEmpty(t, resp.Response)

	fmt.Print(resp.String())
	resp.QuietCloseBody()
}

func TestResponse_SaveFileStatus(t *testing.T) {
	for _, status := range []int{http.StatusCreated, http.StatusMultipleChoices} {
		resp := greq.NewResponse(&http.Response{
			StatusCode: status,
			Body:       io.NopCloser(strings.NewReader("data")),
		}, nil)
		path := filepath.Join(t.TempDir(), "result")
		n, err := resp.SaveFile(path)
		if status == http.StatusCreated {
			assert.NoErr(t, err)
			assert.Eq(t, 4, n)
		} else {
			assert.Err(t, err)
			_, statErr := os.Stat(path)
			assert.True(t, os.IsNotExist(statErr))
		}
	}
}
