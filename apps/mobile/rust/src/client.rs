//! Device API client: pairing, uploading SMS messages and heartbeat.
//! Uses the same signed requests the server expects from a device.

use serde::{Deserialize, Serialize};

use crate::signing;

#[derive(Debug, Clone, serde::Deserialize)]
pub struct DeviceSettings {
    pub server_url: String,
    pub device_id: String,
    pub secret: String,
    /// The configuration version the phone last saw from the server. The server
    /// records this with each message so evidence can be tied to the exact
    /// configuration that produced it.
    #[serde(default)]
    pub config_version: Option<i32>,
    /// The app version, so the dashboard can show which build a phone runs.
    #[serde(default)]
    pub app_version: Option<String>,
    /// Whether monitoring is switched on, mirrored to the server.
    #[serde(default)]
    pub monitoring_enabled: Option<bool>,
}

#[derive(Debug, Clone)]
pub struct SmsToUpload {
    pub provider: String,
    pub sender_id: String,
    pub body: String,
    pub received_at: String,
}

#[derive(Debug, Serialize)]
struct UploadPayload<'a> {
    provider: &'a str,
    sender_id: &'a str,
    body: &'a str,
    received_at: &'a str,
    #[serde(skip_serializing_if = "Option::is_none")]
    config_version: Option<i32>,
    #[serde(skip_serializing_if = "Option::is_none")]
    app_version: Option<&'a str>,
}

#[derive(Debug, Deserialize)]
pub struct PairResponse {
    pub device: PairDevice,
    pub secret: String,
}

#[derive(Debug, Deserialize)]
pub struct PairDevice {
    pub id: String,
    #[serde(default)]
    pub name: String,
}

#[derive(Debug, thiserror::Error)]
pub enum ClientError {
    #[error("network error: {0}")]
    Network(String),
    #[error("server returned {status}: {body}")]
    Http { status: u16, body: String },
    #[error("bad server response")]
    Decode,
}

fn now_seconds() -> String {
    let secs = std::time::SystemTime::now()
        .duration_since(std::time::UNIX_EPOCH)
        .map(|d| d.as_secs())
        .unwrap_or(0);
    secs.to_string()
}

fn agent() -> ureq::Agent {
    ureq::Agent::config_builder()
        .timeout_global(Some(std::time::Duration::from_secs(20)))
        .build()
        .new_agent()
}

fn signed_post(
    settings: Option<&DeviceSettings>,
    url: &str,
    path: &str,
    body: &[u8],
) -> Result<(u16, String), ClientError> {
    let mut req = agent().post(url);
    if let Some(s) = settings {
        let ts = now_seconds();
        let nonce = signing::new_nonce();
        let sig = signing::sign(&s.secret, "POST", path, &ts, &nonce, body);
        req = req
            .header("X-Device-Id", &s.device_id)
            .header("X-Timestamp", &ts)
            .header("X-Nonce", &nonce)
            .header("X-Signature", &sig);
    }
    let mut resp = req
        .header("Content-Type", "application/json")
        .header("Accept", "application/json")
        .send(body)
        .map_err(|e| match e {
            ureq::Error::StatusCode(code) => ClientError::Http {
                status: code,
                body: String::new(),
            },
            other => ClientError::Network(other.to_string()),
        })?;
    let text = resp.body_mut().read_to_string().unwrap_or_default();
    let status = resp.status().as_u16();
    Ok((status, text))
}

/// Pair this phone with a one-time code from the web dashboard.
pub fn pair(server_url: &str, code: &str, device_name: &str) -> Result<PairResponse, ClientError> {
    let url = format!("{}/v1/pair", server_url.trim_end_matches('/'));
    let payload = serde_json::json!({ "code": code, "device_name": device_name });
    let body = serde_json::to_vec(&payload).map_err(|_| ClientError::Decode)?;
    let (status, text) = signed_post(None, &url, "/v1/pair", &body)?;
    if !(200..300).contains(&status) {
        return Err(ClientError::Http { status, body: text });
    }
    serde_json::from_str(&text).map_err(|_| ClientError::Decode)
}

/// Upload one SMS message. Returns true when the server accepted it.
/// The server accepted the message (2xx).
pub fn upload_message(settings: &DeviceSettings, msg: &SmsToUpload) -> Result<bool, ClientError> {
    let path = "/v1/device/messages";
    let url = format!("{}{}", settings.server_url.trim_end_matches('/'), path);
    let payload = UploadPayload {
        provider: &msg.provider,
        sender_id: &msg.sender_id,
        body: &msg.body,
        received_at: &msg.received_at,
        config_version: settings.config_version,
        app_version: settings.app_version.as_deref(),
    };
    let body = serde_json::to_vec(&payload).map_err(|_| ClientError::Decode)?;
    let (status, _) = signed_post(Some(settings), &url, path, &body)?;
    Ok((200..300).contains(&status))
}

/// Send a heartbeat so the dashboard knows this phone is alive, together with
/// the monitoring state and the configuration version the phone is running.
pub fn heartbeat(settings: &DeviceSettings) -> Result<bool, ClientError> {
    let path = "/v1/device/heartbeat";
    let url = format!("{}{}", settings.server_url.trim_end_matches('/'), path);
    let payload = serde_json::json!({
        "monitoring_enabled": settings.monitoring_enabled.unwrap_or(true),
        "app_version": settings.app_version.clone().unwrap_or_default(),
        "config_version": settings.config_version,
    });
    let body = serde_json::to_vec(&payload).map_err(|_| ClientError::Decode)?;
    let (status, _) = signed_post(Some(settings), &url, path, &body)?;
    Ok((200..300).contains(&status))
}
