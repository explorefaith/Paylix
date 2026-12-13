package bd.paylix.app

/**
 * Kotlin fallback parser, used only when the Rust core cannot load.
 *
 * It mirrors the Rust rules: each provider has its own TrxID marker, the amount
 * must carry a currency marker inside the received clause, and a message that is
 * not a received payment is refused rather than guessed at. Every rule is
 * unconfirmed: no real provider sample has been tested.
 */
object PaymentParser {
    private val sensitive = Regex(
        """\b(otp|pin|one[- ]time|verification code|passcode|password)\b""",
        RegexOption.IGNORE_CASE,
    )
    private val received = Regex("""\b(received|credited|deposited)\b|জমা""", RegexOption.IGNORE_CASE)
    private val amountAfter = Regex(
        """\b(?:received|credited|deposited)\b[^0-9৳]{0,24}(?:Tk|BDT|৳)\s*([0-9][0-9,]*(?:\.[0-9]{1,2})?)""",
        RegexOption.IGNORE_CASE,
    )
    private val amountBefore = Regex(
        """(?:Tk|BDT|৳)\s*([0-9][0-9,]*(?:\.[0-9]{1,2})?)\s+(?:has been\s+|was\s+|is\s+)?(?:received|credited|deposited)""",
        RegexOption.IGNORE_CASE,
    )
    private val senderPattern = Regex("""\bfrom\s+(\+?[0-9][0-9 ]{9,15})""", RegexOption.IGNORE_CASE)
    private val referenceTail = Regex(
        """\b(?:ref(?:erence)?|remarks?|note)\b\s*[:#-]?\s*([^.!?;\n]{1,80})""",
        RegexOption.IGNORE_CASE,
    )

    private val trxMarkers = mapOf(
        "bkash" to listOf("Trx ID", "TrxID"),
        "nagad" to listOf("Txn ID", "TxnID", "Trx ID", "Transaction ID"),
        "rocket" to listOf("Txn ID", "TxnID", "Trx ID", "Transaction ID"),
    )

    private val trxLengths = mapOf(
        "bkash" to (8 to 20),
        "nagad" to (6 to 24),
        "rocket" to (6 to 24),
    )

    private val referenceStopWords = setOf(
        "fee", "balance", "bal", "trx", "trxid", "txn", "txnid", "transaction", "your", "you",
        "this", "thank", "for", "using", "new", "amount", "at", "on", "from", "to", "sent",
        "bdt", "tk", "fake", "test", "data", "only", "message", "sample", "is",
    )

    fun parse(provider: String, body: String): ParsedPayment {
        val key = provider.trim().lowercase()
        if (sensitive.containsMatchIn(body)) {
            return ParsedPayment(provider = key, error = "otp or pin message")
        }
        val markers = trxMarkers[key]
            ?: return ParsedPayment(provider = key, error = "unknown provider")
        if (!received.containsMatchIn(body)) {
            return ParsedPayment(provider = key, error = "not a received payment message")
        }
        val amount = (amountAfter.find(body) ?: amountBefore.find(body))
            ?.groupValues?.getOrNull(1)?.replace(",", "")?.trim()
            ?.takeIf { it.isNotEmpty() && it.any(Char::isDigit) }
        val trx = findTrx(body, markers, trxLengths.getValue(key))
        val sender = senderPattern.find(body)?.groupValues?.getOrNull(1)
            ?.filter(Char::isDigit)?.takeIf { it.length in 11..15 }
        val error = when {
            amount == null || trx == null || sender == null -> "unrecognized message"
            else -> null
        }
        return ParsedPayment(
            provider = key,
            amount = amount,
            trxId = trx,
            reference = referenceTail.find(body)?.groupValues?.getOrNull(1)?.let(::cleanReference),
            senderNumber = sender,
            received = true,
            error = error,
        )
    }

    private fun findTrx(body: String, markers: List<String>, length: Pair<Int, Int>): String? {
        for (marker in markers) {
            val index = body.indexOf(marker, ignoreCase = true)
            if (index < 0) continue
            val rest = body.substring(index + marker.length)
                .trimStart(' ', ':', '#', '-')
            val value = rest.takeWhile { it.isLetterOrDigit() }
            if (value.length in length.first..length.second) return value.uppercase()
        }
        return null
    }

    private fun cleanReference(tail: String): String? {
        val kept = mutableListOf<String>()
        for (word in tail.split(Regex("\\s+"))) {
            if (kept.size == 4) break
            val cleaned = word.trim('.', ',', ';', ':', '!', '?', '"', '\'', '(', ')', '[', ']')
            if (cleaned.isEmpty()) break
            if (cleaned.lowercase() in referenceStopWords) break
            kept.add(cleaned)
        }
        return kept.joinToString(" ").takeIf { it.isNotEmpty() }
    }
}
