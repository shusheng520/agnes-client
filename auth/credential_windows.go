package auth

import (
	"encoding/json"
	"fmt"
	"syscall"
	"unsafe"
)

var (
	advapi32          = syscall.NewLazyDLL("advapi32.dll")
	procCredRead      = advapi32.NewProc("CredReadW")
	procCredFree      = advapi32.NewProc("CredFree")
	procCredWrite     = advapi32.NewProc("CredWriteW")
	procCredDelete    = advapi32.NewProc("CredDeleteW")
)

const (
	credTypeGeneric = 1
)

type credential struct {
	Flags              uint32
	Type               uint32
	TargetName         *uint16
	Comment            *uint16
	LastWritten        syscall.Filetime
	CredentialBlobSize uint32
	CredentialBlob     *byte
	Persist            uint32
	AttributeCount     uint32
	Attributes         uintptr
	TargetAlias        *uint16
	UserName           *uint16
}

type AgnesCredential struct {
	AgnesAPIKey string `json:"AGNES_AI_API_KEY"`
	APIKeys     map[string]string
}

func ReadAgnesCredential() (*AgnesCredential, error) {
	target, _ := syscall.UTF16PtrFromString("secrets.agnes")
	var credPtr uintptr
	ret, _, err := procCredRead.Call(
		uintptr(unsafe.Pointer(target)),
		credTypeGeneric,
		0,
		uintptr(unsafe.Pointer(&credPtr)),
	)
	if ret == 0 {
		return nil, fmt.Errorf("CredRead failed: %v", err)
	}
	defer procCredFree.Call(credPtr)

	cred := (*credential)(unsafe.Pointer(credPtr))
	blob := make([]byte, cred.CredentialBlobSize)
	copy(blob, unsafe.Slice(cred.CredentialBlob, cred.CredentialBlobSize))

	var raw map[string]string
	if err := json.Unmarshal(blob, &raw); err != nil {
		return nil, fmt.Errorf("parse credential JSON: %w", err)
	}

	ac := &AgnesCredential{
		AgnesAPIKey: raw["AGNES_AI_API_KEY"],
		APIKeys:     make(map[string]string),
	}
	for k, v := range raw {
		ac.APIKeys[k] = v
	}
	return ac, nil
}

func WriteAgnesCredential(data map[string]string) error {
	blob, err := json.Marshal(data)
	if err != nil {
		return err
	}

	target, _ := syscall.UTF16PtrFromString("secrets.agnes")
	user, _ := syscall.UTF16PtrFromString("secrets")

	cred := credential{
		Type:               credTypeGeneric,
		TargetName:         target,
		UserName:           user,
		CredentialBlobSize: uint32(len(blob)),
		CredentialBlob:     &blob[0],
		Persist:            2, // CRED_PERSIST_LOCAL_MACHINE
	}

	ret, _, err := procCredWrite.Call(
		uintptr(unsafe.Pointer(&cred)),
		0,
	)
	if ret == 0 {
		return fmt.Errorf("CredWrite failed: %v", err)
	}
	return nil
}
