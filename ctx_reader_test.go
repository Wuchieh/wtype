package wtype_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"sync/atomic"
	"testing"
	"testing/iotest"
	"time"

	"github.com/wuchieh/wtype"
)

// blockingReader 會一直阻塞到 release 被關閉，之後回傳 data 再回傳 EOF。
type blockingReader struct {
	release chan struct{}
	data    []byte
}

func newBlockingReader(t *testing.T, data string) *blockingReader {
	t.Helper()
	b := &blockingReader{release: make(chan struct{}), data: []byte(data)}
	// 測試結束時放行，避免背景 goroutine 洩漏
	t.Cleanup(func() { close(b.release) })
	return b
}

func (b *blockingReader) Read(p []byte) (int, error) {
	<-b.release
	if len(b.data) == 0 {
		return 0, io.EOF
	}
	n := copy(p, b.data)
	b.data = b.data[n:]
	return n, nil
}

// countingReader 記錄底層 Read 被呼叫的次數。
type countingReader struct {
	r     io.Reader
	calls atomic.Int32
}

func (c *countingReader) Read(p []byte) (int, error) {
	c.calls.Add(1)
	return c.r.Read(p)
}

type readResult struct {
	n   int
	err error
}

// readAsync 在 goroutine 中執行一次 Read，並以 channel 回傳結果。
func readAsync(r io.Reader, size int) <-chan readResult {
	ch := make(chan readResult, 1)
	go func() {
		n, err := r.Read(make([]byte, size))
		ch <- readResult{n, err}
	}()
	return ch
}

// waitResult 等待結果，超時視為 Read 沒有被取消喚醒。
func waitResult(t *testing.T, ch <-chan readResult) readResult {
	t.Helper()
	select {
	case res := <-ch:
		return res
	case <-time.After(time.Second):
		t.Fatal("Read did not return after context was done")
		return readResult{}
	}
}

func TestCtxReader_ReadAll(t *testing.T) {
	t.Parallel()

	want := []byte("hello world")
	reader := wtype.NewCtxReader(context.Background(), bytes.NewReader(want))

	got, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCtxReader_CanceledBeforeRead(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	under := &countingReader{r: bytes.NewReader([]byte("data"))}
	reader := wtype.NewCtxReader(ctx, under)

	n, err := reader.Read(make([]byte, 8))
	if n != 0 || !errors.Is(err, context.Canceled) {
		t.Errorf("got (%d, %v), want (0, context.Canceled)", n, err)
	}
	if c := under.calls.Load(); c != 0 {
		t.Errorf("underlying reader called %d times, want 0", c)
	}
}

func TestCtxReader_CanceledBetweenReads(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	reader := wtype.NewCtxReader(ctx, bytes.NewReader([]byte("hello world")))

	buf := make([]byte, 5)
	if n, err := reader.Read(buf); err != nil || string(buf[:n]) != "hello" {
		t.Fatalf("first read: got (%q, %v)", buf[:n], err)
	}

	cancel()

	if _, err := reader.Read(buf); !errors.Is(err, context.Canceled) {
		t.Errorf("second read: got %v, want context.Canceled", err)
	}
}

func TestCtxReader_CanceledWhileBlocked(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	reader := wtype.NewCtxReader(ctx, newBlockingReader(t, "data"))
	ch := readAsync(reader, 8)

	// 確保 Read 已經在阻塞中，再取消
	time.Sleep(20 * time.Millisecond)
	cancel()

	res := waitResult(t, ch)
	if res.n != 0 || !errors.Is(res.err, context.Canceled) {
		t.Errorf("got (%d, %v), want (0, context.Canceled)", res.n, res.err)
	}
}

func TestCtxReader_DeadlineExceededWhileBlocked(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	reader := wtype.NewCtxReader(ctx, newBlockingReader(t, "data"))

	res := waitResult(t, readAsync(reader, 8))
	if !errors.Is(res.err, context.DeadlineExceeded) {
		t.Errorf("got %v, want context.DeadlineExceeded", res.err)
	}
}

func TestCtxReader_PropagatesUnderlyingError(t *testing.T) {
	t.Parallel()

	errBoom := errors.New("boom")
	reader := wtype.NewCtxReader(context.Background(), iotest.ErrReader(errBoom))

	if _, err := reader.Read(make([]byte, 8)); !errors.Is(err, errBoom) {
		t.Errorf("got %v, want %v", err, errBoom)
	}
}

func TestCtxReader_ZeroLengthBuffer(t *testing.T) {
	t.Parallel()

	reader := wtype.NewCtxReader(context.Background(), bytes.NewReader([]byte("x")))

	if n, err := reader.Read(nil); n != 0 || err != nil {
		t.Errorf("got (%d, %v), want (0, nil)", n, err)
	}
}
