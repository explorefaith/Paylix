//! SwipPay core library: SMS payment parsing, HMAC request signing and
//! the device API client. The heavy work lives here in Rust.
//! Kotlin only passes strings in and reads JSON back.

pub mod parser;
pub mod signing;
pub mod client;
pub mod ffi;
pub mod jni;
