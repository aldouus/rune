//go:build ios && cgo

#import <AVFoundation/AVFoundation.h>
#import <UIKit/UIKit.h>
#include "_cgo_export.h"

// Serialize permission callbacks, capture and teardown. The native buffer
// stays locked only until Go has copied a single luminance plane.
@interface RuneGrayCamera : NSObject <AVCaptureVideoDataOutputSampleBufferDelegate> {
    dispatch_queue_t queue;
    uint64_t request;
    AVCaptureSession *session;
    AVCaptureVideoDataOutput *output;
    double previous;
    int rotation;
}
- (void)setRequest:(uint64_t)token start:(BOOL)start;
@end

@implementation RuneGrayCamera

- (instancetype)init {
    if ((self = [super init])) {
        queue = dispatch_queue_create("dev.rune.camera", DISPATCH_QUEUE_SERIAL);
        [[NSNotificationCenter defaultCenter] addObserver:self selector:@selector(background:)
            name:UIApplicationDidEnterBackgroundNotification object:nil];
    }
    return self;
}

- (void)close {
    request = 0;
    previous = 0;
    if (!session) return;
    [[NSNotificationCenter defaultCenter] removeObserver:self
        name:AVCaptureSessionRuntimeErrorNotification object:session];
    [output setSampleBufferDelegate:nil queue:nil];
    [session stopRunning];
    [output release];
    [session release];
    output = nil;
    session = nil;
}

- (void)fail:(BOOL)denied {
    if (request) runeMediaCameraError(request, denied);
    [self close];
}

- (void)failed:(NSNotification *)event {
    dispatch_async(queue, ^{
        if (self->session == event.object) [self fail:NO];
    });
}

- (void)background:(NSNotification *)event {
    dispatch_async(queue, ^{ [self fail:NO]; });
}

- (void)open {
    AVCaptureDevice *device = [AVCaptureDevice defaultDeviceWithDeviceType:AVCaptureDeviceTypeBuiltInWideAngleCamera
        mediaType:AVMediaTypeVideo position:AVCaptureDevicePositionBack];
    AVCaptureDeviceInput *input = device ? [AVCaptureDeviceInput deviceInputWithDevice:device error:NULL] : nil;
    session = [[AVCaptureSession alloc] init];
    if (!input || ![session canAddInput:input]) {
        [self fail:NO];
        return;
    }
    [session addInput:input];
    if ([session canSetSessionPreset:AVCaptureSessionPreset1280x720]) {
        session.sessionPreset = AVCaptureSessionPreset1280x720;
    }
    output = [[AVCaptureVideoDataOutput alloc] init];
    if (![session canAddOutput:output]) {
        [self fail:NO];
        return;
    }
    output.alwaysDiscardsLateVideoFrames = YES;
    output.videoSettings = @{(id)kCVPixelBufferPixelFormatTypeKey: @(kCVPixelFormatType_420YpCbCr8BiPlanarFullRange)};
    [output setSampleBufferDelegate:self queue:queue];
    [session addOutput:output];
    AVCaptureConnection *connection = [output connectionWithMediaType:AVMediaTypeVideo];
    rotation = 90;
    if (@available(iOS 17.0, *)) {
        if ([connection isVideoRotationAngleSupported:90]) {
            connection.videoRotationAngle = 90;
            rotation = 0;
        }
    }
    [[NSNotificationCenter defaultCenter] addObserver:self selector:@selector(failed:)
        name:AVCaptureSessionRuntimeErrorNotification object:session];
    [session startRunning];
    if (!session.isRunning) [self fail:NO];
}

- (void)setRequest:(uint64_t)token start:(BOOL)start {
    dispatch_async(queue, ^{
        if (!start) {
            if (self->request == token) [self close];
            return;
        }
        [self close];
        self->request = token;
        [AVCaptureDevice requestAccessForMediaType:AVMediaTypeVideo completionHandler:^(BOOL granted) {
            dispatch_async(self->queue, ^{
                if (self->request != token) return;
                if (granted) [self open];
                else [self fail:YES];
            });
        }];
    });
}

- (void)captureOutput:(AVCaptureOutput *)sender didOutputSampleBuffer:(CMSampleBufferRef)sample
       fromConnection:(AVCaptureConnection *)connection {
    double now = CMTimeGetSeconds(CMSampleBufferGetPresentationTimeStamp(sample));
    if (sender != output || !request || (previous > 0 && now - previous < .16)) return;
    CVPixelBufferRef buffer = CMSampleBufferGetImageBuffer(sample);
    if (!buffer || CVPixelBufferGetPlaneCount(buffer) == 0) return;
    if (CVPixelBufferLockBaseAddress(buffer, kCVPixelBufferLock_ReadOnly) != kCVReturnSuccess) return;
    size_t width = CVPixelBufferGetWidthOfPlane(buffer, 0);
    size_t height = CVPixelBufferGetHeightOfPlane(buffer, 0);
    size_t stride = CVPixelBufferGetBytesPerRowOfPlane(buffer, 0);
    if (width <= 4096 && height <= 4096 && stride <= 8192) {
        previous = now;
        runeMediaCameraFrame(request, (int)width, (int)height, (int)stride, rotation,
            CVPixelBufferGetBaseAddressOfPlane(buffer, 0), (int)(stride * height));
    }
    CVPixelBufferUnlockBaseAddress(buffer, kCVPixelBufferLock_ReadOnly);
}

@end

int runeMediaSetCamera(uint64_t token, int start) {
    @autoreleasepool {
        if (![[NSBundle mainBundle] objectForInfoDictionaryKey:@"NSCameraUsageDescription"]) return 0;
        static RuneGrayCamera *camera;
        static dispatch_once_t once;
        dispatch_once(&once, ^{ camera = [[RuneGrayCamera alloc] init]; });
        [camera setRequest:token start:start != 0];
        return 1;
    }
}
