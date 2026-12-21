//! Android AAudio (API 26). One worker owns each native stream from start to
//! close. Bounded reads and writes let teardown join both workers without
//! racing AAudioStream_close against an active callback or a blocked read.
#![allow(unsafe_code)]

use super::ring::StreamRings;
use super::worker::{DeviceFactory, Signal, VoiceDevice};
use super::{ValidatedSpec, VoiceError};
use std::ffi::{CStr, c_void};
use std::ptr::{self, NonNull};
use std::sync::Arc;
use std::sync::atomic::{AtomicBool, Ordering};
use std::thread::{self, JoinHandle};

pub(super) const IS_SUPPORTED: bool = true;

pub(super) fn preflight() -> Result<(), VoiceError> {
    // Android requires the host Activity to request RECORD_AUDIO before start.
    Ok(())
}

pub(super) fn device_factory() -> DeviceFactory {
    Box::new(|spec, rings, signal| {
        Box::new(Device {
            spec,
            rings,
            signal,
            streams: None,
        })
    })
}

struct Device {
    spec: ValidatedSpec,
    rings: Arc<StreamRings>,
    signal: Signal,
    streams: Option<[Pump; 2]>,
}

impl VoiceDevice for Device {
    fn start(&mut self) -> Result<(), String> {
        if self.streams.is_none() {
            self.streams = Some([self.open(Direction::Input)?, self.open(Direction::Output)?]);
        }
        Ok(())
    }

    fn stop(&mut self) {
        self.streams = None;
    }

    fn rebuild(&mut self) -> Result<(), String> {
        self.stop();
        self.start()
    }

    fn set_muted(&mut self, _muted: bool) {
        // The input worker reads the shared mute flag for every buffer.
    }

    fn set_echo_cancellation(&mut self, enabled: bool) {
        if self.spec.echo_cancellation != enabled {
            self.spec.echo_cancellation = enabled;
            if self.streams.is_some() {
                self.signal.device_changed();
            }
        }
    }

    fn dispose(&mut self) {
        self.stop();
    }
}

#[derive(Clone, Copy, PartialEq)]
#[repr(i32)]
enum Direction {
    Output = 0,
    Input = 1,
}

impl Device {
    fn open(&self, direction: Direction) -> Result<Pump, String> {
        let stream = Stream::open(&self.spec, direction)?;
        let stop = Arc::new(AtomicBool::new(false));
        let shutdown = Arc::clone(&stop);
        let rings = Arc::clone(&self.rings);
        let signal = self.signal.clone();
        let name = match direction {
            Direction::Input => "rune-mic",
            Direction::Output => "rune-speaker",
        };
        let worker = thread::Builder::new()
            .name(name.into())
            .spawn(move || {
                if stream.run(direction, &rings, &shutdown).is_err()
                    && !shutdown.load(Ordering::Acquire)
                {
                    signal.device_changed();
                }
            })
            .map_err(|e| e.to_string())?;
        Ok(Pump {
            stop,
            worker: Some(worker),
        })
    }
}

struct Pump {
    stop: Arc<AtomicBool>,
    worker: Option<JoinHandle<()>>,
}

impl Drop for Pump {
    fn drop(&mut self) {
        self.stop.store(true, Ordering::Release);
        if let Some(worker) = self.worker.take() {
            drop(worker.join());
        }
    }
}

const PCM_FLOAT: i32 = 2;
const LOW_LATENCY: i32 = 12;
const TIMEOUT_NS: i64 = 100_000_000;

struct Stream(NonNull<c_void>);

// SAFETY: there are no callbacks. Moving a stream transfers exclusive
// ownership of all access, including stop and close, to the new thread.
unsafe impl Send for Stream {}

impl Stream {
    fn open(spec: &ValidatedSpec, direction: Direction) -> Result<Self, String> {
        let mut builder = ptr::null_mut();
        let mut stream = ptr::null_mut();
        // SAFETY: AAudio initializes the builder on success. Only this thread
        // uses it, and deletes it once on both open success and failure.
        let result = unsafe {
            check(AAudio_createStreamBuilder(&mut builder))?;
            AAudioStreamBuilder_setDirection(builder, direction as i32);
            AAudioStreamBuilder_setChannelCount(builder, i32::from(spec.channels));
            AAudioStreamBuilder_setSampleRate(builder, spec.sample_rate as i32);
            AAudioStreamBuilder_setFormat(builder, PCM_FLOAT);
            AAudioStreamBuilder_setPerformanceMode(builder, LOW_LATENCY);
            match direction {
                Direction::Input => {
                    // VOICE_COMMUNICATION enables device AEC where available.
                    // VOICE_RECOGNITION asks for unprocessed speech.
                    set_optional(
                        builder,
                        c"AAudioStreamBuilder_setInputPreset",
                        if spec.echo_cancellation { 7 } else { 6 },
                    );
                }
                Direction::Output => {
                    set_optional(builder, c"AAudioStreamBuilder_setUsage", 2); // VOICE_COMMUNICATION
                    set_optional(builder, c"AAudioStreamBuilder_setContentType", 1); // SPEECH
                }
            }
            let rc = AAudioStreamBuilder_openStream(builder, &mut stream);
            AAudioStreamBuilder_delete(builder);
            rc
        };
        check(result)?;
        let stream = Self(NonNull::new(stream).ok_or("AAudio returned no stream")?);
        let raw = stream.0.as_ptr();
        // SAFETY: the newly opened stream is exclusively owned until return.
        unsafe {
            if AAudioStream_getSampleRate(raw) != spec.sample_rate as i32
                || AAudioStream_getChannelCount(raw) != i32::from(spec.channels)
                || AAudioStream_getFormat(raw) != PCM_FLOAT
            {
                return Err("AAudio did not accept the requested voice format".into());
            }
            if direction == Direction::Output {
                AAudioStream_setBufferSizeInFrames(raw, spec.sample_rate as i32 / 25);
            }
            check(AAudioStream_requestStart(raw))?;
        }
        Ok(stream)
    }

    fn run(&self, direction: Direction, rings: &StreamRings, stop: &AtomicBool) -> Result<(), ()> {
        let frames = rings.sample_rate as usize / 100;
        let channels = usize::from(rings.channels);
        let mut buffer = vec![0.0; frames * channels];
        while !stop.load(Ordering::Acquire) {
            match direction {
                Direction::Input => {
                    // SAFETY: the stream uses this exact format and writes at
                    // most frames * channels f32 samples before returning.
                    let n = unsafe {
                        AAudioStream_read(
                            self.0.as_ptr(),
                            buffer.as_mut_ptr(),
                            frames as i32,
                            TIMEOUT_NS,
                        )
                    };
                    if n < 0 || n as usize > frames {
                        return Err(());
                    }
                    let samples = &mut buffer[..n as usize * channels];
                    if rings.muted.load(Ordering::Relaxed) {
                        samples.fill(0.0);
                    }
                    rings.push_mic(samples);
                }
                Direction::Output => {
                    let queued = rings.pop_speaker(&mut buffer);
                    buffer[queued * channels..].fill(0.0);
                    let mut offset = 0;
                    while offset < frames && !stop.load(Ordering::Acquire) {
                        let left = frames - offset;
                        // SAFETY: the slice contains left interleaved frames.
                        // AAudio reads synchronously and never retains it.
                        let n = unsafe {
                            AAudioStream_write(
                                self.0.as_ptr(),
                                buffer[offset * channels..].as_ptr(),
                                left as i32,
                                TIMEOUT_NS,
                            )
                        };
                        if n < 0 || n as usize > left {
                            return Err(());
                        }
                        let played = (n as usize).min(queued.saturating_sub(offset));
                        rings
                            .played_frames
                            .fetch_add(played as u64, Ordering::Relaxed);
                        offset += n as usize;
                    }
                }
            }
        }
        Ok(())
    }
}

fn check(rc: i32) -> Result<(), String> {
    if rc < 0 {
        Err(format!("AAudio failed ({rc})"))
    } else {
        Ok(())
    }
}

impl Drop for Stream {
    fn drop(&mut self) {
        // SAFETY: this is the unique owner. No read or write is in flight.
        unsafe {
            AAudioStream_requestStop(self.0.as_ptr());
            AAudioStream_close(self.0.as_ptr());
        }
    }
}

// These three builder options were added in Android 9 (API 28). Keep the
// library loadable on the minimum Android 8 (API 26) host.
unsafe fn set_optional(builder: *mut c_void, name: &CStr, value: i32) {
    // SAFETY: the names above are NUL-terminated symbols from libaaudio.
    let symbol = unsafe { libc::dlsym(libc::RTLD_DEFAULT, name.as_ptr()) };
    if !symbol.is_null() {
        type Setter = unsafe extern "C" fn(*mut c_void, i32);
        // SAFETY: each permitted name has the same NDK signature. The
        // caller passes a live AAudioStreamBuilder used only on this thread.
        unsafe { std::mem::transmute::<*mut c_void, Setter>(symbol)(builder, value) };
    }
}

#[link(name = "aaudio")]
unsafe extern "C" {
    fn AAudio_createStreamBuilder(builder: *mut *mut c_void) -> i32;
    fn AAudioStreamBuilder_setDirection(builder: *mut c_void, direction: i32);
    fn AAudioStreamBuilder_setChannelCount(builder: *mut c_void, channels: i32);
    fn AAudioStreamBuilder_setSampleRate(builder: *mut c_void, rate: i32);
    fn AAudioStreamBuilder_setFormat(builder: *mut c_void, format: i32);
    fn AAudioStreamBuilder_setPerformanceMode(builder: *mut c_void, mode: i32);
    fn AAudioStreamBuilder_openStream(builder: *mut c_void, stream: *mut *mut c_void) -> i32;
    fn AAudioStreamBuilder_delete(builder: *mut c_void) -> i32;
    fn AAudioStream_getSampleRate(stream: *mut c_void) -> i32;
    fn AAudioStream_getChannelCount(stream: *mut c_void) -> i32;
    fn AAudioStream_getFormat(stream: *mut c_void) -> i32;
    fn AAudioStream_setBufferSizeInFrames(stream: *mut c_void, frames: i32) -> i32;
    fn AAudioStream_requestStart(stream: *mut c_void) -> i32;
    fn AAudioStream_requestStop(stream: *mut c_void) -> i32;
    fn AAudioStream_read(stream: *mut c_void, data: *mut f32, frames: i32, timeout: i64) -> i32;
    fn AAudioStream_write(stream: *mut c_void, data: *const f32, frames: i32, timeout: i64) -> i32;
    fn AAudioStream_close(stream: *mut c_void) -> i32;
}
