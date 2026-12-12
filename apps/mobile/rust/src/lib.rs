//! Paylix core library: SMS payment parsing, HMAC request signing and
//! the device API client. This is the Rust side of the app (the heavy
//! logic). Flutter only draws the screen and passes data in and out.

pub mod parser;
pub mod signing;
pub mod client;
pub mod ffi;
