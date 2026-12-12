package bd.paylix.app

import org.json.JSONObject

/**
 * Thin JNI bridge to the Rust core (libpaylix_core.so).
 * All heavy work — SMS parsing, HMAC signing, API upload — happens in Rust.
 * Kotlin only passes strings in and reads JSON back.
 */
object RustCore {
    init {
        System.loadLibrary("paylix_core")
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

    fun available(): Boolean = try {
        paylixPing() == "ok"
    } catch (error: UnsatisfiedLinkError) {
        false
    }

    fun settingsJson(settings: DeviceSettings): String = JSONObject()
        .put("server_url", settings.serverUrl)
        .put("device_id", settings.deviceId)
        .put("secret", settings.secret)
        .toString()

    /** Rust returns ok or an error text; both mean we must decide retry vs drop outside. */
    fun uploadOutcome(settings: DeviceSettings, message: QueuedMessage): UploadOutcome {
        return try {
            val json = JSONObject(paylixUpload(
                settingsJson(settings),
                message.provider,
                message.senderId,
                message.body,
                message.receivedAt,
            ))
            when {
                json.optBoolean("ok", false) -> UploadOutcome.DELIVERED
                json.optString("error").contains("status", true) -> UploadOutcome.DROP
                else -> UploadOutcome.RETRY
            }
        } catch (error: Exception) {
            UploadOutcome.RETRY
        }
    }

    fun heartbeat(settings: DeviceSettings): Boolean {
        return try {
            val json = JSONObject(paylixHeartbeat(settingsJson(settings)))
            json.optBoolean("ok", false)
        } catch (error: Exception) {
            false
        }
    }

    fun parse(body: String): ParsedPayment {
        return try {
            val json = JSONObject(paylixParse(body))
            ParsedPayment(
                amount = json.optString("amount").takeIf { it.isNotEmpty() },
                trxId = json.optString("trx_id").takeIf { it.isNotEmpty() },
                reference = json.optString("reference").takeIf { it.isNotEmpty() },
            )
        } catch (error: Exception) {
            ParsedPayment(null, null, null)
        }
    }
}
