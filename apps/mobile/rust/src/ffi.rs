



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




#[no_mangle]
pub extern "C" fn swippay_parse(body: *const c_char) -> *mut c_char {
    let text = from_c(body);
    let parsed = crate::parser::parse(&text);
    to_c(serde_json::to_string(&parsed).unwrap_or_else(|_| json_error("parse failed")))
}



#[no_mangle]
pub extern "C" fn swippay_parse_provider(
    provider: *const c_char,
    body: *const c_char,
) -> *mut c_char {
    let parsed = crate::parser::parse_provider(&from_c(provider), &from_c(body));
    to_c(serde_json::to_string(&parsed).unwrap_or_else(|_| json_error("parse failed")))
}


#[no_mangle]
pub extern "C" fn swippay_sign(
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





#[no_mangle]
pub extern "C" fn swippay_upload(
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


#[no_mangle]
pub extern "C" fn swippay_heartbeat(settings_json: *const c_char) -> *mut c_char {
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


#[no_mangle]
pub extern "C" fn swippay_pair(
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


#[no_mangle]
pub extern "C" fn swippay_free_string(ptr: *mut c_char) {
    if ptr.is_null() {
        return;
    }
    unsafe {
        let _ = CString::from_raw(ptr);
    }
}


#[no_mangle]
pub extern "C" fn swippay_ping() -> *mut c_char {
    to_c("ok".to_string())
}
