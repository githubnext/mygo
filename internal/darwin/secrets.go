//go:build darwin && !ios

package darwin

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/egoist/mygo/internal/platform"
)

// secrets keeps secrets as generic passwords of the login Keychain, the
// service and account as keytar does. It uses the file-based keychain:
// the data protection one needs a signed app with a keychain-access-groups
// entitlement (unsigned builds get errSecMissingEntitlement).
type secrets struct{}

const (
	errSecItemNotFound  = -25300
	errSecDuplicateItem = -25299
)

// The Security framework, loaded with the first secret.
var keychain = sync.OnceValue(func() *keychainAPI {
	lib, err := purego.Dlopen("/System/Library/Frameworks/Security.framework/Security", purego.RTLD_GLOBAL|purego.RTLD_NOW)
	if err != nil {
		return &keychainAPI{err: fmt.Errorf("cannot load the Security framework: %w", err)}
	}
	k := &keychainAPI{
		add:     mustDlsym(lib, "SecItemAdd"),
		copy:    mustDlsym(lib, "SecItemCopyMatching"),
		update:  mustDlsym(lib, "SecItemUpdate"),
		delete:  mustDlsym(lib, "SecItemDelete"),
		message: mustDlsym(lib, "SecCopyErrorMessageString"),
	}
	k.class = constString(lib, "kSecClass")
	k.genericPassword = constString(lib, "kSecClassGenericPassword")
	k.service = constString(lib, "kSecAttrService")
	k.account = constString(lib, "kSecAttrAccount")
	k.label = constString(lib, "kSecAttrLabel")
	k.valueData = constString(lib, "kSecValueData")
	k.returnData = constString(lib, "kSecReturnData")
	k.matchLimit = constString(lib, "kSecMatchLimit")
	k.matchLimitOne = constString(lib, "kSecMatchLimitOne")
	k.cfTrue = constString(libCF, "kCFBooleanTrue")
	// For the calls that must show no UI (SecretNoUI): a query that fails rather than asks, and, for the file
	// keychains' own dialogs ("Keychain Not Found", unlocking), user interaction off around the call. Both may be
	// missing on some macOS; the call then goes as it is.
	k.useAuthUI = constString(lib, "kSecUseAuthenticationUI")
	k.useAuthUIFail = constString(lib, "kSecUseAuthenticationUIFail")
	k.getInteraction, _ = purego.Dlsym(lib, "SecKeychainGetUserInteractionAllowed")
	k.setInteraction, _ = purego.Dlsym(lib, "SecKeychainSetUserInteractionAllowed")
	return k
})

type keychainAPI struct {
	err                                error
	add, copy, update, delete, message uintptr
	class, genericPassword             id
	service, account, label            id
	valueData, returnData              id
	matchLimit, matchLimitOne, cfTrue  id
	useAuthUI, useAuthUIFail           id
	getInteraction, setInteraction     uintptr
}

// interactionMu serializes the calls that turn user interaction off: the setting is the process's.
var interactionMu sync.Mutex

// quietly runs f, a call on the keychain, with no UI when noUI: user interaction off for its length, put back after.
func (k *keychainAPI) quietly(noUI bool, f func()) {
	if !noUI || k.setInteraction == 0 || k.getInteraction == 0 {
		f()
		return
	}
	interactionMu.Lock()
	defer interactionMu.Unlock()
	var was uint8 = 1
	purego.SyscallN(k.getInteraction, uintptr(unsafe.Pointer(&was)))
	purego.SyscallN(k.setInteraction, 0)
	defer purego.SyscallN(k.setInteraction, uintptr(was))
	f()
}

// query returns an autoreleased dictionary that finds the item of service
// and account.
func (k *keychainAPI) query(service, account string, noUI bool) id {
	q := send(class("NSMutableDictionary"), "dictionary")
	set := func(key, v id) { send(q, "setObject:forKey:", uintptr(v), uintptr(key)) }
	set(k.class, k.genericPassword)
	set(k.service, nsString(service))
	set(k.account, nsString(account))
	if noUI && k.useAuthUI != 0 && k.useAuthUIFail != 0 {
		set(k.useAuthUI, k.useAuthUIFail)
	}
	return q
}

// status converts an OSStatus into an error with the system's message.
func (k *keychainAPI) status(op string, s int32) error {
	switch s {
	case 0:
		return nil
	case errSecItemNotFound:
		return platform.ErrSecretNotFound
	}
	msg := ""
	if str, _, _ := purego.SyscallN(k.message, uintptr(s), 0); str != 0 {
		msg = goString(id(str))
		cfRelease(str)
	}
	if msg == "" {
		msg = "unknown error"
	}
	return fmt.Errorf("keychain: %s: %s (OSStatus %d)", op, msg, s)
}

func osStatus(r uintptr) int32 { return int32(uint32(r)) }

func (secrets) SetSecret(service, account string, secret []byte) error {
	return setSecret(service, account, secret, false)
}

// SetSecretNoUI is SetSecret with no UI: where the keychain would ask (no keychain, a locked one), it fails.
func (secrets) SetSecretNoUI(service, account string, secret []byte) error {
	return setSecret(service, account, secret, true)
}

func setSecret(service, account string, secret []byte, noUI bool) (err error) {
	k := keychain()
	if k.err != nil {
		return k.err
	}
	k.quietly(noUI, func() {
		withPool(func() {
			data := nsData(secret)
			update := send(class("NSMutableDictionary"), "dictionary")
			send(update, "setObject:forKey:", uintptr(data), uintptr(k.valueData))
			r, _, _ := purego.SyscallN(k.update, uintptr(k.query(service, account, noUI)), uintptr(update))
			if s := osStatus(r); s != errSecItemNotFound {
				err = k.status("update", s)
				return
			}
			add := k.query(service, account, noUI)
			send(add, "setObject:forKey:", uintptr(data), uintptr(k.valueData))
			send(add, "setObject:forKey:", uintptr(nsString(service)), uintptr(k.label))
			r, _, _ = purego.SyscallN(k.add, uintptr(add), 0)
			if s := osStatus(r); s == errSecDuplicateItem {
				// Added by another thread or process since the update.
				r, _, _ = purego.SyscallN(k.update, uintptr(k.query(service, account, noUI)), uintptr(update))
				err = k.status("update", osStatus(r))
			} else {
				err = k.status("add", s)
			}
		})
	})
	return err
}

func (secrets) Secret(service, account string) ([]byte, error) {
	return getSecret(service, account, false)
}

// SecretNoUI is Secret with no UI: where the keychain would ask (to unlock it, to let this app read an item another
// made), it fails.
func (secrets) SecretNoUI(service, account string) ([]byte, error) {
	return getSecret(service, account, true)
}

func getSecret(service, account string, noUI bool) (secret []byte, err error) {
	k := keychain()
	if k.err != nil {
		return nil, k.err
	}
	k.quietly(noUI, func() {
		withPool(func() {
			q := k.query(service, account, noUI)
			send(q, "setObject:forKey:", uintptr(k.cfTrue), uintptr(k.returnData))
			send(q, "setObject:forKey:", uintptr(k.matchLimitOne), uintptr(k.matchLimit))
			var data uintptr
			r, _, _ := purego.SyscallN(k.copy, uintptr(q), uintptr(unsafe.Pointer(&data)))
			if err = k.status("read", osStatus(r)); err != nil {
				return
			}
			if data == 0 {
				err = errors.New("keychain: read: no data")
				return
			}
			secret = goBytes(id(data))
			if secret == nil {
				secret = []byte{}
			}
			cfRelease(data)
		})
	})
	return secret, err
}

func (secrets) DeleteSecret(service, account string) (err error) {
	k := keychain()
	if k.err != nil {
		return k.err
	}
	withPool(func() {
		r, _, _ := purego.SyscallN(k.delete, uintptr(k.query(service, account, false)))
		if err = k.status("delete", osStatus(r)); errors.Is(err, platform.ErrSecretNotFound) {
			err = nil
		}
	})
	return err
}
