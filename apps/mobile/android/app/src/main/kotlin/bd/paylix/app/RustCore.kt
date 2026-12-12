package bd.paylix.app

import org.json.JSONObject

/** Thin JNI bridge to the Rust core (libpaylix_core.so). Heavy work is in Rust. */
object RustCore {
    init {
        try {
            System.loadLibrary("paylix_core")
        } catch (_: UnsatisfiedLinkError) {
        }
    }

    external fun paylixPing(): String
    external fun paylixParse(body: String): String
    external fun paylixUpload(
        settingsJson: String,
        provider: String,
        senderId: String,
        body: String,
        receivedAt: String,
    ): String
    external fun paylixHeartbeat(settingsJson: String): String
    external fun paylixPair(serverUrl: String, code: String, deviceName: String): String

    fun available(): Boolean = try {
        paylixPing() == "ok"
    } catch (_: UnsatisfiedLinkError) {
        false
    } catch (_: Exception) {
        false
    }

    fun settingsJson(settings: DeviceSettings): String = JSONObject()
        .put("server_url", settings.serverUrl)
        .put("device_id", settings.deviceId)
        .put("secret", settings.secret)
        .toString()

    /** 2xx = delivered. 401/403/422 = final drop. Everything else = retry later. */
    fun uploadOutcome(settings: DeviceSettings, message: QueuedMessage): UploadOutcome {
        return try {
            val json = JSONObject(
                paylixUpload(
                    settingsJson(settings),
                    message.provider,
                    message.senderId,
                    message.body,
                    message.receivedAt,
                )
            )
            val errorText = json.optString("error")
            when {
                json.optBoolean("ok", false) -> UploadOutcome.DELIVERED
                // Rust error text is like "server returned 422: ..." for HTTP errors.
                Regex("returned (401|403|422)").containsMatchIn(errorText) -> UploadOutcome.DROP
                else -> UploadOutcome.RETRY
            }
        } catch (_: Exception) {
            UploadOutcome.RETRY
        }
    }

    fun heartbeat(settings: DeviceSettings): Boolean {
        return try {
            val json = JSONObject(paylixHeartbeat(settingsJson(settings)))
            json.optBoolean("ok", false)
        } catch (_: Exception) {
            false
        }
    }

    fun parse(body: String): ParsedPayment {
        return try {
            val json = JSONObject(paylixParse(body))
            ParsedPayment(
                amount = json.optString("amount").takeIf { it.isNotEmpty() && it != "null" },
                trxId = json.optString("trx_id").takeIf { it.isNotEmpty() && it != "null" },
                reference = json.optString("reference").takeIf { it.isNotEmpty() && it != "null" },
            )
        } catch (_: Exception) {
            ParsedPayment(null, null, null)
        }
    }
}

enum class UploadOutcome { DELIVERED, DROP, RETRY }

data class ParsedPayment(
    val amount: String?,
    val trxId: String?,
    val reference: String?,
)
