package router

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func TestServeReturnsWhenAskedToStop(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- serve(ctx, &http.Server{Addr: "127.0.0.1:0", ReadHeaderTimeout: time.Second})
	}()
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Errorf("serve = %v, want nil after a requested stop", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("still serving after being asked to stop")
	}
}

func TestServeReportsUnusableAddress(t *testing.T) {
	if err := serve(context.Background(), &http.Server{Addr: "256.0.0.1:0", ReadHeaderTimeout: time.Second}); err == nil {
		t.Error("no error for an address that can't be used")
	}
}
