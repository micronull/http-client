package retry

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

type doer interface {
	Do(req *http.Request) (*http.Response, error)
}

type retryer interface {
	Retry(ctx context.Context, operation func() (*http.Response, error)) (*http.Response, error)
}

type resolver interface {
	Resolve(*http.Request, *http.Response, error) error
}

type HTTPClient struct {
	httpClient doer
	retry      retryer
	resolve    resolver
}

var _ doer = (*HTTPClient)(nil)

func (r *HTTPClient) Do(req *http.Request) (*http.Response, error) {
	rsp, err := r.retry.Retry(req.Context(), r.makeOperation(req))
	if err != nil {
		return rsp, fmt.Errorf("retry: %w", err)
	}

	return rsp, nil
}

type resolverError struct {
	err error
}

func (r resolverError) Error() string {
	return "resolver: " + r.err.Error()
}

func (r resolverError) Unwrap() error {
	return r.err
}

func IsResolver(err error) bool {
	return errors.As(err, &resolverError{})
}

func (r *HTTPClient) makeOperation(req *http.Request) func() (*http.Response, error) {
	return func() (*http.Response, error) {
		rsp, err := r.httpClient.Do(req)

		if err := r.resolve.Resolve(req, rsp, err); err != nil {
			return rsp, resolverError{err: err}
		}

		return rsp, nil
	}
}
