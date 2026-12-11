package stringutil_test

import (
	"testing"

	"github.com/rizalarfiyan/golang-boilerplate/internal/shared/stringutil"
)

func TestNormalizeEmail(t *testing.T) {
	if stringutil.NormalizeEmail(" Ana.Tag+mail@Example.com ") != "ana.tag+mail@example.com" {
		t.Fatal("email changed unexpectedly")
	}
}
