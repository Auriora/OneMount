package graph

import (
	"context"
	"fmt"
	"io"
	"net/url"
)

// StreamItem sends document bytes directly to a private staging file.
// The caller owns retry and truncation. Never cache or append a partial GET.
func StreamItem(ctx context.Context, id string, auth *Auth, dst io.Writer, size uint64, headers ...Header) (uint64, error) {
	if size >= 1<<63 {
		return 0, fmt.Errorf("invalid item size")
	}
	target := &contentTarget{dst: dst, size: int64(size)}
	ctx = context.WithValue(ctx, streamKey{}, target)
	_, err := RequestWithContext(ctx, "/me/drive/items/"+url.PathEscape(id)+"/content", auth, "GET", nil, headers...)
	return uint64(target.n), err
}

type streamKey struct{}
type contentTarget struct {
	dst     io.Writer
	size, n int64
}

func (s *contentTarget) copy(src io.Reader) error {
	var err error
	s.n, err = io.Copy(s.dst, io.LimitReader(src, s.size+1))
	if err == nil && s.n != s.size {
		return fmt.Errorf("download length changed: got %d expected %d", s.n, s.size)
	}
	return err
}
