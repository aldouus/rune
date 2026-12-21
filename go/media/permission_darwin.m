//go:build darwin && cgo

#import <AVFoundation/AVFoundation.h>
#import <Foundation/Foundation.h>
#import <TargetConditionals.h>
#include "_cgo_export.h"

int runeMediaAskMicrophone(uint64_t token) {
    @autoreleasepool {
        if (![[NSBundle mainBundle] objectForInfoDictionaryKey:@"NSMicrophoneUsageDescription"]) return 0;
        dispatch_async(dispatch_get_main_queue(), ^{
            [AVCaptureDevice requestAccessForMediaType:AVMediaTypeAudio completionHandler:^(BOOL granted) {
                runeMediaMicrophoneResult(token, granted);
            }];
        });
        return 1;
    }
}

#if !TARGET_OS_IOS
int runeMediaSetCamera(uint64_t id, int start) { return 0; }
#endif
