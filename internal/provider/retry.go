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

// waitForResource polls lookup until it stops reporting not-found.
func waitForResource[T any](ctx context.Context, lookup func() (*T, error)) (*T, error) {
	var found *T
	err := retry.RetryContext(ctx, apiLookupRetryTimeout, func() *retry.RetryError {
		resource, err := lookup()
		if err != nil {
			return &retry.RetryError{Err: err, Retryable: errors.Is(err, networking.ErrNotFound)}
		}
		found = resource
		return nil
	})
	if err != nil {
		// Do not read found here: a cancelled lookup may still be running and set it.
		return nil, err
	}
	return found, nil
}

// waitForResourceDeleted polls lookup until it reports not-found.
func waitForResourceDeleted[T any](ctx context.Context, lookup func() (*T, error)) error {
	return retry.RetryContext(ctx, apiLookupRetryTimeout, func() *retry.RetryError {
		_, err := lookup()
		switch {
		case err == nil:
			return retry.RetryableError(errors.New("resource still exists"))
		case errors.Is(err, networking.ErrNotFound):
			return nil
		default:
			return retry.NonRetryableError(err)
		}
	})
}
