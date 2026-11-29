package vcredist

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// runtimeKey is the registry key the Redistributable records its version
// in, documented at
// https://learn.microsoft.com/cpp/windows/redistributing-visual-cpp-files.
const runtimeKey = `SOFTWARE\Microsoft\VisualStudio\14.0\VC\Runtimes\X64`

// Installed returns the installed runtime version, if any.
func Installed() (Version, bool) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, runtimeKey, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if err != nil {
		return Version{}, false
	}
	defer k.Close()
	if on, _, err := k.GetIntegerValue("Installed"); err != nil || on != 1 {
		return Version{}, false
	}
	var v Version
	v.Major, _, _ = k.GetIntegerValue("Major")
	v.Minor, _, _ = k.GetIntegerValue("Minor")
	v.Build, _, _ = k.GetIntegerValue("Bld")
	return v, true
}

// Missing reports whether no sufficient runtime is installed. The check
// reads two registry values and the presence of the runtime library, so it
// can run before every start of OBS.
func Missing() bool {
	v, ok := Installed()
	if !ok || !v.Sufficient() {
		return true
	}
	sys, err := windows.GetSystemDirectory()
	if err != nil {
		return false
	}
	_, err = os.Stat(filepath.Join(sys, "vcruntime140_1.dll"))
	return err != nil
}

var (
	crypt32              = windows.NewLazySystemDLL("crypt32.dll")
	procCryptMsgGetParam = crypt32.NewProc("CryptMsgGetParam")
	procCryptMsgClose    = crypt32.NewProc("CryptMsgClose")
)

const cmsgSignerCertInfoParam = 7

// Verify checks that the file at path carries a valid Authenticode
// signature that Windows trusts and that its signer is Microsoft
// Corporation.
func Verify(path string) error {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	data := &windows.WinTrustData{
		Size:             uint32(unsafe.Sizeof(windows.WinTrustData{})),
		UIChoice:         windows.WTD_UI_NONE,
		RevocationChecks: windows.WTD_REVOKE_NONE,
		UnionChoice:      windows.WTD_CHOICE_FILE,
		StateAction:      windows.WTD_STATEACTION_VERIFY,
		FileOrCatalogOrBlobOrSgnrOrCert: unsafe.Pointer(&windows.WinTrustFileInfo{ //nolint:gosec // G103: pointer for a Windows API call
			Size:     uint32(unsafe.Sizeof(windows.WinTrustFileInfo{})),
			FilePath: p,
		}),
	}
	verifyErr := windows.WinVerifyTrustEx(windows.InvalidHWND, &windows.WINTRUST_ACTION_GENERIC_VERIFY_V2, data)
	data.StateAction = windows.WTD_STATEACTION_CLOSE
	_ = windows.WinVerifyTrustEx(windows.InvalidHWND, &windows.WINTRUST_ACTION_GENERIC_VERIFY_V2, data)
	if verifyErr != nil {
		return fmt.Errorf("%w: %w", ErrUntrusted, verifyErr)
	}
	signer, err := signerName(p)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUntrusted, err)
	}
	if !strings.EqualFold(signer, "Microsoft Corporation") {
		return fmt.Errorf("%w: signed by %q", ErrUntrusted, signer)
	}
	return nil
}

// signerName returns the display name of the certificate that made the
// primary signature of the file: the signer info of the embedded PKCS #7
// message identifies the certificate by issuer and serial number, which
// CertFindCertificateInStore looks up in the certificates of the message.
func signerName(path *uint16) (string, error) {
	var encoding, contentType, formatType uint32
	var store, msg windows.Handle
	err := windows.CryptQueryObject(windows.CERT_QUERY_OBJECT_FILE, unsafe.Pointer(path), //nolint:gosec // G103: pointer for a Windows API call
		windows.CERT_QUERY_CONTENT_FLAG_PKCS7_SIGNED_EMBED, windows.CERT_QUERY_FORMAT_FLAG_BINARY, 0,
		&encoding, &contentType, &formatType, &store, &msg, nil)
	if err != nil {
		return "", err
	}
	defer windows.CertCloseStore(store, 0)     //nolint:errcheck // nothing to do on failure
	defer procCryptMsgClose.Call(uintptr(msg)) //nolint:errcheck // nothing to do on failure

	var size uint32
	if r, _, err := procCryptMsgGetParam.Call(uintptr(msg), cmsgSignerCertInfoParam, 0, 0, uintptr(unsafe.Pointer(&size))); r == 0 { //nolint:gosec // G103: pointer for a Windows API call
		return "", err
	}
	if size == 0 {
		return "", errors.New("no signer")
	}
	buf := make([]byte, size)
	if r, _, err := procCryptMsgGetParam.Call(uintptr(msg), cmsgSignerCertInfoParam, 0,
		uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size))); r == 0 { //nolint:gosec // G103: pointer for a Windows API call
		return "", err
	}
	cert, err := windows.CertFindCertificateInStore(store, encoding, 0, windows.CERT_FIND_SUBJECT_CERT, unsafe.Pointer(&buf[0]), nil) //nolint:gosec // G103: pointer for a Windows API call
	if err != nil {
		return "", err
	}
	defer windows.CertFreeCertificateContext(cert) //nolint:errcheck // nothing to do on failure

	name := make([]uint16, 256)
	n := windows.CertGetNameString(cert, windows.CERT_NAME_SIMPLE_DISPLAY_TYPE, 0, nil, &name[0], uint32(len(name)))
	if n <= 1 {
		return "", errors.New("signer without name")
	}
	return windows.UTF16ToString(name[:n]), nil
}

// Lock opens path so that no other process can change, rename or delete it
// until the returned function is called. The installer is locked before
// it is verified and stays locked while it runs, so the file that runs is
// the file that was verified.
func Lock(path string) (func(), error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(p, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil,
		windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, err
	}
	return func() { _ = windows.CloseHandle(h) }, nil
}
