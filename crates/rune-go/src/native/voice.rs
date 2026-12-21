//! Mono PCM streams. The Go owner serializes access. Rune's hardware
//! callbacks use its rings directly and never call into the Go runtime.
use super::{Error, checked};
use rune::{FakeVoice, Voice, VoiceMic, VoiceSpeaker, VoiceSpec, VoiceState};
use std::panic::{AssertUnwindSafe, catch_unwind};

struct Audio {
    control: Voice,
    mic: VoiceMic,
    speaker: VoiceSpeaker,
    fake: Option<FakeVoice>,
}

#[unsafe(no_mangle)]
extern "C" fn rune_go_voice_open(rate: u32, simulated: bool, out: &mut *mut Audio) -> Error {
    checked(|| {
        let spec = VoiceSpec::new(rate, 1);
        let fake = simulated.then(FakeVoice::new);
        let (control, mic, speaker) = match &fake {
            Some(device) => Voice::open_fake(spec, device),
            None => Voice::open(spec),
        }
        .map_err(|e| e.to_string())?;
        control.start();
        let audio = Box::new(Audio {
            control,
            mic,
            speaker,
            fake,
        });
        // Go can move the owner between OS threads, but never uses it concurrently.
        fn sendable<T: Send>(value: Box<T>) -> *mut T {
            Box::into_raw(value)
        }
        *out = sendable(audio);
        Ok(())
    })
}

#[unsafe(no_mangle)]
extern "C" fn rune_go_voice_state(audio: &Audio) -> u8 {
    catch_unwind(AssertUnwindSafe(|| match audio.control.state() {
        VoiceState::Stopped => 0,
        VoiceState::Starting | VoiceState::Rebuilding => 1,
        VoiceState::Running => 2,
        VoiceState::Interrupted => 3,
        _ => 4,
    }))
    .unwrap_or(4)
}

#[unsafe(no_mangle)]
extern "C" fn rune_go_voice_queued(audio: &Audio) -> usize {
    audio.speaker.queued_frames()
}

#[unsafe(no_mangle)]
extern "C" fn rune_go_voice_clear(audio: &mut Audio) {
    audio.speaker.clear();
}

#[unsafe(no_mangle)]
extern "C" fn rune_go_voice_mute(audio: &mut Audio, muted: bool) {
    audio.control.set_muted(muted);
    audio.mic.clear();
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_voice_read(
    audio: &mut Audio,
    data: *mut f32,
    len: usize,
    test_output: bool,
) -> usize {
    // SAFETY: the locked Go owner lends a nonempty mutable f32 slice for this call.
    let dst = unsafe { std::slice::from_raw_parts_mut(data, len) };
    if test_output {
        audio.fake.as_ref().map_or(0, |f| f.drain_speaker(dst))
    } else {
        audio.mic.read(dst)
    }
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_voice_write(
    audio: &mut Audio,
    data: *const f32,
    len: usize,
    test_input: bool,
) -> usize {
    // SAFETY: the locked Go owner lends a nonempty f32 slice for this call.
    let src = unsafe { std::slice::from_raw_parts(data, len) };
    if test_input {
        audio.fake.as_ref().map_or(0, |f| f.push_mic(src))
    } else {
        audio.speaker.push(src).unwrap_or(0)
    }
}

#[unsafe(no_mangle)]
unsafe extern "C" fn rune_go_voice_close(audio: *mut Audio) {
    // SAFETY: the Go owner returns the Box from open once, after the final call.
    drop(unsafe { Box::from_raw(audio) });
}
