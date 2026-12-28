package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/module/article/contract"
)

const (
	defaultReadRecorderWorkers       = 4
	defaultReadRecorderQueueCapacity = 256
	defaultReadRecorderTimeout       = 2 * time.Second
	defaultReadRecorderStopTimeout   = 2 * time.Second
	defaultReadRecorderDropLogEvery  = time.Second
)

// ReadRecorderOptions 配置有界异步文章阅读计数任务。
type ReadRecorderOptions struct {
	// Workers 是并发处理阅读计数的固定工作协程数。
	Workers int
	// QueueCapacity 是待处理计数的有界队列容量。
	QueueCapacity int
	// Timeout 是单次阅读计数写入的超时时间。
	Timeout time.Duration
	// StopTimeout 是停止任务时等待工作协程退出的最长时间。
	StopTimeout time.Duration
	// DropLogInterval 是队列满时汇总日志的最小输出间隔。
	DropLogInterval time.Duration
}

// DefaultReadRecorderOptions 返回保守的生产阅读计数限制。
func DefaultReadRecorderOptions() ReadRecorderOptions {
	return ReadRecorderOptions{
		Workers:         defaultReadRecorderWorkers,
		QueueCapacity:   defaultReadRecorderQueueCapacity,
		Timeout:         defaultReadRecorderTimeout,
		StopTimeout:     defaultReadRecorderStopTimeout,
		DropLogInterval: defaultReadRecorderDropLogEvery,
	}
}

func normalizeReadRecorderOptions(options ReadRecorderOptions) ReadRecorderOptions {
	defaults := DefaultReadRecorderOptions()
	if options.Workers <= 0 {
		options.Workers = defaults.Workers
	}
	if options.QueueCapacity <= 0 {
		options.QueueCapacity = defaults.QueueCapacity
	}
	if options.Timeout <= 0 {
		options.Timeout = defaults.Timeout
	}
	if options.StopTimeout <= 0 {
		options.StopTimeout = defaults.StopTimeout
	}
	if options.DropLogInterval <= 0 {
		options.DropLogInterval = defaults.DropLogInterval
	}
	return options
}

type readRecorder struct {
	store contract.Store

	stateMu   sync.Mutex
	options   ReadRecorderOptions
	started   bool
	stopped   bool
	cancel    context.CancelFunc
	workerCtx context.Context
	done      chan struct{}
	jobs      chan uint64
	remaining int

	dropMu      sync.Mutex
	dropped     uint64
	lastDropLog time.Time
}

func newReadRecorder(store contract.Store) *readRecorder {
	return &readRecorder{store: store, options: DefaultReadRecorderOptions()}
}

func (r *readRecorder) configure(options ReadRecorderOptions) error {
	if r == nil {
		return errors.New("article read recorder is not configured")
	}
	r.stateMu.Lock()
	defer r.stateMu.Unlock()
	if r.started || r.stopped {
		return errors.New("article read recorder is already started")
	}
	r.options = normalizeReadRecorderOptions(options)
	return nil
}

func (r *readRecorder) start(ctx context.Context) {
	if r == nil {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	r.stateMu.Lock()
	defer r.stateMu.Unlock()
	if r.started || r.stopped {
		return
	}
	r.startLocked(ctx)
}

func (r *readRecorder) startLocked(parent context.Context) {
	workerCtx, cancel := context.WithCancel(parent)
	jobs := make(chan uint64, r.options.QueueCapacity)
	done := make(chan struct{})
	r.started = true
	r.cancel = cancel
	r.workerCtx = workerCtx
	r.done = done
	r.jobs = jobs
	r.remaining = r.options.Workers
	for i := 0; i < r.options.Workers; i++ {
		go r.worker(workerCtx, jobs, done)
	}
}

func (r *readRecorder) worker(ctx context.Context, jobs <-chan uint64, done chan struct{}) {
	defer r.finishWorker(done)
	for {
		if ctx.Err() != nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case id := <-jobs:
			if ctx.Err() != nil {
				return
			}
			r.record(ctx, id)
		}
	}
}

func (r *readRecorder) finishWorker(done chan struct{}) {
	r.stateMu.Lock()
	defer r.stateMu.Unlock()
	r.remaining--
	if r.remaining == 0 {
		close(done)
	}
}

func (r *readRecorder) record(parent context.Context, id uint64) {
	if r.store == nil {
		slog.Error("article read count failed", "operation", "article_read_count", "article_id", id, "reason", "error", "error_type", "nil_store")
		return
	}
	jobCtx, cancel := context.WithTimeout(parent, r.options.Timeout)
	_, err := r.store.IncrementReadCount(jobCtx, id)
	jobErr := jobCtx.Err()
	cancel()
	if err == nil {
		return
	}
	if parent.Err() != nil {
		return
	}
	reason := "error"
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(jobErr, context.DeadlineExceeded) {
		reason = "timeout"
	}
	slog.Error("article read count failed", "operation", "article_read_count", "article_id", id, "reason", reason, "error_type", fmt.Sprintf("%T", err))
}

func (r *readRecorder) enqueue(id uint64) bool {
	if r == nil {
		return false
	}
	r.stateMu.Lock()
	if r.stopped || (r.workerCtx != nil && r.workerCtx.Err() != nil) {
		r.stateMu.Unlock()
		r.reportDrop("recorder_stopped")
		return false
	}
	if !r.started {
		r.startLocked(context.Background())
	}
	select {
	case r.jobs <- id:
		r.stateMu.Unlock()
		return true
	default:
		r.stateMu.Unlock()
		r.reportDrop("queue_full")
		return false
	}
}

func (r *readRecorder) reportDrop(reason string) {
	r.dropMu.Lock()
	r.dropped++
	dropped := r.dropped
	now := time.Now()
	logNow := r.lastDropLog.IsZero() || now.Sub(r.lastDropLog) >= r.options.DropLogInterval
	if logNow {
		r.dropped = 0
		r.lastDropLog = now
	}
	r.dropMu.Unlock()
	if logNow {
		slog.Warn("article read count dropped", "operation", "article_read_count", "reason", reason, "dropped", dropped)
	}
}

func (r *readRecorder) stop() {
	if r == nil {
		return
	}
	r.stateMu.Lock()
	if r.stopped {
		done := r.done
		r.stateMu.Unlock()
		if done != nil {
			r.waitDone(done)
		}
		return
	}
	r.stopped = true
	cancel := r.cancel
	done := r.done
	r.stateMu.Unlock()
	if cancel != nil {
		cancel()
	}
	if done != nil {
		r.waitDone(done)
	}
}

func (r *readRecorder) waitDone(done <-chan struct{}) {
	timer := time.NewTimer(r.options.StopTimeout)
	defer timer.Stop()
	select {
	case <-done:
	case <-timer.C:
		slog.Warn("article read recorder stop timed out", "operation", "article_read_count", "reason", "stop_timeout")
	}
}
