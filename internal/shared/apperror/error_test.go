package apperror_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/rizalarfiyan/golang-boilerplate/internal/shared/apperror"
)

func TestErrorChain(t *testing.T) {
	cause := errors.New("internal secret")
	application := apperror.Wrap(apperror.Internal, "TEST", "Public message", cause)
	wrapped := fmt.Errorf("operation: %w", application)
	var extracted *apperror.Error
	if !errors.Is(wrapped, cause) || !errors.As(wrapped, &extracted) || extracted.Message != "Public message" {
		t.Fatal("error chain broken")
	}
	if application.Error() != "TEST: Public message" {
		t.Fatal("public error leaked cause")
	}
}
