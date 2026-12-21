//go:build cgo && ios

#import <Foundation/Foundation.h>
#include <string.h>

// In the simulator kern.osproductversion belongs to the Mac, not the runtime.
char *runeIOSRelease(void) {
    @autoreleasepool {
        NSOperatingSystemVersion version = NSProcessInfo.processInfo.operatingSystemVersion;
        NSString *release = [NSString stringWithFormat:@"%ld.%ld", (long)version.majorVersion,
                             (long)version.minorVersion];
        if (version.patchVersion) {
            release = [release stringByAppendingFormat:@".%ld", (long)version.patchVersion];
        }
        return strdup(release.UTF8String);
    }
}
