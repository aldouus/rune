# Write a Rune app in Go

The [counter](example/app.go) uses one Go view on desktop, iOS, Android, and the web.
Go owns the state, navigation, and business logic.
Rust keeps the retained tree, window, layout, text, drawing, motion, accessibility, clipboard, and input methods.

## Use the prebuilt engine

In your app module, use Go 1.24 or later and a C compiler for your platform.
The Go tool pins the engine and the Go bindings to the same release.

```sh
go get -tool github.com/aldouus/rune/go/cmd/rune@v0.1.0
go tool rune run .
```

Use `go tool rune build`, `go tool rune test`, or `go tool rune vet` with the usual Go arguments.
The first command downloads one archive from [GitHub Releases](https://github.com/aldouus/rune/releases/tag/go/v0.1.0).
The tool checks its SHA-256 digest against the copy in the Go module.
It reuses the verified files in the user cache under `rune-go` for offline builds.

For packaging, `go tool rune sdk` prints the path to the host SDK.
Pass a target to get the files for a different platform.

| Target | Files |
| --- | --- |
| `darwin-arm64`, `darwin-amd64` | Static library for macOS 14 or later |
| `linux-amd64`, `windows-amd64` | Static library for GNU Linux or MinGW |
| `ios` | Rune.xcframework and Swift sources for iOS 17 or later |
| `android-arm64` | Static library, Kotlin sources, and shrinker rules for Android API 28 or later |
| `js-wasm` | WebAssembly engine, JavaScript bridge, fonts, and HTML entry point in `web/` |

Mobile apps still need the platform SDK to compile and sign the app.
For the web, add your own `app.wasm` and the matching Go `wasm_exec.js` to the web files.
Distribute the included notices with your app.

## Build the desktop example from source

Use Go 1.23 or newer, cgo, Rust, and a C compiler for the same platform.
See the [Rune build requirements](../README.md#add-it) for platform dependencies.
Start in the repository root. On macOS or Linux, run these commands.

```sh
cargo build -p rune-go
cd go
go run ./example
```

Select **Add one**. Type a name. Press Enter to change the greeting.

On x86-64 Windows, use the GNU Rust target with a matching MinGW compiler.
Run these commands in a MinGW shell with `cygpath`.

```sh
rustup target add x86_64-pc-windows-gnu
go/windows.sh
target/go-win/counter.exe
```

For your own Windows executable, include `-Wl,--stack,16777216` in `CGO_LDFLAGS`.
The unoptimized DirectX 12 startup path can exceed MinGW's default 1 MiB stack.
See [the Windows build script](windows.sh) for the complete flags.

The default cgo search path is `target/debug` in this checkout.
Use `-tags rune_custom` with `CGO_LDFLAGS="-L<directory>"` for a separate target directory or a release build.
After a Rust change, rebuild the archive and use `go run -a` or `go build -a` once.
Go cannot detect changes inside an external archive.

For a smaller native package, build the Go binding without Rune's default feature set.
The binding keeps text editing, accessibility, native pickers, vector images, voice, and headless replay.
This example enables the standard menus on macOS.

```sh
cargo build --locked -p rune-go --no-default-features --features rune/macos-standard-menus --profile release-lean
cd go
CGO_LDFLAGS="-L$PWD/../target/release-lean" go build -a -tags rune_custom -trimpath -ldflags="-s -w" -o counter ./example
```

Omit `--features rune/macos-standard-menus` on other platforms.
The `release-lean` profile optimizes for size and aborts the process on a Rust panic.
With default features disabled, Apple and Android builds use precompiled shaders.
Include `rune/wgsl-compiler` for runtime compilation on Android or `rune/metal-wgsl-compiler` on Apple platforms.
Use `--release` and link `target/release` to retain panic unwinding.

## Create an app

Use the prebuilt engine above for a new app. For local Rune development, run these commands in the app module instead.

```sh
go mod edit -require=github.com/aldouus/rune/go@v0.0.0
go mod edit -replace=github.com/aldouus/rune/go=../rune/go
```

Adjust the relative path to your checkout. Build the Rust archive there first.

Import `go/ui` to describe the view. Keep the state and event handlers in Go.

```go
package main

import (
    "log"
    "runtime"
    "strconv"

    "github.com/aldouus/rune/go"
    "github.com/aldouus/rune/go/ui"
)

func init() { runtime.LockOSThread() }

type Counter struct {
    Count int
}

func (c *Counter) Increment() { c.Count++ }

func (c *Counter) View() ui.Element {
    return ui.Column(
        ui.Text(strconv.Itoa(c.Count)).FontSize(36).Bold().Status(),
        ui.Button("Add one", c.Increment).
            Size(140, 40).Radius(8).Background("#4942c8").Color("#ffffff"),
    ).FullSize().Center().Gap(16)
}

func main() {
    c := &Counter{}
    app, err := ui.NewApp(rune.Options{Title: "Counter", Width: 320, Height: 200}, c.View)
    if err != nil {
        log.Fatal(err)
    }
    if err := rune.Run(app); err != nil {
        log.Fatal(err)
    }
}
```

Call `rune.Run` from the main goroutine on desktop.
Keep the main goroutine on the initial OS thread from `init`.
Rune owns the platform loop until the window closes.

### Update a declarative view

`ui.NewApp` calls the view once at startup and again after each handled event.
Rune sends only the changes to the retained tree. A new handler can replace the previous handler without a layout update.

- Compose views with ordinary Go functions. Modifiers return a new element. Use `list.Add(row)` to build a variable-length list.
- Return `ui.Element{}` for an optional child. The other children keep their positions.
- Use `.Named(key)` for items that can move. Each key must be unique in the current view. A key and kind preserve identity across parents.
- Use `ui.TextField("Name", &c.Name).OnSubmit(c.Submit)` to bind a string. Use `ui.Input(placeholder, value, change)` for custom editing logic.
- Use `ui.Button(label, action)` for a focusable button. Its text modifiers style the caption.

For worker updates, keep one `ui.Renderer` per window. Use its zero value.
Assign the first result of `renderer.Render(view())` to `rune.App.Initial`.
Call `renderer.Handle(event)` for input. After an event or a worker changes the model, call `renderer.Render(view())` again.
Check the error and send the patch with `host.Apply` before the next event.
Serialize model changes, rendering and dispatch. Use `renderer.ID(key)` for focus and scroll requests.

### Use the low-level patch API

Use stable numeric IDs. Send one patch for each state change.
Rune validates the operations together. A failed patch leaves the last valid tree intact.
Rune reuses unchanged subtrees without live text inputs and samples motion between commits.

| Task | Go operations |
| --- | --- |
| Build the tree | `Create`, `SetRoot`, `ClearRoot`, `SetKey`, `ClearKey` |
| Change content | `SetText`, `SetValue`, `SetProps`, `PatchProps` |
| Order children | `SetChildren`, `InsertChild`, `AppendChild`, `RemoveChild`, `MoveChild` |
| Remove nodes | `Remove`, `Clear` |
| Request layout or input | `WantRects`, `Focus`, `Blur`, `ScrollTo`, `ScrollIntoView` |

Use `Box`, `Col`, or `Row` as containers. Use `Text`, `TextInput`, `Image`, `Vector`, or `Spacer` as leaves.
`Host.ReplaceTree` accepts a nested `Tree` for a whole screen. Reuse input IDs to preserve editing state.
The binding covers the [rune-embed surface](../crates/rune-embed/src/lib.rs). Rust-only widgets need a corresponding embed operation or property.

`Props` uses [Rune property names](../crates/rune-embed/src/props.rs) and JSON values.
For example, `PatchProps(1, Props{"w": nil, "h_full": true})` clears the width and requests full height.
Omit a property to keep it. Use `false` to reset a boolean.
`SetProps` replaces all properties.

### Draw rich text, images, and paths

```go
pixels, err := rune.NewPixels(decodedImage)
if err != nil { return err }
ops := rune.Patch{
    rune.Create(20, rune.Image, rune.Props{"pixels": pixels, "image_fit": "fit", "w": 80, "h": 80}),
    rune.Create(21, rune.Vector, rune.Props{"w": 20, "h": 20, "paths": []rune.Path{
        {D: "M4 12L10 18L20 6", Stroke: "#28bc60", Width: 2},
    }}),
    rune.Create(22, rune.Text, rune.Props{"wrap_text": true, "spans": []rune.Span{
        {Text: "Read ", Weight: 600},
        {Text: "more", Link: "details", Color: "#3694ff"},
    }}),
}
```

Pass a Go `image.Image` to `NewPixels` or supply tight, straight-alpha RGBA8 rows in `Pixels`.
A buffer can hold 16 MiB. Neither dimension can exceed 16,384 pixels.
Choose `fit`, `fill`, or `stretch` for `image_fit`.
Vectors use a 24 × 24 view box by default. Set `view_box` to a width and height pair to change it.
Rune paints the paths in order. A path can use a fill, a stroke, or both.
Spans inherit the parent text style. A link emits `Link` with the supplied `Target` string.
Your handler decides how to handle it. `SetText` replaces styled runs with plain text.

### Virtualize long lists

Place a `Col` with a positive `virtual_row_height` inside a scroll container.
Give each direct child a stable numeric ID. The height is an estimate in points.
Rune retains the row descriptions and only builds the visible range and a buffer.
It remembers measured heights by ID. Use `ScrollIntoView` to reveal an unmounted row.

```go
rune.Create(1, rune.Col, rune.Props{"w_full": true, "h_full": true, "scroll": "vertical", "on_scroll": true, "on_viewport": true})
rune.Create(2, rune.Col, rune.Props{"w_full": true, "virtual_row_height": 44})
```

Set `on_scroll` on the scrolling container to receive `Scroll` events.
`Event.Position.Offset` gives the scroll position in points. `Max` gives the scroll limit.
`Viewport` and `Drawn` give the target and painted sizes of the viewport.
Use `ReleaseStickBottom(list)` before a jump into scrollback and `ScrollToBottom(list, true)` to follow new rows again.
Include `KeepOnScreen(row)` in a patch that prepends items to retain the reader's position.
Use `Wheel(x, y, dx, dy)` in replay to test user scrolling.
Set `on_viewport` on the root to receive `ViewportChanged` at mount and when display settings change.
`Event.Viewport` includes the size, scale, system appearance, keyboard height, and safe area.

### Receive events

- Enable the relevant properties, such as `on_press`, `on_input`, `on_submit`, `on_focus`, or `on_hover`.
- Set `return_inserts_newline` and `wrap_text` on a multiline input for plain Return to start a new line.
- Read `Event.Pointer.Mods` on a press to handle a range selection or a modified click.
  In a replay, use `HoldModifiers(Modifiers{Shift: true})` before the click and `HoldModifiers(Modifiers{})` after it.
- Set `"gradient": [2]string{"#f97744", "#ab2908"}` for a vertical gradient. Pass `nil` to clear it in a property patch.
- For each controlled input, send `SetValue(e.ID, e.Value, e.Seq, nil)`. Rune ignores older acknowledgements.
- Pass a selection only to move it. Anchor and focus use UTF-8 byte offsets.
- Use `WantRects` or `want_rect` for layout reports. The rectangle contains x, y, width, and height in logical points.
- Handle `Error` in `OnEvent` for delayed validation failures. Encoding and transport failures return directly.

Rune calls `OnReady` after the initial frame. Start slow work in a goroutine there.
Go serializes `OnReady` and `OnEvent` outside the Rust callbacks.
Workers can call `Apply` or `ReplaceTree` and use `Done()` to detect shutdown.
Synchronize any state that workers share with handlers.

`Close` requests unmount. Later updates return `ErrClosed`.
A handler error ends the session. A full queue of 256 pending events ends it with `ErrOverflow`.
The mobile entry points return after setup and log later errors.
Rune also enforces its [tree limits](../crates/rune-embed/src/types.rs), including 100,000 nodes and 128 levels.

### Animate an update

Give the node a `motion` spring to control layout and color changes.
Use a `transition` to describe how the node enters and leaves the tree.
Ask Rune to animate the entire patch with `Animate()`. Use `Instant()` to skip motion.

```go
tile := rune.Props{
    "motion": rune.Spring{Duration: 0.3},
    "transition": rune.Transition{Fade: true, Y: 12},
    "shadow": rune.Shadow{Y: 2, Blur: 10, Color: "#00000022"},
    "press_scale": 0.97, "hover_fill": "#334455", "press_fill": "#223344",
}
// After creating the tile with these properties, move it to the right.
err := host.Apply(rune.Patch{
    rune.Animate(), rune.PatchProps(2, rune.Props{"offset": [2]float32{80, 0}}),
})
```

Offsets use logical points. Use `scale` for uniform scaling and `rotate` for rotation in radians.
The spring duration uses seconds. Set bounce between -1 and 1, excluding the endpoints.
Rune handles intermediate frames and reduced motion. The Go app sends only the target.

### Register native menu commands

Set `App.Menu` before launch. Each item needs a unique ID and a title.
Use a top-level menu such as `File` or `View`. An empty menu name targets the application menu.

```go
app.Menu = []rune.MenuItem{
    {ID: "new", Menu: "File", Title: "New", Shortcut: "mod+n"},
    {ID: "settings", Title: "Settings…", Shortcut: "mod+,"},
}
```

Handle `rune.MenuCommand` in `OnEvent`. The event's `Target` contains the ID.
Rune installs these commands on supported native menu bars. Keep an in-window action for hosts without a menu bar.
To test a command in Replay, use `rune.ChooseMenu("new")` followed by `rune.Settle()`.

### Handle shortcuts, gestures, and window changes

Set `shortcuts` to a list of chords such as `[]string{"mod+k", "mod+enter"}`.
The root handles chords across the window. Other nodes handle chords on the focus path.
Rune consumes each matching chord immediately. Read `Stroke.Shortcut` in `KeyDown` and `KeyUp`.
Use `on_key` to observe other keys. Rune skips ordinary key reports while a text field has focus.

- Set `on_secondary_press`, `on_long_press`, `on_pointer_move`, or `on_drag` to receive `Pointer` data.
  Drag events include the phase, distance from the press, and velocity.
  Set `drag_axis` to `"horizontal"` or `"vertical"` to claim a drag along that axis.
  Taps still reach child controls. A perpendicular finger movement can scroll the parent.
  Only commit a change on `End`. Restore the previous value on `Cancel`.
- Set `modal` to contain focus and receive `Dismiss` when the user clicks outside the node or presses Escape.
- Set `window_drag` on a region that moves a desktop window. Use `checked` or `selected` for accessibility state.
- Set `on_back` on the root to handle system back gestures. Only commit navigation when `Gesture.Phase == rune.End`.
- Set `on_lifecycle` on the root to receive `WindowFocus`, `Visibility`, `Network`, and `OpenURL` events.
  Read the state from `Active` and the URL from `Target`.

### Configure a native window

Set `Options.MinWidth` and `MinHeight` together. Set `TitlebarHeight` to draw a custom title bar.
Use `DisableFontSmoothing` to request unsmoothed text on platforms with a smoothing preference.
Use `Host.SetTitle` and `Host.SetColorScheme` to update the window after launch.

Set `Options.SansFamily` and `Options.MonoFamily` to select fonts before the first layout.
Use a CSS family list such as `"Roboto, Noto Sans, Inter"`. Rune skips missing fonts.
Call `Host.SetFontFamilies(sans, mono)` to change both lists for all windows.
An empty string selects the default for that slot.

Native apps can call `Host.CopyText`, `Host.OpenURL`, and `Host.Haptic` in response to user actions.
Use `Host.RequestPaste()` when a user selects Paste. Wait for the target's focus event first.
The editor applies the paste to the selection and reports the edit through its normal input event.
Each headless replay uses a private in-memory clipboard.
Use `CurrentSystem()` for an About screen. It reports the host OS and, on Android and Apple platforms,
the release and product model when available. It does not request personal device identifiers.
Handle delayed clipboard and link failures as `ActionError` events.
The view remains usable after an action fails. The JSON tree cannot issue native actions.

### Request capture access

Import `github.com/aldouus/rune/go/media` only when your app needs system capture.
Start capture from a user action. Run blocking permission calls on a worker.

- Call `media.RequestMicrophone(ctx)` on Android, iOS or macOS before you open voice.
- On iOS and Android, read `media.OpenCamera(ctx)` until the channel closes or you have the image you need.
- Cancel the context to release the camera. Check `frame.Err` for access errors. Only one reader can own the camera.
- Read the 8-bit luminance plane at `frame.Y[y*frame.Stride+x]`. Use `frame.Rotation` for an upright portrait preview.
  Go owns the frame bytes. The channel buffers one image and drops new samples while that slot is full.

On Apple platforms, add a usage description for each device you use.
The keys are `NSCameraUsageDescription` and `NSMicrophoneUsageDescription`.
Link AVFoundation, CoreMedia and CoreVideo when building an iOS archive into a Swift host.

On Android, include [the optional host](media/android) with the Rune Kotlin sources.
Use `dev.rune.RuneMediaActivity` or a subclass. Declare `android.permission.CAMERA` or `android.permission.RECORD_AUDIO` as needed.
Include [its shrinker rules](media/android/proguard-rules.pro) when you run R8.
If you restrict exported symbols, allow `Java_dev_rune_RuneMediaActivity_*` as well as `JNI_OnLoad`.
Other apps can continue to use `RuneActivity` without capture permissions.

### Use two-way voice

Obtain microphone permission before calling `OpenVoice(sampleRate)`.
Supported devices include Android (API 26 and later), iOS and macOS. Declare `RECORD_AUDIO` on Android or `NSMicrophoneUsageDescription` on Apple platforms.
Wait for `State()` to return `VoiceRunning` and handle `VoiceInterrupted` and `VoiceFailed`.
Use `Capture` and `Play` with mono `[]float32` samples in the range −1 to 1.
Both methods return immediately with the number of samples transferred. Keep the unplayed suffix until space is available.
Use `SetMuted` to silence the input and `ClearSpeaker` to interrupt playback. Call `Close` on a worker to stop the device.
Headless tests use `OpenTestVoice`, `FeedMicrophone` and `DrainSpeaker` without activating audio hardware.

### Select a document or photo

Use `h.PickFile(maxBytes)` to select a document. On iOS and Android, `h.PickPhoto(maxBytes)` opens the system photo picker.
Each channel delivers one `PickedFile`. Wait on a worker goroutine. Check `Err` before reading `Data`.
A cancelled dialog returns `ErrPickerCancelled`. A stream that exceeds the limit returns `ErrFileTooLarge`.
The provider supplies the file name and MIME type. Validate both before use.
In a native replay, pass `ResolvePicker(&PickedFile{Name: "example.txt", Data: []byte("test")})` to simulate selection.
Pass `ResolvePicker(nil)` to cancel.
On desktop, `h.PickFolder()` returns a directory path. Use `ResolveFolder(path)` in tests, with an empty path for cancellation.

Use `h.SaveFile("notes.txt", data)` to open the native Save dialog. Pass a base name without a directory.
Rune copies the bytes before it returns. A worker writes to the selected file through the platform file provider.
The channel sends one result. A successful write returns nil. Cancellation returns `ErrPickerCancelled`.
In Replay, `ResolveSaveFile(path)` replaces the file at a test path. Use a temporary directory or pass an empty path to cancel.

### Store credentials and verify the user

Use `rune.CredentialStore{Service: "org.example.notes"}` on a worker goroutine.
Call `Write(account, secret)`, `Read(account)`, and `Delete(account)` with the same account name.
An absent account returns a nil slice and no error. Clear the returned bytes after use.
Headless runs and `RUNE_CREDENTIALS=memory` use process memory. Check `Persistent()` before saving data that must survive a restart.

`host.RequestPresence(reason, allowDeviceCredential)` returns a channel that receives one error.
Wait for the result on a worker goroutine. Continue the protected action only when the result is nil.
Rune presents a system prompt on Android, iOS and macOS. Hosts without a presenter report `ErrPresenceUnavailable`.
On iOS include `NSFaceIDUsageDescription` in the app's property list for Face ID.
When linking a Go archive on Apple platforms include `-framework LocalAuthentication`.
Call `ResolvePresence(true)` or `ResolvePresence(false)` between two frames to test the result in `Replay`.

### Native notifications

Call `PrepareNotifications()` on the main thread before you launch the app.
Read the returned channel for notification clicks.
Call `CheckNotifications()` to read the current permission.
Use `RequestNotifications(sound)` after the user enables alerts.
Both functions return a channel with one permission result.

Submit a `Notification` with `PostNotification`. Use a distinct ID for each notification and stable IDs for its actions.
Keep sensitive data out of the payload. Check each click against current app state before acting.
Use `RemoveNotification`, `RemoveNotificationGroup`, and `SetBadge` to clear stale alerts.
Headless runs and `RUNE_NOTIFY=memory` suppress system requests and report `NotificationsUnavailable`.

## Build for other platforms

Run these commands from the repository root. The scripts build development examples under `target/`.
Set `RUNE_GO_PROFILE=release` to optimize the Rust engine. This leaves mobile signing in development mode.

### Web

Install TinyGo, Binaryen (`wasm-opt`), and the wasm-bindgen CLI version in `Cargo.lock`.
Use a WebGPU browser on localhost or HTTPS.

```sh
rustup target add wasm32-unknown-unknown
cargo install wasm-bindgen-cli --version 0.2.129 --locked
go/web.sh
npx http-server target/go-web/site -a 127.0.0.1 -p 8080 -c-1
```

Open [the local example](http://127.0.0.1:8080).
The browser loads the Go and Rust WebAssembly modules locally.
The [JavaScript bridge](web/bridge.mjs) passes JSON strings directly to `JsEmbedHost` and preserves 64-bit input sequences.
No app server processes patches. Use `go/web.sh go` to select the standard Go compiler.
Deploy the entire output directory together, including the fonts and licenses.
Use the matching `wasm_exec.js` for each compiler.

### iOS

Use Xcode on Apple Silicon. Start an arm64 simulator before installation.

```sh
rustup target add aarch64-apple-ios-sim aarch64-apple-ios
go/ios.sh
xcrun simctl install booted target/go-ios/aarch64-apple-ios-sim/Counter.app
xcrun simctl launch booted dev.rune.gocounter
```

The [Swift host](example/ios/Counter.swift) uses `RuneHostView` to manage the view that Go creates with `NewView`.
The host owns the view and destroys it on the UIKit main thread.
`go/ios.sh device` builds an unsigned arm64 app. Device installation requires your provisioning profile and signing identity.

### Android

Install the Android SDK, NDK, JDK, Kotlin compiler, and platform tools.
Set `ANDROID_HOME` to the SDK directory. Connect an arm64 device or emulator with API 26 or newer.

```sh
rustup target add aarch64-linux-android
go/android.sh
adb install -r target/android/rune_counter/arm64-v8a/rune_counter-arm64-v8a.apk
adb shell am start -n dev.rune.gocounter/dev.rune.RuneActivity
```

The [Go entry point](example/main_android.go) registers Rune's JNI methods from `JNI_OnLoad`.
RuneActivity creates the Android surface and manages its lifecycle.
In the factory you pass to `AndroidLoad`, use `AndroidFilesDir()` for private files and `AndroidCacheDir()` for temporary files.
Before RuneView binds the host, these functions return an empty string.
The packaging script uses a local debug key. Use your own application ID and signing key for distribution.

## Test the app

Run the native commands after building the desktop archive on macOS or Linux.
On Windows, use `go/windows.sh smoke` and run `target/go-win/smoke.exe`.

```sh
cd go
go test -race ./...
go vet ./...
go run ./smoke
```

`Replay` uses Rune's real retained tree and layout without opening a window or using a GPU.
It draws the initial frame automatically. Use `Click`, `Type`, `Enter`, and `Frame` to drive the app.
[The counter test](example/app_test.go) shows the sequence. The smoke test opens a window and closes it after two layout reports.

Use `Settle()` before checking a static view. It commits updates from event handlers and finishes motion.
It reports an error if the handlers keep emitting events after 64 frames.
Use individual `Frame` steps to inspect motion between commits.
Use `Await(timeout, ready)` to process events until a background operation finishes.
Use a thread-safe predicate. The timeout uses wall time and leaves the animation clock unchanged.
Use `Check(func() error { ... })` to run an assertion between steps.

```go
var screen []byte
var button rune.Bounds
err := rune.Replay(app,
    rune.SetViewport(rune.Viewport{Width: 390, Height: 844, Scale: 2, SafeArea: [4]float32{47, 0, 34, 0}}),
    rune.Settle(), rune.Inspect(2, &button), rune.Capture(1, &screen))
```

The capture contains the requested subtree at physical resolution. Pass the root ID to capture the entire view.
The caller owns the PNG bytes. The CPU painter returns an error for unmounted nodes or unsupported content.
`Pointer` accepts window coordinates in logical points for primary and secondary button tests.
Use `Touch` for finger samples and `Frame` to advance the clock between samples.
Use `PressKey`, `ReleaseKey`, and `Back` to test shortcuts and navigation.

After a web build, run `node go/web/test.mjs` from the repository root with Node 24 or newer.
This test checks the Rust export and drives the Go module with a simulated canvas host.
Use a browser to verify actual drawing and input.

## Publish a Go SDK

Install the Rust targets for the platforms above, Xcode, the Android NDK, and the version of wasm-bindgen in Cargo.lock.
Set `ANDROID_NDK_HOME` to the NDK directory.
Run the build from a clean checkout. You can also pass individual targets to the script.

```sh
scripts/build-go-sdk.sh
(cd target/go-sdk && LC_ALL=C shasum -a 256 rune-go-*.zip) > go/cmd/rune/SHA256SUMS
```

Set the release in `go/cmd/rune/sdk.go` to the matching `go/vX.Y.Z` tag.
Commit the checksums with the bindings, then tag that commit.
Publish the archives and `SHA256SUMS` as assets of that release.
Use a new version for every change to the archives.
