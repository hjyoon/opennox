package opennox

import (
	"testing"
	"time"

	"github.com/opennox/libs/strman"
)

func TestWestwoodRegistrationBirthdate(t *testing.T) {
	now := time.Date(2026, time.December, 9, 14, 0, 0, 0, time.UTC)
	const email = "player@example.invalid"
	const invalidAge = "Wolreg.c:ErrAge"
	for _, tc := range []struct {
		name, email, month, day, year string
		age                           int
		message                       strman.ID
	}{
		{"four digit year required before email", "", "12", "9", "26", 0, invalidAge},
		{"email required", "", "12", "9", "2000", 0, "Wolreg.c:ErrEmail"},
		{"month out of range", email, "13", "9", "2000", 0, invalidAge},
		{"invalid leap day", email, "2", "29", "2001", 0, invalidAge},
		{"valid leap day", email, "2", "29", "2000", 26, ""},
		{"future birthdate", email, "12", "10", "2026", 0, invalidAge},
		{"day before thirteenth birthday", email, "12", "10", "2013", 12, ""},
		{"thirteenth birthday", email, "12", "9", "2013", 13, ""},
		{"day before eighteenth birthday", email, "12", "10", "2008", 17, ""},
		{"eighteenth birthday", email, "12", "9", "2008", 18, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			age, message := validateWestwoodBirthdate(now, tc.email, tc.month, tc.day, tc.year)
			if age != tc.age || message != tc.message {
				t.Errorf("age and message = (%d, %q), want (%d, %q)", age, message, tc.age, tc.message)
			}
		})
	}
}
