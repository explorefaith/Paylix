package bd.swippay.app

import android.content.Context
import android.util.Log
import org.json.JSONArray
import org.json.JSONObject

data class PaymentRecord(
    val id: String,
    val provider: String,
    val senderId: String,
    val amount: String?,
    val trxId: String?,
    val reference: String?,
    val receivedAt: String,
    val status: String,
    val attempts: Int,
    val parseError: String? = null,
)

object MessageStore {
    private const val file = "swippay_history"
    private const val tag = "SwipPayHistory"
    private const val key = "records"
    private const val maxRecords = 500

    private fun prefs(context: Context) = context.getSharedPreferences(file, Context.MODE_PRIVATE)

    @Synchronized
    fun add(context: Context, id: String, provider: String, senderId: String, body: String, receivedAt: String) {
        val parsed = PaymentParsing.parse(provider, body)
        val records = read(context).toMutableList()
        records.add(
            0,
            PaymentRecord(
                id = id,
                provider = provider,
                senderId = senderId,
                amount = parsed.amount,
                trxId = parsed.trxId,
                reference = parsed.reference,
                receivedAt = receivedAt,
                status = "waiting",
                attempts = 0,
                parseError = parsed.error,
            ),
        )
        while (records.size > maxRecords) records.removeAt(records.lastIndex)
        write(context, records)
    }

    @Synchronized
    fun mark(context: Context, id: String, status: String, attempts: Int) {
        val records = read(context).map {
            if (it.id == id) it.copy(status = status, attempts = attempts) else it
        }
        write(context, records)
    }

    @Synchronized
    fun all(context: Context): List<PaymentRecord> {
        return read(context).sortedByDescending { it.receivedAt }
    }

    @Synchronized
    fun clear(context: Context) {
        prefs(context).edit().remove(key).commit()
    }

    private fun read(context: Context): List<PaymentRecord> {
        val stored = prefs(context).getString(key, null) ?: return emptyList()
        return try {
            val json = JSONArray(LocalCipher.decrypt(stored))
            List(json.length()) { index ->
                val item = json.getJSONObject(index)
                PaymentRecord(
                    id = item.getString("id"),
                    provider = item.optString("provider", "bkash"),
                    senderId = item.optString("sender_id", ""),
                    amount = item.optString("amount", "").takeIf { it.isNotEmpty() },
                    trxId = item.optString("trx_id", "").takeIf { it.isNotEmpty() },
                    reference = item.optString("reference", "").takeIf { it.isNotEmpty() },
                    receivedAt = item.optString("received_at", ""),
                    status = item.optString("status", "waiting"),
                    attempts = item.optInt("attempts", 0),
                    parseError = item.optString("parse_error", "").takeIf { it.isNotEmpty() },
                )
            }
        } catch (exception: Exception) {
            Log.w(tag, "Encrypted payment history could not be read; it was reset.")
            prefs(context).edit().remove(key).apply()
            emptyList()
        }
    }

    private fun write(context: Context, records: List<PaymentRecord>) {
        val array = JSONArray()
        for (record in records) {
            array.put(
                JSONObject()
                    .put("id", record.id)
                    .put("provider", record.provider)
                    .put("sender_id", record.senderId)
                    .put("amount", record.amount ?: "")
                    .put("trx_id", record.trxId ?: "")
                    .put("reference", record.reference ?: "")
                    .put("received_at", record.receivedAt)
                    .put("status", record.status)
                    .put("attempts", record.attempts)
                    .put("parse_error", record.parseError ?: ""),
            )
        }
        prefs(context).edit().putString(key, LocalCipher.encrypt(array.toString())).commit()
    }
}
