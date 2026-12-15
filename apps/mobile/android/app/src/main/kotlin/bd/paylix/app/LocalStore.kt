package bd.paylix.app

import android.content.Context
import android.util.Log
import org.json.JSONArray

data class DeviceSettings(
    val serverUrl: String,
    val deviceId: String,
    val secret: String,
    val senders: List<String>,
    val enabled: Boolean,
    /** The server configuration version this phone last saw. */
    val configVersion: Int = 1,
)

object LocalStore {
    private const val file = "paylix_device"
    private const val tag = "SwipPayStore"
    private const val keyServer = "server_url"
    private const val keyDevice = "device_id"
    private const val keySecret = "device_secret"
    private const val keySenders = "senders"
    private const val keyEnabled = "enabled"
    private const val keyConfigVersion = "config_version"

    private fun prefs(context: Context) = context.getSharedPreferences(file, Context.MODE_PRIVATE)

    fun save(context: Context, settings: DeviceSettings): Boolean {
        val encrypted = LocalCipher.encrypt(settings.secret)
        return prefs(context).edit()
            .putString(keyServer, settings.serverUrl)
            .putString(keyDevice, settings.deviceId)
            .putString(keySecret, encrypted)
            .putString(keySenders, JSONArray(settings.senders).toString())
            .putBoolean(keyEnabled, settings.enabled)
            .putInt(keyConfigVersion, settings.configVersion)
            .commit()
    }

    fun settings(context: Context): DeviceSettings? {
        val prefs = prefs(context)
        val serverUrl = prefs.getString(keyServer, null) ?: return null
        val deviceId = prefs.getString(keyDevice, null) ?: return null
        val encrypted = prefs.getString(keySecret, null) ?: return null
        val secret = try {
            LocalCipher.decrypt(encrypted)
        } catch (exception: Exception) {
            Log.w(tag, "Stored device secret could not be read.")
            return null
        }
        val senders = try {
            val array = JSONArray(prefs.getString(keySenders, "[]"))
            List(array.length()) { index -> array.getString(index) }
        } catch (exception: Exception) {
            Log.w(tag, "Stored sender list could not be read.")
            emptyList()
        }
        return DeviceSettings(
            serverUrl,
            deviceId,
            secret,
            senders,
            prefs.getBoolean(keyEnabled, false),
            prefs.getInt(keyConfigVersion, 1),
        )
    }

    fun setEnabled(context: Context, enabled: Boolean): Boolean {
        return prefs(context).edit().putBoolean(keyEnabled, enabled).commit()
    }

    fun setSenders(context: Context, senders: List<String>): Boolean {
        return prefs(context).edit().putString(keySenders, JSONArray(senders).toString()).commit()
    }

    fun setConfigVersion(context: Context, version: Int): Boolean {
        return prefs(context).edit().putInt(keyConfigVersion, version).commit()
    }

    fun clear(context: Context): Boolean {
        return prefs(context).edit().clear().commit()
    }
}
