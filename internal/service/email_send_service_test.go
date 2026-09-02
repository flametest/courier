package service

import (
	"errors"
	"testing"

	"github.com/flametest/vita/verrors"
)

func toNotFoundErr() error {
	return verrors.NotFoundError("email template x not found")
}

func TestNormalizeEmails(t *testing.T) {
	got, err := normalizeEmails([]string{
		"  Alice@Example.COM ", "bob@example.com", "", "alice@example.com", "CAROL@Example.com",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"alice@example.com", "bob@example.com", "carol@example.com"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestNormalizeEmailsRejectsInvalid(t *testing.T) {
	for _, bad := range []string{"not-an-email", "a b@c.com", "a@b", "@b.com", "Display <a@b.com>"} {
		if _, err := normalizeEmails([]string{bad}); err == nil {
			t.Errorf("expected %q to be rejected", bad)
		}
	}
}

func TestNormalizeEmailsEmpty(t *testing.T) {
	got, err := normalizeEmails(nil)
	if err != nil || got != nil {
		// nil in -> nil out keeps "no cc/bcc" distinct from "empty array"
		// for jsonb storage.
		t.Errorf("nil input should yield nil without error, got %v, %v", got, err)
	}
}

func TestIsNotFound(t *testing.T) {
	if !isNotFound(toNotFoundErr()) {
		t.Error("verrors 1404 must be detected as not-found")
	}
	if isNotFound(errors.New("other")) {
		t.Error("plain errors are not not-found")
	}
}

func TestDerefOrEmpty(t *testing.T) {
	if derefOrEmpty(nil) != "" {
		t.Error("nil must deref to empty string")
	}
	s := "x"
	if derefOrEmpty(&s) != "x" {
		t.Error("pointer must deref to value")
	}
}
