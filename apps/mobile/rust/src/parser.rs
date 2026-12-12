//! Parse bKash / Nagad payment SMS text into amount, TrxID and reference.
//! Mirrors the server parser so the phone shows the same values the
//! server will verify.

use serde::Serialize;

#[derive(Debug, Clone, Default, PartialEq, Serialize)]
pub struct ParsedPayment {
    pub amount: Option<String>,
    pub amount_paisa: Option<i64>,
    pub trx_id: Option<String>,
    pub reference: Option<String>,
    pub sender_number: Option<String>,
}

fn lower(s: &str) -> String {
    s.to_lowercase()
}

/// Find the first match of `pattern` (a simple literal search is used
/// instead of regex to keep the app small and fast).
fn find_amount(text: &str) -> Option<String> {
    let t = lower(text);
    for marker in ["tk", "bdt", "৳"] {
        let mut from = 0usize;
        while let Some(pos) = t[from..].find(marker) {
            let start = from + pos + marker.len();
            let rest = &t[start..];
            let trimmed = rest.trim_start();
            let mut end = 0usize;
            for (i, c) in trimmed.char_indices() {
                if c.is_ascii_digit() || c == ',' || c == '.' {
                    end = i + c.len_utf8();
                } else {
                    break;
                }
            }
            if end > 0 {
                let raw = &trimmed[..end];
                let clean: String = raw.chars().filter(|c| *c != ',').collect();
                if clean.chars().any(|c| c.is_ascii_digit()) {
                    return Some(clean);
                }
            }
            from = start;
            if from >= t.len() {
                break;
            }
        }
    }
    None
}

fn parse_paisa(value: &str) -> Option<i64> {
    let (whole, frac) = match value.split_once('.') {
        Some((w, f)) => (w, f),
        None => (value, ""),
    };
    let taka: i64 = whole.parse().ok()?;
    if !(0..=100_000_000).contains(&taka) {
        return None;
    }
    let mut cents = frac.to_string();
    if cents.len() == 1 {
        cents.push('0');
    }
    let paisa_part: i64 = if cents.is_empty() {
        0
    } else {
        cents.parse().ok()?
    };
    let total = taka * 100 + paisa_part;
    if total <= 0 {
        None
    } else {
        Some(total)
    }
}

fn find_trx(text: &str) -> Option<String> {
    let t = lower(text);
    for marker in ["trx id", "trxid", "transaction id", "txn id"] {
        if let Some(pos) = t.find(marker) {
            let rest = &t[pos + marker.len()..];
            let rest = rest.trim_start_matches(|c: char| c == ' ' || c == ':' || c == '#' || c == '-');
            let mut end = 0usize;
            for (i, c) in rest.char_indices() {
                if c.is_ascii_alphanumeric() {
                    end = i + c.len_utf8();
                } else {
                    break;
                }
            }
            if end >= 6 {
                // keep original case from the source text
                let src_start = pos + marker.len();
                let src = &text[src_start..];
                let src = src.trim_start_matches(|c: char| c == ' ' || c == ':' || c == '#' || c == '-');
                let value: String = src.chars().take_while(|c| c.is_ascii_alphanumeric()).collect();
                if value.len() >= 6 {
                    return Some(value);
                }
            }
        }
    }
    None
}

fn find_reference(text: &str) -> Option<String> {
    let t = lower(text);
    for marker in ["reference", "ref"] {
        if let Some(pos) = t.find(marker) {
            let rest = &text[pos + marker.len()..];
            let rest = rest.trim_start_matches(|c: char| c == ' ' || c == ':' || c == '#' || c == '-');
            let value: String = rest
                .chars()
                .take(120)
                .take_while(|c| *c != '\n' && *c != '.')
                .collect::<String>()
                .trim()
                .to_string();
            if !value.is_empty() {
                return Some(value);
            }
        }
    }
    None
}

fn find_sender(text: &str) -> Option<String> {
    let t = lower(text);
    if let Some(pos) = t.find("from ") {
        let rest = &text[pos + 5..];
        let rest = rest.trim_start();
        let mut value = String::new();
        for c in rest.chars() {
            if c.is_ascii_digit() || c == '+' || c == ' ' {
                value.push(c);
            } else {
                break;
            }
        }
        let digits: String = value.chars().filter(|c| c.is_ascii_digit()).collect();
        if (10..=15).contains(&digits.len()) {
            return Some(value.trim().to_string());
        }
    }
    None
}

pub fn parse(body: &str) -> ParsedPayment {
    let amount = find_amount(body);
    ParsedPayment {
        amount_paisa: amount.as_deref().and_then(parse_paisa),
        amount,
        trx_id: find_trx(body),
        reference: find_reference(body),
        sender_number: find_sender(body),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn parses_bkash_message() {
        let p = parse(
            "You have received Tk 1,250.50 from 01712345678. TrxID: 9H8G7F6E5D. Reference: ORDER-42",
        );
        assert_eq!(p.amount.as_deref(), Some("1250.50"));
        assert_eq!(p.amount_paisa, Some(125050));
        assert_eq!(p.trx_id.as_deref(), Some("9H8G7F6E5D"));
        assert_eq!(p.reference.as_deref(), Some("ORDER-42"));
        assert_eq!(p.sender_number.as_deref(), Some("01712345678"));
    }

    #[test]
    fn parses_taka_sign() {
        let p = parse("৳500 received. Transaction ID: ABC123XYZ9");
        assert_eq!(p.amount_paisa, Some(50000));
        assert_eq!(p.trx_id.as_deref(), Some("ABC123XYZ9"));
    }

    #[test]
    fn empty_message() {
        let p = parse("hello");
        assert_eq!(p.amount, None);
        assert_eq!(p.trx_id, None);
    }
}
