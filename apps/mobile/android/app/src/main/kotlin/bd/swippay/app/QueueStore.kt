package bd.swippay.app

import android.content.Context
import android.util.Log
import org.json.JSONArray
import org.json.JSONObject
import java.util.UUID

data class QueuedMessage(
    val id: String,
    val provider: String,
    val senderId: String,
    val body: String,
    val receivedAt: String,
    val attempts: Int,
    val nextAttemptAt: Long,
)

object QueueStore {
    private const val file = "swippay_queue"
    private const val tag = "SwipPayQueue"
    private const val key = "messages"
    private const val maxMessages = 1000

    private fun prefs(context: Context) = context.getSharedPreferences(file, Context.MODE_PRIVATE)

    @Synchronized
    fun add(context: Context, provider: String, senderId: String, body: String, receivedAt: String): String {
        val messages = read(context).toMutableList()
        if (messages.size >= maxMessages) {
            messages.removeAt(0)
            Log.w(tag, "Local queue reached its limit; the oldest message was dropped.")
        }
        val id = UUID.randomUUID().toString()
        messages.add(
            QueuedMessage(
                id = id,
                provider = provider,
                senderId = senderId,
                body = body,
                receivedAt = receivedAt,
                attempts = 0,
                nextAttemptAt = 0L,
            )
        )
        write(context, messages)
        return id
    }

    @Synchronized
    fun all(context: Context): List<QueuedMessage> = read(context).sortedBy { it.nextAttemptAt }

    @Synchronized
    fun count(context: Context): Int = read(context).size

    @Synchronized
    fun remove(context: Context, id: String) {
        write(context, read(context).filterNot { it.id == id })
    }

    @Synchronized
    fun markRetry(context: Context, id: String, attempts: Int, nextAttemptAt: Long) {
        val messages = read(context).map {
            if (it.id == id) it.copy(attempts = attempts, nextAttemptAt = nextAttemptAt) else it
        }
        write(context, messages)
    }

    @Synchronized
    fun clear(context: Context) {
        prefs(context).edit().remove(key).commit()
    }

    private fun read(context: Context): List<QueuedMessage> {
        val stored = prefs(context).getString(key, null) ?: return emptyList()
        return try {
            val json = JSONArray(LocalCipher.decrypt(stored))
            List(json.length()) { index ->
                val item = json.getJSONObject(index)
                QueuedMessage(
                    id = item.getString("id"),
                    provider = item.getString("provider"),
                    senderId = item.getString("sender_id"),
                    body = item.getString("body"),
                    receivedAt = item.getString("received_at"),
                    attempts = item.optInt("attempts", 0),
                    nextAttemptAt = item.optLong("next_attempt_at", 0L),
                )
            }
        } catch (exception: Exception) {
            Log.w(tag, "Encrypted local queue could not be read; it was reset.")
            prefs(context).edit().remove(key).apply()
            emptyList()
        }
    }

    private fun write(context: Context, messages: List<QueuedMessage>) {
        val array = JSONArray()
        for (message in messages) {
            array.put(
                JSONObject()
                    .put("id", message.id)
                    .put("provider", message.provider)
                    .put("sender_id", message.senderId)
                    .put("body", message.body)
                    .put("received_at", message.receivedAt)
                    .put("attempts", message.attempts)
                    .put("next_attempt_at", message.nextAttemptAt)
            )
        }
        prefs(context).edit().putString(key, LocalCipher.encrypt(array.toString())).commit()
    }
}
