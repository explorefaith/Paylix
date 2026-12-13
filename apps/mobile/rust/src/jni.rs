//! Android JNI bridge. Kotlin object `bd.paylix.app.RustCore`
//! declares external functions; the JVM looks them up by the
//! JNI name `Java_bd_paylix_app_RustCore_<method>`.
//! That is why these symbols must use JNI names, not plain C names.

use std::ffi::{c_char, CStr, CString};
use std::os::raw::{c_uchar, c_void};

type JNIEnv = c_void;
type JString = *const c_void;
type JObject = *const c_void;

// JNINativeInterface vtable indices (verified against NDK jni.h):
//   0..=2 reserved, ExceptionOccurred=15, ExceptionClear=17,
//   DeleteLocalRef=23, NewStringUTF=167, GetStringUTFChars=169,
//   ReleaseStringUTFChars=170.
type FnGet = unsafe extern "C" fn(*mut JNIEnv, *const c_void, *mut c_void) -> *const c_char;
type FnNew = unsafe extern "C" fn(*mut JNIEnv, *const c_char) -> *mut c_void;
type FnRelease = unsafe extern "C" fn(*mut JNIEnv, *const c_void, *const c_char, c_uchar) -> ();
type FnVoid1 = unsafe extern "C" fn(*mut JNIEnv) -> ();
type FnOccurred = unsafe extern "C" fn(*mut JNIEnv) -> *mut c_void;
type FnDeleteLocal = unsafe extern "C" fn(*mut JNIEnv, *mut c_void) -> ();

fn table_fn<T: Copy>(env: *mut JNIEnv, idx: isize) -> T {
    unsafe {
        let table = *(env as *const *const usize);
        std::mem::transmute_copy::<usize, T>(&*table.offset(idx))
    }
}

fn clear_pending_exception(env: *mut JNIEnv) {
    unsafe {
        let occurred: FnOccurred = table_fn(env, 15);
        let exc = occurred(env);
        if !exc.is_null() {
            let delete_local: FnDeleteLocal = table_fn(env, 23);
            delete_local(env, exc);
            let clear: FnVoid1 = table_fn(env, 17);
            clear(env);
        }
    }
}

fn from_jstring(env: *mut JNIEnv, value: *const c_void) -> String {
    if value.is_null() {
        return String::new();
    }
    unsafe {
        let get_utf: FnGet = table_fn(env, 169);
        let ptr = get_utf(env, value, std::ptr::null_mut());
        if ptr.is_null() {
            clear_pending_exception(env);
            return String::new();
        }
        let release: FnRelease = table_fn(env, 170);
        let text = CStr::from_ptr(ptr).to_string_lossy().into_owned();
        release(env, value, ptr, 0);
        text
    }
}

fn to_jstring(env: *mut JNIEnv, value: &str) -> *mut c_void {
    unsafe {
        let new_str: FnNew = table_fn(env, 167);
        let c = match CString::new(value) {
            Ok(v) => v,
            Err(_) => return std::ptr::null_mut(),
        };
        let out = new_str(env, c.as_ptr());
        if out.is_null() {
            clear_pending_exception(env);
        }
        out
    }
}

#[no_mangle]
pub extern "C" fn Java_bd_paylix_app_RustCore_paylixPing(
    env: *mut JNIEnv,
    _this: JObject,
) -> JString {
    to_jstring(env, "ok")
}

#[no_mangle]
pub extern "C" fn Java_bd_paylix_app_RustCore_paylixParse(
    env: *mut JNIEnv,
    _this: JObject,
    body: JString,
) -> JString {
    let text = from_jstring(env, body);
    let parsed = crate::parser::parse(&text);
    let json = serde_json::to_string(&parsed).unwrap_or_else(|_| "{}".to_string());
    to_jstring(env, &json)
}

/// Provider aware parse. The provider comes from the trusted sender record on
/// the phone, so the rules used for a message are the ones for the address the
/// message actually arrived from.
#[no_mangle]
pub extern "C" fn Java_bd_paylix_app_RustCore_paylixParseProvider(
    env: *mut JNIEnv,
    _this: JObject,
    provider: JString,
    body: JString,
) -> JString {
    let parsed = crate::parser::parse_provider(&from_jstring(env, provider), &from_jstring(env, body));
    let json = serde_json::to_string(&parsed).unwrap_or_else(|_| "{}".to_string());
    to_jstring(env, &json)
}

#[no_mangle]
pub extern "C" fn Java_bd_paylix_app_RustCore_paylixUpload(
    env: *mut JNIEnv,
    _this: JObject,
    settings_json: JString,
    provider: JString,
    sender_id: JString,
    body: JString,
    received_at: JString,
) -> JString {
    let settings: crate::client::DeviceSettings =
        match serde_json::from_str(&from_jstring(env, settings_json)) {
            Ok(v) => v,
            Err(_) => return to_jstring(env, r#"{"ok":false,"error":"bad settings json"}"#),
        };
    let msg = crate::client::SmsToUpload {
        provider: from_jstring(env, provider),
        sender_id: from_jstring(env, sender_id),
        body: from_jstring(env, body),
        received_at: from_jstring(env, received_at),
    };
    let out = match crate::client::upload_message(&settings, &msg) {
        Ok(ok) => serde_json::json!({ "ok": ok }).to_string(),
        Err(e) => serde_json::json!({ "ok": false, "error": e.to_string() }).to_string(),
    };
    to_jstring(env, &out)
}

#[no_mangle]
pub extern "C" fn Java_bd_paylix_app_RustCore_paylixHeartbeat(
    env: *mut JNIEnv,
    _this: JObject,
    settings_json: JString,
) -> JString {
    let settings: crate::client::DeviceSettings =
        match serde_json::from_str(&from_jstring(env, settings_json)) {
            Ok(v) => v,
            Err(_) => return to_jstring(env, r#"{"ok":false,"error":"bad settings json"}"#),
        };
    let out = match crate::client::heartbeat(&settings) {
        Ok(ok) => serde_json::json!({ "ok": ok }).to_string(),
        Err(e) => serde_json::json!({ "ok": false, "error": e.to_string() }).to_string(),
    };
    to_jstring(env, &out)
}

#[no_mangle]
pub extern "C" fn Java_bd_paylix_app_RustCore_paylixPair(
    env: *mut JNIEnv,
    _this: JObject,
    server_url: JString,
    code: JString,
    device_name: JString,
) -> JString {
    let out = match crate::client::pair(
        &from_jstring(env, server_url),
        &from_jstring(env, code),
        &from_jstring(env, device_name),
    ) {
        Ok(resp) => serde_json::json!({
            "device_id": resp.device.id,
            "secret": resp.secret,
        })
        .to_string(),
        Err(e) => serde_json::json!({ "error": e.to_string() }).to_string(),
    };
    to_jstring(env, &out)
}
