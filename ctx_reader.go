package wtype

import (
	"context"
	"io"
)

type ctxReader struct {
	ctx context.Context
	r   io.Reader
}

func (c *ctxReader) Read(p []byte) (int, error) {
	// 已取消就直接返回，避免再啟動讀取
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	if len(p) == 0 {
		return c.r.Read(p)
	}

	type result struct {
		n   int
		err error
	}

	// 使用獨立緩衝區：若 ctx 取消後 goroutine 仍在寫入，
	// 不會污染呼叫者之後可能重用的 p
	buf := make([]byte, len(p))
	ch := make(chan result, 1) // 有緩衝，goroutine 不會因無人接收而永久阻塞

	go func() {
		n, err := c.r.Read(buf)
		ch <- result{n, err}
	}()

	select {
	case <-c.ctx.Done():
		return 0, c.ctx.Err()
	case res := <-ch:
		copy(p, buf[:res.n])
		return res.n, res.err
	}
}

// NewCtxReader create an io.Reader that supports context.Context
func NewCtxReader(ctx context.Context, reader io.Reader) io.Reader {
	return &ctxReader{ctx: ctx, r: reader}
}
