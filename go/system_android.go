//go:build cgo && android

package rune

/*
#include <sys/system_properties.h>
#include <string.h>

enum { runeGoPropertySize = 256 };

#if __ANDROID_API__ >= 26
static void readProperty(void *dest, const char *key, const char *value, uint32_t serial) {
	strlcpy(dest, value, runeGoPropertySize);
}
#endif

static void systemProperty(const char *key, char *dest) {
#if __ANDROID_API__ >= 26
	const prop_info *info = __system_property_find(key);
	if (info) __system_property_read_callback(info, readProperty, dest);
#else
	__system_property_get(key, dest);
#endif
}

static void systemInfo(char *release, char *model) {
	systemProperty("ro.build.version.release", release);
	systemProperty("ro.product.model", model);
}
*/
import "C"

func hostSystem() (string, string) {
	var release, model [C.runeGoPropertySize]C.char
	C.systemInfo(&release[0], &model[0])
	return C.GoString(&release[0]), C.GoString(&model[0])
}
