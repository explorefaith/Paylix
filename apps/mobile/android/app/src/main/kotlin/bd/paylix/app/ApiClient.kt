package bd.paylix.app

import org.json.JSONObject
import java.io.IOException
import java.net.HttpURLConnection
import java.net.URL
import java.security.MessageDigest
import java.util.UUID
import javax.crypto.Mac
import javax.crypto.spec.SecretKeySpec

class ApiException(message: String) : Exception(message)

data class PairResult(val deviceId: String, val secret: String)

/** Khali ekhane HTTP hoy. Prottek device request e HMAC-SHA256 signature jay. */
object ApiClient {
    @Throws(ApiException::class)
    fun pair(serverUrl: String, code: String, deviceName: String): PairResult {
        val base = serverUrl.trimEnd('/')
        val payload = JSONObject().put("code", code).put("device_name", deviceName).toString()
        val (status, body) = post(base + "/v1/pair", payload, null)
        val json = decode(body)
        if (status !in 200..299) throw ApiException(json.optString("error").ifEmpty { "Pairing failed." })
        val device = json.optJSONObject("device") ?: throw ApiException("The server returned an invalid response.")
        return PairResult(
            deviceId = device.optString("id"),
            secret = json.optString("secret"),
        )
    }

    @Throws(ApiException::class)
    fun senders(config: DeviceConfig): List<AllowedSender> {
        val path = "/v1/device/senders"
        val (status, body) = get(config, path)
        val json = decode(body)
        if (status !in 200..299) throw ApiException(json.optString("error").ifEmpty { "Could not load allowed senders." })
        val array = json.optJSONArray("allowed_senders") ?: return emptyList()
        val result = mutableListOf<AllowedSender>()
        for (i in 0 until array.length()) {
            val item = array.optJSONObject(i) ?: continue
            result.add(
                AllowedSender(
                    id = item.optString("id"),
                    provider = item.optString("provider"),
                    senderId = item.optString("sender_id"),
                )
            )
        }
        return result
    }

    private fun decode(body: String): JSONObject {
        return try {
            JSONObject(body)
        } catch (_: Exception) {
            throw ApiException("The server returned an invalid response.")
        }
    }

    private fun headers(config: DeviceConfig?, method: String, path: String, body: ByteArray): Map<String, String> {
        if (config == null) return mapOf("Content-Type" to "application/json", "Accept" to "application/json")
        val timestamp = (System.currentTimeMillis() / 1000).toString()
        val nonce = UUID.randomUUID().toString().replace("-", "")
        val bodyHash = MessageDigest.getInstance("SHA-256").digest(body).joinToString("") { "%02x".format(it) }
        val signingText = listOf(method.uppercase(), path, timestamp, nonce, bodyHash).joinToString("\n")
        val mac = Mac.getInstance("HmacSHA256")
        mac.init(SecretKeySpec(config.secret.toByteArray(Charsets.UTF_8), "HmacSHA256"))
        val signature = mac.doFinal(signingText.toByteArray(Charsets.UTF_8)).joinToString("") { "%02x".format(it) }
        return mapOf(
            "Content-Type" to "application/json",
            "Accept" to "application/json",
            "X-Device-Id" to config.deviceId,
            "X-Timestamp" to timestamp,
            "X-Nonce" to nonce,
            "X-Signature" to signature,
        )
    }

    @Throws(ApiException::class)
    private fun post(urlText: String, payload: String, config: DeviceConfig?): Pair<Int, String> {
        val body = payload.toByteArray(Charsets.UTF_8)
        val path = try { URL(urlText).path } catch (_: Exception) { "" }
        var connection: HttpURLConnection? = null
        return try {
            connection = (URL(urlText).openConnection() as HttpURLConnection).apply {
                requestMethod = "POST"
                connectTimeout = 15_000
                readTimeout = 15_000
                doOutput = true
                setFixedLengthStreamingMode(body.size)
                headers(config, "POST", path, body).forEach { (k, v) -> setRequestProperty(k, v) }
                outputStream.use { it.write(body) }
            }
            val code = connection.responseCode
            val stream = if (code in 200..299) connection.inputStream else connection.errorStream
            val text = stream?.readBytes()?.toString(Charsets.UTF_8) ?: ""
            code to text
        } catch (error: IOException) {
            throw ApiException("Could not reach the server. Check the connection.")
        } finally {
            connection?.disconnect()
        }
    }

    @Throws(ApiException::class)
    private fun get(config: DeviceConfig, path: String): Pair<Int, String> {
        val urlText = config.serverUrl.trimEnd('/') + path
        var connection: HttpURLConnection? = null
        return try {
            connection = (URL(urlText).openConnection() as HttpURLConnection).apply {
                requestMethod = "GET"
                connectTimeout = 15_000
                readTimeout = 15_000
                headers(config, "GET", path, ByteArray(0)).forEach { (k, v) -> setRequestProperty(k, v) }
            }
            val code = connection.responseCode
            val stream = if (code in 200..299) connection.inputStream else connection.errorStream
            val text = stream?.readBytes()?.toString(Charsets.UTF_8) ?: ""
            code to text
        } catch (error: IOException) {
            throw ApiException("Could not reach the server. Check the connection.")
        } finally {
            connection?.disconnect()
        }
    }
}
