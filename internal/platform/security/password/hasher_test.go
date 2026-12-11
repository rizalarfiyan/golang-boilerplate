package password_test

import (
	"testing"

	"github.com/rizalarfiyan/golang-boilerplate/internal/platform/security/password"
)

func TestPasswordHashAndNormalize(t *testing.T) {
	h := password.New()
	hash, err := h.Hash("a secure café password")
	if err != nil {
		t.Fatal(err)
	}
	if !h.Verify(hash, "a secure café password") || h.Verify(hash, "wrong") || h.Verify("broken", "password") {
		t.Fatal("password verification failed")
	}
	for _, value := range []string{"short", "passwordpassword"} {
		if _, err = h.Hash(value); err == nil {
			t.Fatal("weak password accepted")
		}
	}
}
