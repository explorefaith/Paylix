package bd.paylix.app

import org.json.JSONArray
import org.json.JSONObject
import java.io.IOException
import java.net.HttpURLConnection
import java.net.URL
import java.security.MessageDigest
import java.util.UUID
import javax.crypto.Mac
import javax.crypto.spec.SecretKeySpec

/**
 * An API failure.
 *
 * [retryable] marks the failures that are worth trying again: the host had to
 * wake up, a gateway was busy, the connection dropped. A refusal that came from
 * the server itself — a bad signature, a refused sender, a rejected address — is
 * never retried, because it would fail the same way every time.
 */
class ApiException(message: String, val retryable: Boolean = false) : Exception(message)

data class PairResult(val deviceId: String, val secret: String)

/** All HTTP lives here. Every device request carries an HMAC-SHA256 signature. */
object ApiClient {
    /**
     * The API runs on a free host that sleeps when idle, and the first request
     * of the day pays for the cold start — the site proxy in front of it allows
     * itself sixty seconds for exactly that reason. A read timeout below that
     * turns a slow start into a failed one, which is what made adding a trusted
     * sender look like it did nothing. Connecting is quicker than the server is
     * slow, so its timeout stays short.
     */
    private const val CONNECT_TIMEOUT_MS = 20_000
    private const val READ_TIMEOUT_MS = 75_000

    /** One call, two retries, so a transient gateway error is absorbed. */
    private const val ATTEMPTS = 3
    private val RETRY_BACKOFF_MS = longArrayOf(1_000, 3_000)

    @Throws(ApiException::class)
    fun pair(serverUrl: String, code: String, deviceName: String): PairResult {
        val base = serverUrl.trimEnd('/')
        val payload = JSONObject().put("code", code).put("device_name", deviceName).toString()
        val (status, body) = post(base + "/v1/pair", payload, null)
        val json = checked(status, body, "Pairing failed.")
        val device = json.optJSONObject("device") ?: throw ApiException("The server returned an invalid response.")
        return PairResult(
            deviceId = device.optString("id"),
            secret = json.optString("secret"),
        )
    }

    /**
     * The trusted sender list, read from the server. The server is the only
     * judge of trust, so the phone mirrors this list rather than deciding it.
     */
    @Throws(ApiException::class)
    fun senders(config: DeviceConfig): List<AllowedSender> {
        val (status, body) = get(config, "/v1/device/trusted-senders")
        val json = checked(status, body, "Could not load the trusted senders.")
        return parseSenders(json.optJSONArray("trusted_senders"))
    }

    data class SenderUpdate(val senders: List<AllowedSender>, val configVersion: Int, val unconfirmed: Int)

    /**
     * Sets the trusted senders on the server. mode "add" adds or re-enables the
     * listed senders; mode "replace" also pauses every other sender this phone
     * added.
     */
    @Throws(ApiException::class)
    fun setSenders(
        config: DeviceConfig,
        senders: List<Pair<String, String>>,
        mode: String,
        source: String,
    ): SenderUpdate {
        val array = JSONArray()
        for ((provider, senderId) in senders) {
            array.put(
                JSONObject()
                    .put("provider", provider)
                    .put("sender_id", senderId)
                    .put("source", source),
            )
        }
        val payload = JSONObject().put("senders", array).put("mode", mode).toString()
        val (status, body) = post(config.serverUrl.trimEnd('/') + "/v1/device/trusted-senders", payload, config)
        val json = checked(status, body, "Could not save the trusted senders.")
        return SenderUpdate(
            senders = parseSenders(json.optJSONArray("trusted_senders")),
            configVersion = json.optInt("config_version", config.configVersion),
            unconfirmed = json.optInt("unconfirmed_count", 0),
        )
    }

    @Throws(ApiException::class)
    fun deleteSender(config: DeviceConfig, id: String): Int {
        val path = "/v1/device/trusted-senders/$id"
        val (status, body) = delete(config, path)
        val json = checked(status, body, "Could not remove the sender.")
        return json.optInt("config_version", config.configVersion)
    }

    @Throws(ApiException::class)
    fun setSenderStatus(config: DeviceConfig, id: String, status: String): Int {
        val payload = JSONObject().put("status", status).toString()
        val (code, body) = post(config.serverUrl.trimEnd('/') + "/v1/device/trusted-senders/$id/status", payload, config)
        val json = checked(code, body, "Could not change the sender.")
        return json.optInt("config_version", config.configVersion)
    }

    /** The provider catalog: which providers exist and which addresses they use. */
    @Throws(ApiException::class)
    fun providers(config: DeviceConfig): List<ProviderInfo> {
        val (status, body) = get(config, "/v1/device/provider-catalog")
        val json = checked(status, body, "Could not load the provider list.")
        val array = json.optJSONArray("providers") ?: return emptyList()
        val providers = mutableListOf<ProviderInfo>()
        for (index in 0 until array.length()) {
            val item = array.optJSONObject(index) ?: continue
            providers.add(
                ProviderInfo(
                    provider = item.optString("provider"),
                    displayName = item.optString("display_name", item.optString("provider")),
                    enabled = item.optBoolean("enabled", true),
                    senderAddresses = item.optJSONArray("sender_addresses").toStringList(),
                    confirmed = item.optBoolean("confirmed", false),
                ),
            )
        }
        return providers
    }

    @Throws(ApiException::class)
    fun configHistory(config: DeviceConfig): List<ConfigChange> {
        val (status, body) = get(config, "/v1/device/trusted-senders/history")
        val json = checked(status, body, "Could not load the change history.")
        val array = json.optJSONArray("history") ?: return emptyList()
        val changes = mutableListOf<ConfigChange>()
        for (index in 0 until array.length()) {
            val item = array.optJSONObject(index) ?: continue
            val detail = item.optJSONObject("detail")
            changes.add(
                ConfigChange(
                    id = item.optString("id"),
                    action = item.optString("action"),
                    senderId = detail?.optString("sender_id").orEmpty(),
                    provider = detail?.optString("provider").orEmpty(),
                    actorType = item.optString("actor_type"),
                    createdAt = item.optString("created_at"),
                ),
            )
        }
        return changes
    }

    /** The server's view of this phone: monitoring state and payment counters. */
    @Throws(ApiException::class)
    fun summary(config: DeviceConfig): DeviceSummary {
        val (status, body) = get(config, "/v1/device/summary")
        val json = checked(status, body, "Could not load the dashboard.")
        val summary = json.optJSONObject("summary") ?: throw ApiException("The server returned an invalid response.")
        val device = summary.optJSONObject("device")
        return DeviceSummary(
            deviceName = device?.optString("name").orEmpty(),
            merchantEmail = summary.optString("merchant_email"),
            monitoringState = summary.optString("monitoring_state", "never_synced"),
            trustedSenders = summary.optInt("trusted_senders"),
            activeSenders = summary.optInt("active_senders"),
            configVersion = device?.optInt("config_version", config.configVersion) ?: config.configVersion,
            smsTotal = summary.optInt("sms_total"),
            smsParsed = summary.optInt("sms_parsed"),
            smsUnparsed = summary.optInt("sms_unparsed"),
            senderRejected = summary.optInt("sender_rejected"),
            verifiedPayments = summary.optInt("verified_payments"),
            verifiedAmountPaisa = summary.optLong("verified_amount_paisa"),
            pendingPayments = summary.optInt("pending_payments"),
            rejectedPayments = summary.optInt("rejected_payments"),
            underReview = summary.optInt("under_review"),
            fraudSuspected = summary.optInt("fraud_suspected"),
            openFraudEvents = summary.optInt("open_fraud_events"),
            lastSyncAt = device?.optString("last_seen_at")?.takeIf { it.isNotEmpty() && it != "null" },
        )
    }

    private fun parseSenders(array: JSONArray?): List<AllowedSender> {
        if (array == null) return emptyList()
        val senders = mutableListOf<AllowedSender>()
        for (index in 0 until array.length()) {
            val item = array.optJSONObject(index) ?: continue
            senders.add(
                AllowedSender(
                    id = item.optString("id"),
                    provider = item.optString("provider"),
                    senderId = item.optString("sender_id"),
                    status = item.optString("status", "active"),
                    source = item.optString("source", "app_manual"),
                    providerConfidence = item.optString("provider_confidence", "unconfirmed"),
                    messageCount = item.optInt("message_count"),
                    lastSeenAt = item.optString("last_seen_at").takeIf { it.isNotEmpty() && it != "null" },
                    createdAt = item.optString("created_at").takeIf { it.isNotEmpty() && it != "null" },
                ),
            )
        }
        return senders
    }

    /**
     * Turns one response into JSON, or into the error the caller should show.
     *
     * The body is parsed tolerantly and only read for the server's own message:
     * a gateway answering with an HTML error page must still produce the real
     * status, rather than "the server returned an invalid response" hiding it.
     */
    private fun checked(status: Int, body: String, fallback: String): JSONObject {
        val json = parse(body)
        if (status in 200..299) return json
        val detail = json.optString("error")
        throw ApiException(
            if (detail.isNotEmpty()) detail else "$fallback (HTTP $status)",
            retryable = isTransient(status),
        )
    }

    private fun parse(body: String): JSONObject =
        try {
            JSONObject(body)
        } catch (_: Exception) {
            JSONObject()
        }

    /** The statuses worth another attempt: a host waking up or a busy gateway. */
    private fun isTransient(status: Int): Boolean = status == 408 || status == 429 || status >= 500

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
    private fun post(urlText: String, payload: String, config: DeviceConfig?): Pair<Int, String> =
        request("POST", urlText, payload.toByteArray(Charsets.UTF_8), config)

    @Throws(ApiException::class)
    private fun get(config: DeviceConfig, path: String): Pair<Int, String> =
        request("GET", config.serverUrl.trimEnd('/') + path, ByteArray(0), config)

    @Throws(ApiException::class)
    private fun delete(config: DeviceConfig, path: String): Pair<Int, String> =
        request("DELETE", config.serverUrl.trimEnd('/') + path, ByteArray(0), config)

    /**
     * Sends the request, retrying a transient failure.
     *
     * Each attempt signs itself, so a retry carries a fresh nonce and timestamp:
     * the server refuses a replayed nonce, which is why the signing cannot be
     * hoisted out of the loop. Every endpoint this retries is safe to repeat —
     * the sender write is an upsert, and a delete or a status change states the
     * end state rather than a delta.
     */
    @Throws(ApiException::class)
    private fun request(method: String, urlText: String, body: ByteArray, config: DeviceConfig?): Pair<Int, String> {
        for (attempt in 0 until ATTEMPTS) {
            val last = attempt == ATTEMPTS - 1
            try {
                val response = send(method, urlText, body, config)
                if (last || !isTransient(response.first)) return response
            } catch (error: ApiException) {
                if (last || !error.retryable) throw error
            }
            Thread.sleep(RETRY_BACKOFF_MS[minOf(attempt, RETRY_BACKOFF_MS.size - 1)])
        }
        // The loop returns or throws on its last attempt, so this is unreachable.
        throw ApiException("Could not reach the server. Check the connection.", retryable = true)
    }

    @Throws(ApiException::class)
    private fun send(method: String, urlText: String, body: ByteArray, config: DeviceConfig?): Pair<Int, String> {
        // The signature covers the path the *server* sees. The site proxy strips
        // its own prefix before forwarding, so signing the whole URL path sends
        // "/backend/v1/..." while the server checks "/v1/..." and refuses every
        // request. Sign the part after the configured base instead.
        val base = config?.serverUrl?.trimEnd('/').orEmpty()
        val path = if (base.isNotEmpty() && urlText.startsWith(base)) {
            urlText.removePrefix(base).substringBefore('?').ifEmpty { "/" }
        } else {
            try {
                URL(urlText).path
            } catch (_: Exception) {
                ""
            }
        }
        var connection: HttpURLConnection? = null
        return try {
            connection = (URL(urlText).openConnection() as HttpURLConnection).apply {
                requestMethod = method
                connectTimeout = CONNECT_TIMEOUT_MS
                readTimeout = READ_TIMEOUT_MS
                if (method != "GET") {
                    doOutput = true
                    setFixedLengthStreamingMode(body.size)
                }
                headers(config, method, path, body).forEach { (key, value) -> setRequestProperty(key, value) }
                if (method != "GET") outputStream.use { it.write(body) }
            }
            val code = connection.responseCode
            val stream = if (code in 200..299) connection.inputStream else connection.errorStream
            val text = stream?.readBytes()?.toString(Charsets.UTF_8) ?: ""
            code to text
        } catch (error: IOException) {
            throw ApiException("Could not reach the server. Check the connection.", retryable = true)
        } finally {
            connection?.disconnect()
        }
    }
}

private fun JSONArray?.toStringList(): List<String> {
    if (this == null) return emptyList()
    return List(length()) { index -> optString(index) }.filter { it.isNotEmpty() }
}
