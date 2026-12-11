package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/rizalarfiyan/golang-boilerplate/internal/shared/apperror"
	"golang.org/x/crypto/argon2"
	"golang.org/x/text/unicode/norm"
)

type Hasher struct{}

func New() *Hasher { return &Hasher{} }
func (h *Hasher) Hash(value string) (string, error) {
	value = norm.NFC.String(value)
	if !utf8.ValidString(value) || utf8.RuneCountInString(value) < 15 || utf8.RuneCountInString(value) > 128 {
		return "", apperror.Invalid("password", "Use 15–128 characters")
	}
	switch strings.ToLower(value) {
	case "passwordpassword", "123456789012345", "qwertyuiopasdfgh", "golang-starter", "this is a password":
		return "", apperror.Invalid("password", "Choose a less common password")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(value), salt, 2, 19456, 1, 32)
	return fmt.Sprintf("$argon2id$v=19$m=19456,t=2,p=1$%s$%s", base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(hash)), nil
}
func (h *Hasher) Verify(encoded, value string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" {
		return false
	}
	var memory, iterations uint32
	var parallelism uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism); err != nil || memory < 8192 || memory > 262144 || iterations < 1 || iterations > 10 || parallelism < 1 || parallelism > 8 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) < 16 || len(salt) > 64 {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(expected) != 32 {
		return false
	}
	actual := argon2.IDKey([]byte(norm.NFC.String(value)), salt, iterations, memory, parallelism, 32)
	return subtle.ConstantTimeCompare(expected, actual) == 1
}
