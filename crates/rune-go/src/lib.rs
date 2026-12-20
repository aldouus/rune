//! Go uses the same command codec and event protocol on native hosts and web islands.

#[cfg(not(target_arch = "wasm32"))]
mod native;

#[cfg(all(target_arch = "wasm32", target_os = "unknown"))]
pub use rune_embed::JsEmbedHost;
