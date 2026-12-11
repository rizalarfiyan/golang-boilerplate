package datetime_test

import (
	"testing"

	"github.com/rizalarfiyan/golang-boilerplate/internal/shared/datetime"
)

func TestUTC(t *testing.T) {
	value, err := datetime.Parse("2026-12-11T12:00:00+08:00")
	if err != nil || datetime.Format(value) != "2026-12-11T04:00:00Z" {
		t.Fatal("UTC conversion failed")
	}
}
