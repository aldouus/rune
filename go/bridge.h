#pragma once
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdlib.h>

typedef struct RuneWindow RuneWindow;
typedef struct RuneHandle RuneHandle;
typedef struct RuneRuntime RuneRuntime;
typedef struct RuneVoice RuneVoice;

// A null event releases the token. The receiver copies the bytes before returning.
extern void runeGoEvent(uintptr_t, unsigned char *, size_t);
typedef struct {
    float width, height, min_width, min_height, titlebar;
    bool transparent, fit, disable_font_smoothing;
} RuneWindowOptions;
char *rune_go_new_with_menu(const char *, const char *, RuneWindowOptions, uintptr_t,
                  void (*)(uintptr_t, unsigned char *, size_t), RuneWindow **, RuneHandle **);
char *rune_go_menu_command(RuneRuntime *, const char *);
char *rune_go_window(const RuneHandle *, uint8_t, const char *);
bool rune_go_persistent_credentials(void);
char *rune_go_read_secret(const char *, const char *, uintptr_t,
                          void (*)(uintptr_t, unsigned char *, size_t));
char *rune_go_write_secret(const char *, const char *, const unsigned char *, size_t);
char *rune_go_delete_secret(const char *, const char *);
char *rune_go_notifications(void (*)(unsigned char *, size_t, unsigned char *, size_t, unsigned char *, size_t));
char *rune_go_notify(uint8_t, const char *, uint32_t);
void rune_go_notify_permission(bool, bool, uintptr_t, void (*)(uintptr_t, uint8_t));
void rune_go_presence(const RuneHandle *, const char *, bool, uintptr_t,
                      void (*)(uintptr_t, uint8_t));
char *rune_go_resolve_presence(RuneRuntime *, bool);
void rune_go_pick(const RuneHandle *, uint8_t, size_t, uintptr_t,
                  void (*)(uintptr_t, uint8_t, char *, char *, unsigned char *, size_t));
void rune_go_save(const RuneHandle *, const char *, const unsigned char *, size_t, uintptr_t,
                  void (*)(uintptr_t, uint8_t, char *, char *, unsigned char *, size_t));
char *rune_go_resolve_save(RuneRuntime *, const char *);
char *rune_go_resolve_picker(RuneRuntime *, const char *, const char *, const unsigned char *, size_t);
char *rune_go_resolve_folder(RuneRuntime *, const char *);
char *rune_go_dispatch(const RuneHandle *, const unsigned char *, size_t);
void rune_go_free_string(char *);
void rune_go_release(RuneHandle *);
void rune_go_cancel(RuneWindow *);
char *rune_go_run(RuneWindow *);
char *rune_go_view(RuneWindow *, void **);
int32_t rune_go_load(void *, void (*)(void));
char *rune_go_android_dir(bool);

char *rune_go_headless(RuneWindow *, float, float, RuneRuntime **);
char *rune_go_frame(RuneRuntime *, double);
char *rune_go_click(RuneRuntime *, uint32_t);
char *rune_go_key(RuneRuntime *, const char *);
char *rune_go_stroke(RuneRuntime *, const char *, uint8_t, bool);
char *rune_go_modifiers(RuneRuntime *, uint8_t);
char *rune_go_back(RuneRuntime *);
char *rune_go_viewport(RuneRuntime *, float, float, float, bool, float, float, float, float, float);
char *rune_go_pointer(RuneRuntime *, uint8_t, float, float);
char *rune_go_wheel(RuneRuntime *, float, float, float, float);
char *rune_go_touch(RuneRuntime *, uint64_t, uint8_t, float, float, double);
char *rune_go_bounds(RuneRuntime *, uint32_t, float *, bool *);
char *rune_go_capture(RuneRuntime *, uint32_t, unsigned char **, size_t *);
void rune_go_free_png(unsigned char *, size_t);
char *rune_go_settle(RuneRuntime *);
void rune_go_end(RuneRuntime *);

char *rune_go_voice_open(uint32_t, bool, RuneVoice **);
uint8_t rune_go_voice_state(const RuneVoice *);
void rune_go_voice_mute(RuneVoice *, bool);
size_t rune_go_voice_read(RuneVoice *, float *, size_t, bool);
size_t rune_go_voice_write(RuneVoice *, const float *, size_t, bool);
size_t rune_go_voice_queued(const RuneVoice *);
void rune_go_voice_clear(RuneVoice *);
void rune_go_voice_close(RuneVoice *);
