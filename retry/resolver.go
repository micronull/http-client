package retry

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	rerrors "github.com/micronull/http-client/retry/errors"
)

type defaultResolver struct {
}

var _ resolver = (*defaultResolver)(nil)

var errNilResponse = errors.New("nil response")

func (d *defaultResolver) Resolve(_ *http.Request, rsp *http.Response, err error) error {
	if err != nil {
		return rerrors.Permanent(err)
	}

	if rsp == nil {
		return rerrors.Permanent(errNilResponse)
	}
}

// parseRetryAfterHeader parses the Retry-After header and returns the
// delay duration according to the spec: https://httpwg.org/specs/rfc7231.html#header.retry-after
// The bool returned will be true if the header was successfully parsed.
// Otherwise, the header was either not present, or was not parseable according to the spec.
//
// Retry-After headers come in two flavors: Seconds or HTTP-Date
//
// Examples:
// * Retry-After: Fri, 31 Dec 1999 23:59:59 GMT
// * Retry-After: 120
//
// This function getting from https://github.com/hashicorp/go-retryablehttp/blob/867c4f597d1322e1642f39fd366f9df7a5c2cdc2/client.go#L578
func parseRetryAfterHeader(headers []string) (time.Duration, bool) {
	if len(headers) == 0 || headers[0] == "" {
		return 0, false
	}

	header := headers[0]

	// Retry-After: 120
	if sleep, err := strconv.ParseInt(header, 10, 64); err == nil {
		if sleep < 0 { // a negative sleep doesn't make sense
			return 0, false
		}

		return time.Second * time.Duration(sleep), true
	}

	// Retry-After: Fri, 31 Dec 1999 23:59:59 GMT
	retryTime, err := time.Parse(time.RFC1123, header)
	if err != nil {
		return 0, false
	}

	if until := retryTime.Sub(time.Now()); until > 0 {
		return until, true
	}

	// date is in the past
	return 0, true
}
