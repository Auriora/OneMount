package fs

import (
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/auriora/onemount/internal/graph"
	"github.com/stretchr/testify/require"
)

// Fail the last PUT, leaving any earlier chunks on the simulated service.
// Let the actual worker schedule each retry without a server Retry-After.
type retryFixture struct {
	recoveryTransport
	mu       sync.Mutex
	failures int
	attempts []time.Time
}

func (r *retryFixture) RoundTrip(req *http.Request) (*http.Response, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	remote := r.recoveryTransport
	if req.Method == "PUT" && (req.URL.Path != "/chunk" || len(remote.server.parts) > 0) {
		r.attempts = append(r.attempts, time.Now())
		if len(r.attempts) <= r.failures {
			remote.status = http.StatusServiceUnavailable
		}
	}
	resp, err := remote.RoundTrip(req)
	if resp != nil {
		resp.Header.Del("Retry-After")
	}
	return resp, err
}

func verifyWorkerRetries(t *testing.T, size, failures int) {
	t.Helper()
	f := openSaveTest(t, t.TempDir())
	remote := &retryFixture{recoveryTransport: recoveryTransport{server: &revisionServer{tag: "base"}}, failures: failures}
	old := graph.GetHTTPClient().(*http.Client)
	graph.SetHTTPClient(&http.Client{Transport: remote})
	defer graph.SetHTTPClient(old)
	data := strings.Repeat("x", size)
	node := saveFile(t, f, "document", "notes", data)
	session, err := f.uploads.QueueUploadWithPriority(node, PriorityHigh)
	require.NoError(t, err)
	require.NotNil(t, session)
	require.Eventually(t, func() bool {
		f.uploads.startSaves()
		f.saveMu.Lock()
		defer f.saveMu.Unlock()
		h := f.pendingSave("document")
		return h == nil || h.Recovery.Failed
	}, 15*time.Second, 25*time.Millisecond)
	remote.mu.Lock()
	defer remote.mu.Unlock()
	require.Len(t, remote.attempts, 3)
	for i := 1; i < len(remote.attempts); i++ {
		require.GreaterOrEqual(t, remote.attempts[i].Sub(remote.attempts[i-1]), time.Second<<(i-1))
	}
	if failures == 3 {
		h := f.pendingSave("document")
		require.NotNil(t, h)
		require.True(t, h.Recovery.Failed)
		require.EqualValues(t, 3, h.Recovery.Attempts)
		require.Equal(t, StatusError, f.GetFileStatus("document").Status)
		require.Equal(t, data, string(f.content.Get("document")))
		require.Zero(t, remote.server.writes)
		return
	}
	require.Nil(t, f.pendingSave("document"))
	require.Equal(t, StatusLocal, f.GetFileStatus("document").Status)
	require.Equal(t, 1, remote.server.writes)
	require.True(t, data == string(remote.server.download(t)))
}

func TestIT_FS_09_04_UploadFailureAndRetry(t *testing.T) {
	verifyWorkerRetries(t, 128, 2)
}

func TestIT_FS_09_04_02_LargeFileUploadFailureAndRetry(t *testing.T) {
	verifyWorkerRetries(t, int(uploadChunkSize)+3, 2)
}

func TestIT_FS_09_04_03_UploadMaxRetriesExceeded(t *testing.T) {
	verifyWorkerRetries(t, 128, 3)
}
