package bd.paylix.app

import android.content.Context
import org.json.JSONArray
import org.json.JSONObject

/** Saves the paired device config. Secret is encrypted with the Android Keystore. */
object DeviceStore {
    private const val file = "paylix_ui_device"

    private fun prefs(context: Context) = context.getSharedPreferences(file, Context.MODE_PRIVATE)

    fun load(context: Context): DeviceConfig? {
        val raw = prefs(context).getString("config", null) ?: return null
        return try {
            val json = JSONObject(LocalCipher.decrypt(raw))
            DeviceConfig(
                serverUrl = json.optString("server_url"),
                deviceId = json.optString("device_id"),
                secret = json.optString("secret"),
                deviceName = json.optString("device_name"),
                senderIds = json.optJSONArray("sender_ids")?.let { arr ->
                    List(arr.length()) { arr.optString(it) }
                } ?: emptyList(),
            )
        } catch (_: Exception) {
            null
        }
    }

    fun save(context: Context, config: DeviceConfig): Boolean {
        val json = JSONObject()
            .put("server_url", config.serverUrl)
            .put("device_id", config.deviceId)
            .put("secret", config.secret)
            .put("device_name", config.deviceName)
            .put("sender_ids", JSONArray(config.senderIds))
        val encrypted = try {
            LocalCipher.encrypt(json.toString())
        } catch (_: Exception) {
            return false
        }
        return prefs(context).edit().putString("config", encrypted).commit()
    }

    fun clear(context: Context): Boolean = prefs(context).edit().clear().commit()
}
