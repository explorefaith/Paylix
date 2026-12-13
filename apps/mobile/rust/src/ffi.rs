//! Plain C bridge for tests and desktop tools.
//! Every function takes UTF-8 C strings and returns a JSON string that
//! the caller must free with `paylix_free_string`.

use std::ffi::{c_char, CStr, CString};

fn from_c(ptr: *const c_char) -> String {
    if ptr.is_null() {
        return String::new();
    }
    unsafe {
        CStr::from_ptr(ptr)
            .to_str()
            .unwrap_or_default()
            .to_string()
    }
}

fn to_c(value: String) -> *mut c_char {
    CString::new(value).map(|c| c.into_raw()).unwrap_or(std::ptr::null_mut())
}

fn json_error(message: &str) -> String {
    serde_json::json!({ "error": message }).to_string()
}

/// Parse an SMS body without a known provider: each provider's rules are tried
/// in turn. Returns JSON with amount, amount_paisa, trx_id, reference,
/// sender_number and true or false "received".
#[no_mangle]
pub extern "C" fn paylix_parse(body: *const c_char) -> *mut c_char {
    let text = from_c(body);
    let parsed = crate::parser::parse(&text);
    to_c(serde_json::to_string(&parsed).unwrap_or_else(|_| json_error("parse failed")))
}

/// Parse an SMS body with the named provider's own rules. The provider must come
/// from the trusted sender record, never from the message body.
#[no_mangle]
pub extern "C" fn paylix_parse_provider(
    provider: *const c_char,
    body: *const c_char,
) -> *mut c_char {
    let parsed = crate::parser::parse_provider(&from_c(provider), &from_c(body));
    to_c(serde_json::to_string(&parsed).unwrap_or_else(|_| json_error("parse failed")))
}

/// Sign a request body digest (helper for debugging and tests).
#[no_mangle]
pub extern "C" fn paylix_sign(
    secret: *const c_char,
    method: *const c_char,
    path: *const c_char,
    timestamp: *const c_char,
    nonce: *const c_char,
    body: *const c_char,
) -> *mut c_char {
    let sig = crate::signing::sign(
        &from_c(secret),
        &from_c(method),
        &from_c(path),
        &from_c(timestamp),
        &from_c(nonce),
        from_c(body).as_bytes(),
    );
    to_c(sig)
}

/// Upload one SMS to the server.
/// Args are JSON: {"server_url":"...","device_id":"...","secret":"..."},
/// then provider, sender_id, body, received_at.
/// Returns JSON {"ok":true} or {"ok":false,"error":"..."}.
#[no_mangle]
pub extern "C" fn paylix_upload(
    settings_json: *const c_char,
    provider: *const c_char,
    sender_id: *const c_char,
    body: *const c_char,
    received_at: *const c_char,
) -> *mut c_char {
    let settings: crate::client::DeviceSettings =
        match serde_json::from_str(&from_c(settings_json)) {
            Ok(v) => v,
            Err(_) => return to_c(json_error("bad settings json")),
        };
    let msg = crate::client::SmsToUpload {
        provider: from_c(provider),
        sender_id: from_c(sender_id),
        body: from_c(body),
        received_at: from_c(received_at),
    };
    match crate::client::upload_message(&settings, &msg) {
        Ok(ok) => to_c(serde_json::json!({ "ok": ok }).to_string()),
        Err(e) => to_c(serde_json::json!({ "ok": false, "error": e.to_string() }).to_string()),
    }
}

/// Send heartbeat. Returns JSON {"ok":true|false,...}.
#[no_mangle]
pub extern "C" fn paylix_heartbeat(settings_json: *const c_char) -> *mut c_char {
    let settings: crate::client::DeviceSettings =
        match serde_json::from_str(&from_c(settings_json)) {
            Ok(v) => v,
            Err(_) => return to_c(json_error("bad settings json")),
        };
    match crate::client::heartbeat(&settings) {
        Ok(ok) => to_c(serde_json::json!({ "ok": ok }).to_string()),
        Err(e) => to_c(serde_json::json!({ "ok": false, "error": e.to_string() }).to_string()),
    }
}

/// Pair with a one-time code. Returns the raw server JSON on success.
#[no_mangle]
pub extern "C" fn paylix_pair(
    server_url: *const c_char,
    code: *const c_char,
    device_name: *const c_char,
) -> *mut c_char {
    match crate::client::pair(&from_c(server_url), &from_c(code), &from_c(device_name)) {
        Ok(resp) => {
            let value = serde_json::json!({
                "device_id": resp.device.id,
                "secret": resp.secret,
            });
            to_c(value.to_string())
        }
        Err(e) => to_c(serde_json::json!({ "error": e.to_string() }).to_string()),
    }
}

/// Free a string returned by any paylix_* function.
#[no_mangle]
pub extern "C" fn paylix_free_string(ptr: *mut c_char) {
    if ptr.is_null() {
        return;
    }
    unsafe {
        let _ = CString::from_raw(ptr);
    }
}

/// Quick self-test for the bridge. Returns "ok" when the core works.
#[no_mangle]
pub extern "C" fn paylix_ping() -> *mut c_char {
    to_c("ok".to_string())
}
