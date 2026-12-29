// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/oliver-binns/appstore-go/networking"
)

type testResource struct{ ID string }

func shortenRetry(t *testing.T, timeout time.Duration) {
	t.Helper()
	original := apiLookupRetryTimeout
	t.Cleanup(func() { apiLookupRetryTimeout = original })
	apiLookupRetryTimeout = timeout
}

func TestWaitForResource_RetriesUntilFound(t *testing.T) {
	shortenRetry(t, 5*time.Second)

	calls := 0
	got, err := waitForResource(context.Background(), func() (*testResource, error) {
		calls++
		if calls < 2 {
			return nil, networking.ErrNotFound
		}
		return &testResource{ID: "found-id"}, nil
	})

	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if calls != 2 {
		t.Fatalf("expected 2 calls, got %d", calls)
	}
	if got == nil || got.ID != "found-id" {
		t.Fatalf("expected resource found-id, got %+v", got)
	}
}

func TestWaitForResource_ReturnsNonNotFoundErrorImmediately(t *testing.T) {
	shortenRetry(t, time.Minute) // would hang if not returned immediately

	calls := 0
	wantErr := errors.New("API unavailable")
	_, err := waitForResource(context.Background(), func() (*testResource, error) {
		calls++
		return nil, wantErr
	})

	if !errors.Is(err, wantErr) {
		t.Fatalf("expected %v, got %v", wantErr, err)
	}
	if calls != 1 {
		t.Fatalf("expected exactly 1 call, got %d", calls)
	}
}

func TestWaitForResourceDeleted_RetriesUntilGone(t *testing.T) {
	shortenRetry(t, 5*time.Second)

	calls := 0
	err := waitForResourceDeleted(context.Background(), func() (*testResource, error) {
		calls++
		if calls < 2 {
			return &testResource{ID: "still-here"}, nil
		}
		return nil, networking.ErrNotFound
	})

	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if calls != 2 {
		t.Fatalf("expected 2 calls, got %d", calls)
	}
}

func TestWaitForResourceDeleted_ReturnsNonNotFoundErrorImmediately(t *testing.T) {
	shortenRetry(t, time.Minute) // would hang if not returned immediately

	calls := 0
	wantErr := errors.New("API unavailable")
	err := waitForResourceDeleted(context.Background(), func() (*testResource, error) {
		calls++
		return nil, wantErr
	})

	if !errors.Is(err, wantErr) {
		t.Fatalf("expected %v, got %v", wantErr, err)
	}
	if calls != 1 {
		t.Fatalf("expected exactly 1 call, got %d", calls)
	}
}

func TestWaitForResource_ReturnsContextError_WhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	_, err := waitForResource(ctx, func() (*testResource, error) {
		cancel()
		return nil, networking.ErrNotFound
	})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestWaitForResourceDeleted_ReturnsContextError_WhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	err := waitForResourceDeleted(ctx, func() (*testResource, error) {
		cancel()
		return &testResource{ID: "still-here"}, nil
	})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
