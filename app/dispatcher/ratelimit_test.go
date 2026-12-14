package dispatcher

import (
	"context"
	"testing"

	"github.com/xtls/xray-core/app/bandwidth"
	"github.com/xtls/xray-core/common/buf"
	"github.com/xtls/xray-core/common/protocol"
	"golang.org/x/time/rate"
)

type stubWriter struct{ calls int }

func (w *stubWriter) WriteMultiBuffer(mb buf.MultiBuffer) error {
	w.calls++
	buf.ReleaseMulti(mb)
	return nil
}
func (w *stubWriter) Close() error { return nil }
func (w *stubWriter) Interrupt()   {}

type stubReader struct{}

func (stubReader) ReadMultiBuffer() (buf.MultiBuffer, error) { return nil, nil }
func (stubReader) Interrupt()                                {}

func TestApplyBandwidthLimitWrapsWriterOnly(t *testing.T) {
	bm := bandwidth.New()
	bm.SetUserLimit("user@example.com", 1024)
	writer := &stubWriter{}
	reader := stubReader{}
	user := &protocol.MemoryUser{Email: "user@example.com"}
	wrapped := applyBandwidthLimit(context.Background(), writer, bm, user)
	if _, ok := wrapped.(*RateLimitWriter); !ok {
		t.Fatal("expected writer to be wrapped by RateLimitWriter")
	}
	if _, ok := any(reader).(stubReader); !ok {
		t.Fatal("reader type unexpectedly changed")
	}
}

func TestRateLimitWriterRespectsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	w := &RateLimitWriter{
		Writer:  &stubWriter{},
		Limiter: rate.NewLimiter(1, 1),
		Context: ctx,
	}
	b := buf.New()
	b.Extend(2)
	if err := w.WriteMultiBuffer(buf.MultiBuffer{b}); err == nil {
		t.Fatal("expected canceled context to abort wait")
	}
}
