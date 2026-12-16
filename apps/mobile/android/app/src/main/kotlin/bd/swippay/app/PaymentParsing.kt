package bd.swippay.app


object PaymentParsing {
    fun parse(provider: String, body: String): ParsedPayment {
        RustCore.parse(provider, body)?.let { parsed ->
            if (parsed.error != null || parsed.trxId != null || parsed.amount != null) {
                return parsed
            }
        }
        return PaymentParser.parse(provider, body)
    }

    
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

    
    val SENSITIVE = Regex(
        "\\b(otp|pin|one[- ]time|verification code|passcode|password)\\b",
        RegexOption.IGNORE_CASE,
    )
}
