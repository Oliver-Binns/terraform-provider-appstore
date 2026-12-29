package provider

import (
	"context"
	"errors"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/oliver-binns/appstore-go/networking"
)

// Shared across all resources; a var so tests can shorten it.
var apiLookupRetryTimeout = 30 * time.Second

// waitForResource polls lookup until found. A nil result counts as not found,
// so a nil error always means a non-nil resource.
func waitForResource[T any](ctx context.Context, lookup func() (*T, error)) (*T, error) {
	var found *T
	err := retry.RetryContext(ctx, apiLookupRetryTimeout, func() *retry.RetryError {
		resource, err := lookup()
		if err == nil && resource == nil {
			err = networking.ErrNotFound
		}
		if errors.Is(err, networking.ErrNotFound) {
			return retry.RetryableError(err)
		}
		if err != nil {
			return retry.NonRetryableError(err)
		}
		found = resource
		return nil
	})
	if err != nil {
		return nil, err
	}
	return found, nil
}

// waitForResourceDeleted polls lookup until it reports not-found.
func waitForResourceDeleted[T any](ctx context.Context, lookup func() (*T, error)) error {
	return retry.RetryContext(ctx, apiLookupRetryTimeout, func() *retry.RetryError {
		resource, err := lookup()
		if errors.Is(err, networking.ErrNotFound) {
			return nil
		}
		if err != nil {
			return retry.NonRetryableError(err)
		}
		if resource != nil {
			return retry.RetryableError(errors.New("resource still exists"))
		}
		return nil
	})
}
