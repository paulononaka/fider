package enum_test

import (
	"testing"

	"github.com/getfider/fider/app/models/enum"
	. "github.com/getfider/fider/app/pkg/assert"
)

func TestPostStatus_NameAndNumber(t *testing.T) {
	RegisterT(t)

	for name, number := range map[string]int{
		"open":      0,
		"started":   1,
		"completed": 2,
		"declined":  3,
		"planned":   4,
		"duplicate": 5,
		"deleted":   6,
		"merged":    7,
		"web":       8,
		"parked":    9,
	} {
		var status enum.PostStatus
		Expect(status.UnmarshalText([]byte(name))).IsNil()
		Expect(int(status)).Equals(number)
		Expect(status.IsValid()).IsTrue()
		Expect(status.Name()).Equals(name)

		text, err := enum.PostStatus(number).MarshalText()
		Expect(err).IsNil()
		Expect(string(text)).Equals(name)
	}
}

func TestPostStatus_UnknownNameIsInvalid(t *testing.T) {
	RegisterT(t)

	var status enum.PostStatus
	Expect(status.UnmarshalText([]byte("shipped"))).IsNil()
	Expect(status).Equals(enum.PostUnknown)
	Expect(status.IsValid()).IsFalse()
	Expect(status.Name()).Equals("unknown")
}

func TestPostStatus_EmptyNameStaysOpen(t *testing.T) {
	RegisterT(t)

	status := enum.PostStarted
	Expect(status.UnmarshalText([]byte(""))).IsNil()
	Expect(status).Equals(enum.PostOpen)
}

func TestPostStatus_NumberOutOfRangeIsInvalid(t *testing.T) {
	RegisterT(t)

	Expect(enum.PostStatus(10).IsValid()).IsFalse()
	Expect(enum.PostStatus(-1).IsValid()).IsFalse()
}
