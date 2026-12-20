//go:build cgo && !js

package rune

/*
#include "bridge.h"
extern void runeGoSecret(uintptr_t, unsigned char *, size_t);
static inline char *readSecret(const char *service, const char *account, uintptr_t token) {
    return rune_go_read_secret(service, account, token, runeGoSecret);
}
*/
import "C"

import (
	"errors"
	"runtime/cgo"
	"strings"
	"unsafe"
)

// CredentialStore selects a service in Rune's system credential store.
// The operations block and can prompt the user. Call them on a worker goroutine.
type CredentialStore struct{ Service string }

// Persistent reports whether Rune selected the system backend. In headless
// mode or with RUNE_CREDENTIALS=memory, all calls use process-local storage.
func (CredentialStore) Persistent() bool { return bool(C.rune_go_persistent_credentials()) }

func (s CredentialStore) with(account string, op func(service, name *C.char) error) error {
	if s.Service == "" || account == "" || strings.IndexByte(s.Service, 0) >= 0 || strings.IndexByte(account, 0) >= 0 {
		return errors.New("rune: invalid credential service or account")
	}
	service, name := C.CString(s.Service), C.CString(account)
	defer C.free(unsafe.Pointer(service))
	defer C.free(unsafe.Pointer(name))
	return op(service, name)
}

//export runeGoSecret
func runeGoSecret(token C.uintptr_t, data *C.uchar, size C.size_t) {
	out := cgo.Handle(token).Value().(*[]byte)
	*out = C.GoBytes(unsafe.Pointer(data), C.int(size))
}

// Read returns a fresh copy of the secret, or nil and no error when absent.
func (s CredentialStore) Read(account string) ([]byte, error) {
	var secret []byte
	err := s.with(account, func(service, name *C.char) error {
		token := cgo.NewHandle(&secret)
		defer token.Delete()
		return result(C.readSecret(service, name, C.uintptr_t(token)))
	})
	return secret, err
}

// Write replaces only this account's secret. Rune borrows the slice until return.
func (s CredentialStore) Write(account string, secret []byte) error {
	return s.with(account, func(service, name *C.char) error {
		data := (*C.uchar)(unsafe.Pointer(unsafe.SliceData(secret)))
		return result(C.rune_go_write_secret(service, name, data, C.size_t(len(secret))))
	})
}

// Delete removes an account if present.
func (s CredentialStore) Delete(account string) error {
	return s.with(account, func(service, name *C.char) error {
		return result(C.rune_go_delete_secret(service, name))
	})
}
