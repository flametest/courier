package sender

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"testing"

	"github.com/aws/smithy-go"
	smithyhttp "github.com/aws/smithy-go/transport/http"
)

func TestClassifySesErrorTransportStatus(t *testing.T) {
	for _, tc := range []struct {
		status    int
		retryable bool
	}{
		{http.StatusTooManyRequests, true}, // throttled
		{http.StatusInternalServerError, true},
		{http.StatusBadGateway, true},
		{http.StatusForbidden, false}, // rejected, retrying will not help
		{http.StatusBadRequest, false},
	} {
		err := &smithyhttp.ResponseError{
			Response: &smithyhttp.Response{Response: &http.Response{StatusCode: tc.status}},
		}
		got := classifySesError(fmt.Errorf("call failed: %w", err))
		if IsRetryable(got) != tc.retryable {
			t.Errorf("status %d: retryable=%v, want %v (%v)", tc.status, IsRetryable(got), tc.retryable, got)
		}
	}
}

type fakeAPIError struct{ code, msg string }

func (e *fakeAPIError) Error() string                 { return e.msg }
func (e *fakeAPIError) ErrorCode() string             { return e.code }
func (e *fakeAPIError) ErrorMessage() string          { return e.msg }
func (e *fakeAPIError) ErrorFault() smithy.ErrorFault { return smithy.FaultClient }

func TestClassifySesErrorAPICode(t *testing.T) {
	for _, code := range []string{
		"Throttling", "ThrottlingException", "TooManyRequestsException",
		"LimitExceededException", "DailyQuotaExceededException", "SendingPausedException",
	} {
		got := classifySesError(&fakeAPIError{code: code, msg: "limited"})
		if !IsRetryable(got) {
			t.Errorf("api error %s must be retryable, got %v", code, got)
		}
	}
	// Permanent rejections stay permanent.
	got := classifySesError(&fakeAPIError{code: "MessageRejected", msg: "domain not verified"})
	if IsRetryable(got) {
		t.Errorf("MessageRejected must be permanent, got %v", got)
	}
}

func TestClassifySesErrorNetwork(t *testing.T) {
	var netErr net.Error = &net.DNSError{Err: "i/o timeout", IsTimeout: true}
	if got := classifySesError(netErr); !IsRetryable(got) {
		t.Errorf("net.Error must be retryable, got %v", got)
	}
	// The SDK wraps most transport failures in smithy.OperationError.
	opErr := &smithy.OperationError{
		ServiceID:     "SESv2",
		OperationName: "SendEmail",
		Err:           errors.New("connection reset"),
	}
	if got := classifySesError(opErr); !IsRetryable(got) {
		t.Errorf("smithy.OperationError must be retryable, got %v", got)
	}
	// Anything unrecognized is deliberately permanent: failing open would
	// turn config mistakes into endless retries.
	if got := classifySesError(errors.New("mystery")); IsRetryable(got) {
		t.Errorf("unclassified error must default to permanent, got %v", got)
	}
}

func TestSesFromAddress(t *testing.T) {
	if got := sesFromAddress("张三", "a@b.com"); got != "=?UTF-8?B?"+base64Encode("张三")+"?= <a@b.com>" {
		t.Errorf("non-ASCII from name not encoded: %q", got)
	}
	if got := sesFromAddress("", "a@b.com"); got != "a@b.com" {
		t.Errorf("empty name should be bare address, got %q", got)
	}
}
