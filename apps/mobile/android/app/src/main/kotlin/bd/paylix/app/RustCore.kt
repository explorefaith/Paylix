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
    external fun paylixParseProvider(provider: String, body: String): String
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
        // The server records the configuration version with every message, so
        // evidence can be tied to the exact phone configuration that produced it.
        .put("config_version", settings.configVersion)
        .put("app_version", AppInfo.VERSION)
        .put("monitoring_enabled", settings.enabled)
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

    /**
     * Provider aware parse. The provider comes from the trusted sender record,
     * so the rules used are the ones for the address the message arrived from.
     * Returns null when the Rust core is unavailable, so the caller can use the
     * Kotlin fallback.
     */
    fun parse(provider: String, body: String): ParsedPayment? {
        return try {
            decode(paylixParseProvider(provider, body))
        } catch (_: UnsatisfiedLinkError) {
            null
        } catch (_: Exception) {
            null
        }
    }

    /** Provider agnostic parse: each provider's rules are tried in turn. */
    fun parse(body: String): ParsedPayment? {
        return try {
            decode(paylixParse(body))
        } catch (_: UnsatisfiedLinkError) {
            null
        } catch (_: Exception) {
            null
        }
    }

    private fun decode(json: String): ParsedPayment {
        val value = JSONObject(json)
        return ParsedPayment(
            provider = value.optString("provider").takeIf { it.isNotEmpty() && it != "null" },
            amount = value.optString("amount").takeIf { it.isNotEmpty() && it != "null" },
            trxId = value.optString("trx_id").takeIf { it.isNotEmpty() && it != "null" },
            reference = value.optString("reference").takeIf { it.isNotEmpty() && it != "null" },
            senderNumber = value.optString("sender_number").takeIf { it.isNotEmpty() && it != "null" },
            received = value.optBoolean("received", false),
            error = value.optString("error").takeIf { it.isNotEmpty() && it != "null" },
        )
    }
}

enum class UploadOutcome { DELIVERED, DROP, RETRY }

data class ParsedPayment(
    val provider: String? = null,
    val amount: String? = null,
    val trxId: String? = null,
    val reference: String? = null,
    val senderNumber: String? = null,
    val received: Boolean = false,
    val error: String? = null,
)
