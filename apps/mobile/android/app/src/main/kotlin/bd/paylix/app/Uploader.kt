package bd.paylix.app

import android.content.Context
import android.util.Log
import org.json.JSONObject
import java.io.IOException
import java.net.HttpURLConnection
import java.net.URL
import java.security.GeneralSecurityException
import java.security.MessageDigest
import java.util.UUID
import javax.crypto.Mac
import javax.crypto.spec.SecretKeySpec

enum class UploadOutcome { DELIVERED, DROP, RETRY }

object Uploader {
    private const val tag = "PaylixUpload"
    private const val messagesPath = "/v1/device/messages"
    private const val heartbeatPath = "/v1/device/heartbeat"

    fun upload(context: Context, message: QueuedMessage): UploadOutcome {
        val settings = LocalStore.settings(context) ?: return UploadOutcome.RETRY
        val payload = JSONObject()
            .put("provider", message.provider)
            .put("sender_id", message.senderId)
            .put("body", message.body)
            .put("received_at", message.receivedAt)
            .toString()
        return try {
            when (val code = post(settings, messagesPath, payload)) {
                in 200..299 -> UploadOutcome.DELIVERED
                401, 403, 422 -> UploadOutcome.DROP
                else -> {
                    if (code > 0) Log.w(tag, "Upload returned status $code; it will retry.")
                    UploadOutcome.RETRY
                }
            }
        } catch (exception: IOException) {
            Log.w(tag, "Upload failed while offline; it will retry.")
            UploadOutcome.RETRY
        } catch (exception: GeneralSecurityException) {
            Log.w(tag, "Upload signing failed; it will retry.")
            UploadOutcome.RETRY
        } catch (exception: IllegalArgumentException) {
            Log.w(tag, "Stored server URL is invalid; upload will retry.")
            UploadOutcome.RETRY
        }
    }

    fun heartbeat(context: Context, settings: DeviceSettings): Boolean {
        return try {
            post(settings, heartbeatPath, "{}") in 200..299
        } catch (exception: IOException) {
            Log.w(tag, "Heartbeat failed.")
            false
        } catch (exception: GeneralSecurityException) {
            Log.w(tag, "Heartbeat signing failed.")
            false
        }
    }

    private fun post(settings: DeviceSettings, path: String, payload: String): Int {
        val body = payload.toByteArray(Charsets.UTF_8)
        val timestamp = (System.currentTimeMillis() / 1000).toString()
        val nonce = UUID.randomUUID().toString().replace("-", "")
        val bodyHash = MessageDigest.getInstance("SHA-256").digest(body).joinToString("") { "%02x".format(it) }
        val signing = listOf("POST", path, timestamp, nonce, bodyHash).joinToString("\n")
        val mac = Mac.getInstance("HmacSHA256")
        mac.init(SecretKeySpec(settings.secret.toByteArray(Charsets.UTF_8), "HmacSHA256"))
        val signature = mac.doFinal(signing.toByteArray(Charsets.UTF_8)).joinToString("") { "%02x".format(it) }

        var connection: HttpURLConnection? = null
        try {
            val url = URL(settings.serverUrl.trimEnd('/') + path)
            connection = url.openConnection() as HttpURLConnection
            connection.requestMethod = "POST"
            connection.connectTimeout = 15_000
            connection.readTimeout = 15_000
            connection.doOutput = true
            connection.setFixedLengthStreamingMode(body.size)
            connection.setRequestProperty("Content-Type", "application/json")
            connection.setRequestProperty("Accept", "application/json")
            connection.setRequestProperty("X-Device-Id", settings.deviceId)
            connection.setRequestProperty("X-Timestamp", timestamp)
            connection.setRequestProperty("X-Nonce", nonce)
            connection.setRequestProperty("X-Signature", signature)
            connection.outputStream.use { it.write(body) }
            val code = connection.responseCode
            val stream = if (code in 200..299) connection.inputStream else connection.errorStream
            stream?.use { input ->
                val buffer = ByteArray(1024)
                while (input.read(buffer) != -1) {
                }
            }
            return code
        } finally {
            connection?.disconnect()
        }
    }
}
