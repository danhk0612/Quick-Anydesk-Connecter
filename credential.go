//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

func saveAPIKey(provider, key string) error {
	key = normalizeAPIKeyInput(key)
	if key == "" {
		return fmt.Errorf("%s", currentMessages().errAIKeyEmpty)
	}
	target, _ := syscall.UTF16PtrFromString("QuickAnydeskConnect/" + provider)
	username, _ := syscall.UTF16PtrFromString("Quick Anydesk Connect")
	blob := []byte(key)

	cred := credential{
		Type:               CRED_TYPE_GENERIC,
		TargetName:         target,
		CredentialBlobSize: uint32(len(blob)),
		Persist:            CRED_PERSIST_LOCAL_MACHINE,
		UserName:           username,
	}
	if len(blob) > 0 {
		cred.CredentialBlob = &blob[0]
	}

	r, _, err := procCredWriteW.Call(uintptr(unsafe.Pointer(&cred)), 0)
	if r == 0 {
		return fmt.Errorf(currentMessages().errCredentialSave, err)
	}
	return nil
}

func loadAPIKey(provider string) (string, error) {
	target, _ := syscall.UTF16PtrFromString("QuickAnydeskConnect/" + provider)
	var pCred uintptr
	r, _, err := procCredReadW.Call(
		uintptr(unsafe.Pointer(target)),
		CRED_TYPE_GENERIC,
		0,
		uintptr(unsafe.Pointer(&pCred)),
	)
	if r == 0 {
		if errno, ok := err.(syscall.Errno); ok && errno == 1168 { // ERROR_NOT_FOUND
			return "", nil
		}
		return "", fmt.Errorf(currentMessages().errCredentialRead, err)
	}
	defer procCredFree.Call(pCred)

	cred := (*credential)(unsafe.Pointer(pCred))
	if cred.CredentialBlobSize == 0 || cred.CredentialBlob == nil {
		return "", nil
	}
	data := unsafe.Slice(cred.CredentialBlob, int(cred.CredentialBlobSize))
	return normalizeAPIKeyInput(string(append([]byte(nil), data...))), nil
}
