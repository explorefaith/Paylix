//! Parse provider payment SMS text into amount, TrxID, payer number and
//! reference.
//!
//! Each provider has its own rules. A single generic pattern set is deliberately
//! avoided: the wording, the TrxID shape and the marker words differ, so a shape
//! that one provider uses must not be accepted for another. This mirrors the
//! server parser (`server/internal/parser`) so the phone shows the same values
//! the server will verify.
//!
//! Every rule here is UNCONFIRMED. No real, anonymised provider message has been
//! available to test against.

use serde::Serialize;

#[derive(Debug, Clone, Default, PartialEq, Serialize)]
pub struct ParsedPayment {
    pub provider: Option<String>,
    pub amount: Option<String>,
    pub amount_paisa: Option<i64>,
    pub trx_id: Option<String>,
    pub reference: Option<String>,
    pub sender_number: Option<String>,
    /// True when the message carries a received/credited/deposited clause.
    pub received: bool,
    /// Set when the message could not be read at all, so the UI can say why.
    pub error: Option<String>,
}

pub const ERROR_UNKNOWN_PROVIDER: &str = "unknown provider";
pub const ERROR_NOT_RECEIVED: &str = "not a received payment message";
pub const ERROR_SENSITIVE: &str = "otp or pin message";
pub const ERROR_UNRECOGNIZED: &str = "unrecognized message";

struct ProviderRules {
    key: &'static str,
    trx_markers: &'static [&'static str],
    ref_markers: &'static [&'static str],
    trx_min: usize,
    trx_max: usize,
}

/// bKash uses "TrxID"; Nagad and Rocket use "TxnID". Requiring the provider's own
/// marker is what keeps one provider's message from being read as another's.
const BKASH_RULES: ProviderRules = ProviderRules {
    key: "bkash",
    trx_markers: &["trx id", "trxid"],
    ref_markers: &["reference", "ref"],
    trx_min: 8,
    trx_max: 20,
};

const NAGAD_RULES: ProviderRules = ProviderRules {
    key: "nagad",
    trx_markers: &["txn id", "txnid", "trx id", "transaction id"],
    ref_markers: &["reference", "ref", "remark", "note"],
    trx_min: 6,
    trx_max: 24,
};

const ROCKET_RULES: ProviderRules = ProviderRules {
    key: "rocket",
    trx_markers: &["txn id", "txnid", "trx id", "transaction id"],
    ref_markers: &["reference", "ref", "remark", "note"],
    trx_min: 6,
    trx_max: 24,
};

const PROVIDERS: [&ProviderRules; 3] = [&BKASH_RULES, &NAGAD_RULES, &ROCKET_RULES];

/// Reference words that end a reference instead of being part of it.
const REFERENCE_STOP_WORDS: &[&str] = &[
    "fee", "balance", "bal", "trx", "trxid", "txn", "txnid", "transaction", "your", "you", "this",
    "thank", "for", "using", "new", "amount", "at", "on", "from", "to", "sent", "bdt", "tk", "fake",
    "test", "data", "only", "message", "sample", "is",
];

fn lower(s: &str) -> String {
    s.to_lowercase()
}

fn rules_for(provider: &str) -> Option<&'static ProviderRules> {
    let key = provider.trim().to_lowercase();
    PROVIDERS.iter().copied().find(|rules| rules.key == key)
}

fn is_sensitive(text: &str) -> bool {
    let t = lower(text);
    [
        "otp",
        "pin",
        "one-time",
        "one time",
        "verification code",
        "passcode",
        "password",
    ]
    .iter()
    .any(|needle| t.contains(needle))
}

fn has_received_clause(text: &str) -> bool {
    let t = lower(text);
    t.contains("received") || t.contains("credited") || t.contains("deposited") || text.contains('জ')
}

fn find_currency_marker(text: &str, from: usize) -> Option<(usize, usize)> {
    // Returns (marker_start, marker_len) for the first "tk", "bdt" or "৳".
    let t = lower(text);
    let mut best: Option<(usize, usize)> = None;
    for marker in ["tk", "bdt", "৳"] {
        if let Some(pos) = t[from..].find(marker) {
            let start = from + pos;
            if best.map_or(true, |(best_start, _)| start < best_start) {
                best = Some((start, marker.len()));
            }
        }
    }
    best
}

fn digits_after(text: &str, from: usize) -> Option<(String, usize)> {
    let trimmed = text[from.min(text.len())..].trim_start();
    let skipped = text[from.min(text.len())..].len() - trimmed.len();
    let mut end = 0usize;
    for (i, c) in trimmed.char_indices() {
        if c.is_ascii_digit() || c == ',' || c == '.' {
            end = i + c.len_utf8();
        } else {
            break;
        }
    }
    if end == 0 {
        return None;
    }
    let raw = &trimmed[..end];
    let clean: String = raw.chars().filter(|c| *c != ',').collect();
    if !clean.chars().any(|c| c.is_ascii_digit()) {
        return None;
    }
    Some((clean, from + skipped + end))
}

/// The amount must sit in the received clause and must carry a currency marker.
/// Without the marker, "received from 01700000000" would read the payer's phone
/// number as the amount.
fn find_amount(text: &str) -> Option<String> {
    let t = lower(text);
    let mut search = 0usize;
    while let Some(pos) = t[search..].find("received").or_else(|| t[search..].find("credited")).or_else(|| t[search..].find("deposited")) {
        let clause_start = search + pos;
        let clause_end = (clause_start + 64).min(t.len());
        if let Some((marker_start, marker_len)) = find_currency_marker(text, clause_start) {
            if marker_start <= clause_end {
                if let Some((value, _)) = digits_after(text, marker_start + marker_len) {
                    return Some(value);
                }
            }
        }
        search = clause_start + 1;
        if search >= t.len() {
            break;
        }
    }
    // Second form: "Tk 450.50 has been received".
    let mut search = 0usize;
    while let Some((marker_start, marker_len)) = find_currency_marker(text, search) {
        if let Some((value, after)) = digits_after(text, marker_start + marker_len) {
            let tail = lower(&text[after.min(text.len())..]);
            let tail = tail.trim_start();
            let tail = tail
                .strip_prefix("has been")
                .or_else(|| tail.strip_prefix("was"))
                .or_else(|| tail.strip_prefix("is"))
                .unwrap_or(tail)
                .trim_start();
            if tail.starts_with("received") || tail.starts_with("credited") || tail.starts_with("deposited") {
                return Some(value);
            }
        }
        search = marker_start + marker_len;
        if search >= text.len() {
            break;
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

fn find_trx(text: &str, rules: &ProviderRules) -> Option<String> {
    let t = lower(text);
    for marker in rules.trx_markers {
        let mut search = 0usize;
        while let Some(pos) = t[search..].find(marker) {
            let start = search + pos + marker.len();
            let rest = &text[start.min(text.len())..];
            let rest = rest.trim_start_matches(|c: char| c == ' ' || c == ':' || c == '#' || c == '-');
            let value: String = rest.chars().take_while(|c| c.is_ascii_alphanumeric()).collect();
            if value.len() >= rules.trx_min && value.len() <= rules.trx_max {
                return Some(value.to_uppercase());
            }
            search = start;
            if search >= t.len() {
                break;
            }
        }
    }
    None
}

fn find_reference(text: &str, rules: &ProviderRules) -> Option<String> {
    let t = lower(text);
    for marker in rules.ref_markers {
        if let Some(pos) = t.find(marker) {
            let start = pos + marker.len();
            let rest = &text[start.min(text.len())..];
            let rest = rest.trim_start_matches(|c: char| c == ' ' || c == ':' || c == '#' || c == '-');
            let tail: String = rest
                .chars()
                .take(80)
                .take_while(|c| *c != '\n' && *c != '.' && *c != '!' && *c != '?' && *c != ';')
                .collect();
            let mut kept: Vec<String> = Vec::new();
            for word in tail.split_whitespace() {
                if kept.len() == 4 {
                    break;
                }
                let cleaned = word.trim_matches(|c: char| ".,;:!?\"'()[]".contains(c));
                if cleaned.is_empty() {
                    break;
                }
                if REFERENCE_STOP_WORDS.contains(&cleaned.to_lowercase().as_str()) {
                    break;
                }
                kept.push(cleaned.to_string());
            }
            if !kept.is_empty() {
                return Some(kept.join(" "));
            }
        }
    }
    None
}

fn find_sender(text: &str) -> Option<String> {
    let t = lower(text);
    let mut search = 0usize;
    while let Some(pos) = t[search..].find("from ") {
        let start = search + pos + 5;
        let rest = text[start.min(text.len())..].trim_start();
        let mut value = String::new();
        for c in rest.chars() {
            if c.is_ascii_digit() || c == '+' || c == ' ' {
                value.push(c);
            } else {
                break;
            }
        }
        let digits: String = value.chars().filter(|c| c.is_ascii_digit()).collect();
        if (11..=15).contains(&digits.len()) {
            return Some(digits);
        }
        search = start;
        if search >= t.len() {
            break;
        }
    }
    None
}

fn parse_with_rules(body: &str, rules: &ProviderRules) -> ParsedPayment {
    let mut parsed = ParsedPayment {
        provider: Some(rules.key.to_string()),
        ..ParsedPayment::default()
    };
    parsed.received = has_received_clause(body);
    parsed.amount = find_amount(body);
    parsed.amount_paisa = parsed.amount.as_deref().and_then(parse_paisa);
    parsed.trx_id = find_trx(body, rules);
    parsed.reference = find_reference(body, rules);
    parsed.sender_number = find_sender(body);
    if !parsed.received {
        parsed.error = Some(ERROR_NOT_RECEIVED.to_string());
    } else if parsed.amount_paisa.is_none() || parsed.trx_id.is_none() || parsed.sender_number.is_none() {
        parsed.error = Some(ERROR_UNRECOGNIZED.to_string());
    }
    parsed
}

/// Parse a message using the named provider's own rules. The provider comes from
/// the trusted sender record, never from the message body.
pub fn parse_provider(provider: &str, body: &str) -> ParsedPayment {
    if is_sensitive(body) {
        return ParsedPayment {
            provider: Some(provider.trim().to_lowercase()),
            error: Some(ERROR_SENSITIVE.to_string()),
            ..ParsedPayment::default()
        };
    }
    let rules = match rules_for(provider) {
        Some(rules) => rules,
        None => {
            return ParsedPayment {
                provider: Some(provider.trim().to_lowercase()),
                error: Some(ERROR_UNKNOWN_PROVIDER.to_string()),
                ..ParsedPayment::default()
            }
        }
    };
    parse_with_rules(body, rules)
}

/// Fallback used when the provider is not known. Each provider's rules are tried
/// in turn and the first one that reads the message is used. This is only for
/// local display: the server always re-parses with the provider the trusted
/// sender record names.
pub fn parse(body: &str) -> ParsedPayment {
    if is_sensitive(body) {
        return ParsedPayment {
            error: Some(ERROR_SENSITIVE.to_string()),
            ..ParsedPayment::default()
        };
    }
    if !has_received_clause(body) {
        return ParsedPayment {
            received: false,
            error: Some(ERROR_NOT_RECEIVED.to_string()),
            ..ParsedPayment::default()
        };
    }
    for rules in PROVIDERS {
        let parsed = parse_with_rules(body, rules);
        if parsed.error.is_none() {
            return parsed;
        }
    }
    ParsedPayment {
        received: true,
        error: Some(ERROR_UNRECOGNIZED.to_string()),
        ..ParsedPayment::default()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn parses_bkash_message() {
        let p = parse_provider(
            "bkash",
            "You have received Tk 1,250.50 from 01712345678. TrxID: 9H8G7F6E5D. Reference: ORDER-42",
        );
        assert_eq!(p.amount.as_deref(), Some("1250.50"));
        assert_eq!(p.amount_paisa, Some(125050));
        assert_eq!(p.trx_id.as_deref(), Some("9H8G7F6E5D"));
        assert_eq!(p.reference.as_deref(), Some("ORDER-42"));
        assert_eq!(p.sender_number.as_deref(), Some("01712345678"));
        assert!(p.error.is_none());
    }

    #[test]
    fn parses_nagad_txnid_message() {
        let p = parse_provider(
            "nagad",
            "Nagad: Money Received. Tk 750.00 from 01800000000. TxnID: 6A7B8C9D. Ref: order-9.",
        );
        assert_eq!(p.amount_paisa, Some(75000));
        assert_eq!(p.trx_id.as_deref(), Some("6A7B8C9D"));
        assert_eq!(p.reference.as_deref(), Some("order-9"));
    }

    #[test]
    fn parses_rocket_message() {
        let p = parse_provider(
            "rocket",
            "Rocket: You have received Tk 1,000.00 from 01711111111. TxnID: 1234ABCD. Reference: order-10.",
        );
        assert_eq!(p.amount_paisa, Some(100000));
        assert_eq!(p.trx_id.as_deref(), Some("1234ABCD"));
    }

    #[test]
    fn providers_are_distinct() {
        // A TxnID style message must not be read as a bKash message.
        let p = parse_provider(
            "bkash",
            "Nagad: Money Received. Tk 750.00 from 01800000000. TxnID: 6A7B8C9D.",
        );
        assert_eq!(p.trx_id, None);
        assert_eq!(p.error.as_deref(), Some(ERROR_UNRECOGNIZED));
    }

    #[test]
    fn unknown_provider_is_reported() {
        let p = parse_provider("someotherwallet", "You have received Tk 10.00 from 01700000000.");
        assert_eq!(p.error.as_deref(), Some(ERROR_UNKNOWN_PROVIDER));
    }

    #[test]
    fn otp_is_refused() {
        let p = parse_provider("bkash", "Your bKash verification code is 123456. Do not share this OTP.");
        assert_eq!(p.error.as_deref(), Some(ERROR_SENSITIVE));
    }

    #[test]
    fn balance_only_is_not_a_payment() {
        let p = parse_provider("bkash", "Your balance is Tk 9,999.00. TrxID BALANCE123.");
        assert_eq!(p.error.as_deref(), Some(ERROR_NOT_RECEIVED));
    }

    #[test]
    fn a_payer_number_is_never_read_as_an_amount() {
        let p = parse_provider(
            "bkash",
            "Tk 450.50 has been received from 01700000000. TrxID BEFORE1234.",
        );
        assert_eq!(p.amount_paisa, Some(45050));
    }

    #[test]
    fn reference_stops_at_the_sentence_end() {
        let p = parse_provider(
            "bkash",
            "You have received Tk 1,250.00 from 01700000000. TrxID FAKE12345A. Reference: order-8. Your new balance is Tk 500.00.",
        );
        assert_eq!(p.reference.as_deref(), Some("order-8"));
    }

    #[test]
    fn fallback_parser_finds_a_provider() {
        let p = parse("You have received Tk 500.00 from 01712345678. TrxID ABC123XYZ9");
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
