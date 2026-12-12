package bd.paylix.app

/** Fallback only, used when the Rust library cannot load. */
object PaymentParser {
    private val amountPattern = Regex("""(?:Tk|BDT|৳)\s*([0-9][0-9,]*(?:\.[0-9]{1,2})?)""", RegexOption.IGNORE_CASE)
    private val trxPattern = Regex("""(?:Trx\s?ID|Transaction\s?ID|Txn\s?ID)\s*[:#-]?\\s*([A-Za-z0-9]{6,32})""", RegexOption.IGNORE_CASE)

    fun parse(body: String): ParsedPayment {
        val amount = amountPattern.find(body)?.groupValues?.getOrNull(1)?.replace(",", "")?.trim()
        val trx = trxPattern.find(body)?.groupValues?.getOrNull(1)?.trim()
        return ParsedPayment(
            amount = amount?.takeIf { it.isNotEmpty() && it.any(Char::isDigit) },
            trxId = trx?.takeIf { it.isNotEmpty() },
            reference = null,
        )
    }
}
