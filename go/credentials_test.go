//go:build cgo && !js

package rune

import (
	"bytes"
	"testing"
)

func TestCredentials(t *testing.T) {
	t.Setenv("RUNE_CREDENTIALS", "memory")
	store := CredentialStore{Service: "example.secrets"}
	if store.Persistent() {
		t.Fatal("test selected a real credential store")
	}
	if err := store.Write("two", []byte("other")); err != nil {
		t.Fatal(err)
	}
	defer store.Delete("two")
	input := []byte{1, 0, 255}
	if err := store.Write("one", input); err != nil {
		t.Fatal(err)
	}
	clear(input)
	for range 2 {
		b, err := store.Read("one")
		if err != nil || !bytes.Equal(b, []byte{1, 0, 255}) {
			t.Fatal("incorrect secret", err)
		}
		clear(b)
	}
	if err := store.Write("one", nil); err != nil {
		t.Fatal(err)
	}
	if b, err := store.Read("one"); err != nil || b == nil || len(b) != 0 {
		t.Fatal("empty secret", err)
	}
	for range 2 {
		if err := store.Delete("one"); err != nil {
			t.Fatal(err)
		}
	}
	if b, err := store.Read("one"); b != nil || err != nil {
		t.Fatal("missing account", err)
	}
	if b, err := store.Read("two"); string(b) != "other" || err != nil {
		t.Fatal("lost sibling account", err)
	}
	if store.Delete("two\x00bad") == nil || store.Write("", nil) == nil {
		t.Fatal("invalid account")
	}
}
