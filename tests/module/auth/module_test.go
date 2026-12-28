package auth_test

import (
	"context"
	"testing"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/module/auth"
)

type countingCleanupStore struct {
	*auth.MemorySessionStore
	called chan struct{}
}

func (s *countingCleanupStore) DeleteExpiredFamilies(context.Context, time.Time, time.Time, int) (int, error) {
	select {
	case s.called <- struct{}{}:
	default:
	}
	return 0, nil
}

// TestAuthModuleStartStopRunsCleanup 验证认证模块启动和停止会运行会话清理任务。
func TestAuthModuleStartStopRunsCleanup(t *testing.T) {
	store := &countingCleanupStore{MemorySessionStore: auth.NewMemorySessionStore(), called: make(chan struct{}, 1)}
	module, err := auth.NewModule(auth.Dependencies{
		Options: auth.Options{
			JWTSecret:       "01234567890123456789012345678901",
			AccessTokenTTL:  time.Minute,
			RefreshTokenTTL: time.Hour,
			Sessions:        store,
		},
		CleanupRetention: time.Hour,
		CleanupBatchSize: 10,
		CleanupInterval:  time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	module.Start(ctx)
	select {
	case <-store.called:
	case <-time.After(time.Second):
		t.Fatal("auth module Start did not trigger cleanup")
	}
	module.Stop()
	module.Stop()
}
