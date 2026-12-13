package bd.paylix.app

/**
 * The one place the app parses an SMS body.
 *
 * The Rust core does the work when it loads; the Kotlin parser is a fallback for
 * a device where the native library is missing. Both apply the same
 * provider-specific rules, so the values shown on the phone match what the
 * server will extract with the same provider.
 *
 * The provider is always the one recorded for the originating address in the
 * trusted sender list. It is never taken from the message body.
 */
object PaymentParsing {
    fun parse(provider: String, body: String): ParsedPayment {
        RustCore.parse(provider, body)?.let { parsed ->
            if (parsed.error != null || parsed.trxId != null || parsed.amount != null) {
                return parsed
            }
        }
        return PaymentParser.parse(provider, body)
    }

    /** Provider agnostic parse, for showing a message that is not yet configured. */
    fun parse(body: String): ParsedPayment {
        RustCore.parse(body)?.let { parsed ->
            if (parsed.error != null || parsed.trxId != null || parsed.amount != null) {
                return parsed
            }
        }
        for (provider in TRUSTED_PROVIDERS) {
            val parsed = PaymentParser.parse(provider, body)
            if (parsed.error == null) return parsed
        }
        return ParsedPayment(error = "unrecognized message")
    }

    val TRUSTED_PROVIDERS = listOf("bkash", "nagad", "rocket")

    /**
     * A message that looks like a credential is dropped before anything else
     * looks at it: an OTP, a PIN or a password is never a payment, and it is
     * never stored, shown or uploaded.
     *
     * Both paths that handle a message body use this one pattern — the live SMS
     * receiver and the inbox import — so neither can drift from the other.
     */
    val SENSITIVE = Regex(
        "\\b(otp|pin|one[- ]time|verification code|passcode|password)\\b",
        RegexOption.IGNORE_CASE,
    )
}
