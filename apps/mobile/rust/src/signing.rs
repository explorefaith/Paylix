//! HMAC-SHA256 signing for device API requests.
//! Same scheme the Go server checks: METHOD\nPATH\nTIMESTAMP\nNONCE\nSHA256(body).

use hmac::{Hmac, Mac};
use rand::RngCore;
use sha2::{Digest, Sha256};

type HmacSha256 = Hmac<Sha256>;

pub fn sha256_hex(data: &[u8]) -> String {
    let mut hasher = Sha256::new();
    hasher.update(data);
    hex::encode(hasher.finalize())
}

pub fn hmac_sha256_hex(key: &[u8], message: &[u8]) -> String {
    let mut mac = HmacSha256::new_from_slice(key).expect("HMAC accepts any key length");
    mac.update(message);
    hex::encode(mac.finalize().into_bytes())
}

pub fn new_nonce() -> String {
    let mut bytes = [0u8; 16];
    rand::thread_rng().fill_bytes(&mut bytes);
    hex::encode(bytes)
}

/// Build the signature for one device request.
pub fn sign(secret: &str, method: &str, path: &str, timestamp: &str, nonce: &str, body: &[u8]) -> String {
    let body_hash = sha256_hex(body);
    let message = format!(
        "{}\n{}\n{}\n{}\n{}",
        method.to_uppercase(),
        path,
        timestamp,
        nonce,
        body_hash
    );
    hmac_sha256_hex(secret.as_bytes(), message.as_bytes())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn known_vector() {
        // FIPS-style sanity: sha256("abc") is well known.
        assert_eq!(
            sha256_hex(b"abc"),
            "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
        );
    }

    #[test]
    fn sign_is_stable() {
        let a = sign("secret", "POST", "/v1/device/messages", "1700000000", "n123", b"{}");
        let b = sign("secret", "POST", "/v1/device/messages", "1700000000", "n123", b"{}");
        assert_eq!(a, b);
        assert_eq!(a.len(), 64);
    }
}
