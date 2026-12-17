package errs

import (
	"errors"
	"fmt"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestMapToGRPC(t *testing.T) {
	tests := []struct {
		err  error
		want codes.Code
	}{
		{ErrTitleEmpty, codes.InvalidArgument},
		{ErrInvalidAgeLimit, codes.InvalidArgument},
		{ErrNotFound, codes.NotFound},
		{fmt.Errorf("wrapped: %w", ErrNotFound), codes.NotFound},
		{ErrInternalServer, codes.Internal},
		{errors.New("db is down"), codes.Internal},
	}
	for _, tt := range tests {
		if got := status.Code(MapToGRPC(tt.err)); got != tt.want {
			t.Errorf("%v: got %v, want %v", tt.err, got, tt.want)
		}
	}
}

func TestInternalDetailsAreHidden(t *testing.T) {
	st, _ := status.FromError(MapToGRPC(errors.New("password=secret host=db")))
	if st.Message() != "internal server error" {
		t.Fatalf("internal error details leaked: %q", st.Message())
	}
}
