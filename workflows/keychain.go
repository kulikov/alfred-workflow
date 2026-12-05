package workflows

/*
#cgo LDFLAGS: -framework CoreFoundation -framework Security
#include <stdlib.h>
#include <string.h>
#include <CoreFoundation/CoreFoundation.h>
#include <Security/Security.h>

static OSStatus readGenericPassword(const char *service, const char *account, char **out, long *outLen) {
	CFStringRef s = CFStringCreateWithCString(NULL, service, kCFStringEncodingUTF8);
	CFStringRef a = CFStringCreateWithCString(NULL, account, kCFStringEncodingUTF8);
	const void *keys[] = {kSecClass, kSecAttrService, kSecAttrAccount, kSecReturnData, kSecMatchLimit};
	const void *vals[] = {kSecClassGenericPassword, s, a, kCFBooleanTrue, kSecMatchLimitOne};
	CFDictionaryRef query = CFDictionaryCreate(NULL, keys, vals, 5, &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);

	CFTypeRef result = NULL;
	OSStatus status = SecItemCopyMatching(query, &result);
	CFRelease(query);
	CFRelease(s);
	CFRelease(a);
	if (status != errSecSuccess) {
		return status;
	}

	CFDataRef data = (CFDataRef)result;
	*outLen = CFDataGetLength(data);
	*out = malloc(*outLen);
	memcpy(*out, CFDataGetBytePtr(data), *outLen);
	CFRelease(result);
	return status;
}
*/
import "C"

import (
	"fmt"
	"unsafe"
)

func readKeychainPassword(service, account string) (string, error) {
	cService := C.CString(service)
	defer C.free(unsafe.Pointer(cService))
	cAccount := C.CString(account)
	defer C.free(unsafe.Pointer(cAccount))

	var out *C.char
	var outLen C.long
	if status := C.readGenericPassword(cService, cAccount, &out, &outLen); status != C.errSecSuccess {
		return "", fmt.Errorf("keychain item %s/%s: OSStatus %d", service, account, int(status))
	}
	defer C.free(unsafe.Pointer(out))

	return C.GoStringN(out, C.int(outLen)), nil
}
