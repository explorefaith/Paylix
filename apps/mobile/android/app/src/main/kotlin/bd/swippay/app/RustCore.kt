package bd.swippay.app

import org.json.JSONObject


object RustCore {
    init {
        try {
            System.loadLibrary("swippay_core")
        } catch (_: UnsatisfiedLinkError) {
        }
    }

    external fun swippayPing(): String
    external fun swippayParse(body: String): String
    external fun swippayParseProvider(provider: String, body: String): String
    external fun swippayUpload(
        settingsJson: String,
        provider: String,
        senderId: String,
        body: String,
        receivedAt: String,
    ): String
    external fun swippayHeartbeat(settingsJson: String): String
    external fun swippayPair(serverUrl: String, code: String, deviceName: String): String

    fun available(): Boolean = try {
        swippayPing() == "ok"
    } catch (_: UnsatisfiedLinkError) {
        false
    } catch (_: Exception) {
        false
    }

    fun settingsJson(settings: DeviceSettings): String = JSONObject()
        .put("server_url", settings.serverUrl)
        .put("device_id", settings.deviceId)
        .put("secret", settings.secret)
        
        
        .put("config_version", settings.configVersion)
        .put("app_version", AppInfo.VERSION)
        .put("model", android.os.Build.MODEL)
        .put("android_version", android.os.Build.VERSION.RELEASE)
        .put("monitoring_enabled", settings.enabled)
        .toString()

    
    fun uploadOutcome(settings: DeviceSettings, message: QueuedMessage): UploadOutcome {
        return try {
            val json = JSONObject(
                swippayUpload(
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
                
                Regex("returned (401|403|422)").containsMatchIn(errorText) -> UploadOutcome.DROP
                else -> UploadOutcome.RETRY
            }
        } catch (_: Exception) {
            UploadOutcome.RETRY
        }
    }

    fun heartbeat(settings: DeviceSettings): Boolean {
        return try {
            val json = JSONObject(swippayHeartbeat(settingsJson(settings)))
            json.optBoolean("ok", false)
        } catch (_: Exception) {
            false
        }
    }

    
    fun parse(provider: String, body: String): ParsedPayment? {
        return try {
            decode(swippayParseProvider(provider, body))
        } catch (_: UnsatisfiedLinkError) {
            null
        } catch (_: Exception) {
            null
        }
    }

    
    fun parse(body: String): ParsedPayment? {
        return try {
            decode(swippayParse(body))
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
