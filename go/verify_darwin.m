//go:build cgo && darwin

#import <Foundation/Foundation.h>
#import <LocalAuthentication/LocalAuthentication.h>
#import <TargetConditionals.h>

extern void runeGoPresence(uintptr_t, uint8_t);

static uint8_t verificationError(NSError *error) {
    if (![error.domain isEqualToString:LAErrorDomain]) return 5;
    switch (error.code) {
        case LAErrorBiometryNotAvailable: return 1;
        case LAErrorPasscodeNotSet:
        case LAErrorBiometryNotEnrolled: return 2;
        case LAErrorSystemCancel:
        case LAErrorUserCancel:
        case LAErrorUserFallback:
        case LAErrorAppCancel: return 3;
        case LAErrorBiometryLockout: return 4;
        default: return 5;
    }
}

// The context owns one evaluation. Invalidation completes a pending evaluation
// with an error, so the reply also releases the Go handle on window closure.
void *runeAppleVerify(const char *reason, bool fallback, uintptr_t token) {
    @autoreleasepool {
        LAContext *context = [[LAContext alloc] init];
        NSString *prompt = [NSString stringWithUTF8String:reason];
        LAPolicy policy = fallback ? LAPolicyDeviceOwnerAuthentication
                                   : LAPolicyDeviceOwnerAuthenticationWithBiometrics;
        NSError *error = nil;
        if (!prompt.length || ![context canEvaluatePolicy:policy error:&error]) {
            runeGoPresence(token, verificationError(error));
            [context release];
            return NULL;
        }
#if TARGET_OS_IOS
        if (context.biometryType == LABiometryTypeFaceID &&
            ![[NSBundle mainBundle] objectForInfoDictionaryKey:@"NSFaceIDUsageDescription"]) {
            runeGoPresence(token, 1);
            [context release];
            return NULL;
        }
#endif
        if (!fallback) context.localizedFallbackTitle = @"";
        [context evaluatePolicy:policy localizedReason:prompt reply:^(BOOL ok, NSError *failure) {
            runeGoPresence(token, ok ? 0 : verificationError(failure));
        }];
        return context;
    }
}

void runeAppleEndVerification(void *value) {
    @autoreleasepool {
        LAContext *context = (LAContext *)value;
        [context invalidate];
        [context release];
    }
}
