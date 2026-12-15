package bd.paylix.app

import android.Manifest
import android.content.Context
import android.content.pm.PackageManager
import android.net.Uri
import android.provider.Telephony
import android.util.Log
import androidx.core.content.ContextCompat
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale
import java.util.TimeZone

/**
 * Reads the phone's own message inbox for two purposes: to list the addresses
 * that have sent a message so the merchant can pick which senders SwipPay should
 * trust, and — only once a sender is trusted — to hand over what that sender has
 * already sent.
 *
 * Listing reads the address, when it last wrote and how many messages came from
 * it; the text is not loaded. The import reads the text as well, because a
 * message that arrived before the sender was trusted exists nowhere else. It
 * runs only for the senders the merchant has just trusted, and it applies the
 * same credential filter the live receiver does, so it cannot open a second way
 * for a message to reach the server. See docs/monitoring.md.
 */
object SenderInbox {
    private const val tag = "SwipPayInbox"

    /** Cap the scan so a very large inbox cannot make the screen slow. */
    private const val maxMessages = 500
    private const val maxSenders = 60

    /**
     * Cap an import. The upload queue holds a thousand, so this stays under it
     * and leaves room for messages that arrive while the import drains.
     */
    private const val maxImportMessages = 500

    /** How far back an import reaches. The server accepts this window. */
    const val importLookbackDays = 30

    fun hasPermission(context: Context): Boolean =
        ContextCompat.checkSelfPermission(context, Manifest.permission.READ_SMS) == PackageManager.PERMISSION_GRANTED

    /**
     * Returns the distinct originating addresses in the inbox, newest first.
     * An empty list means the inbox could not be read; [hasPermission] tells the
     * caller why.
     */
    fun candidates(context: Context, knownProviders: List<ProviderInfo>): List<SenderCandidate> {
        if (!hasPermission(context)) return emptyList()
        val byAddress = LinkedHashMap<String, MutableCandidate>()
        try {
            context.contentResolver.query(
                Telephony.Sms.Inbox.CONTENT_URI,
                // Only these columns are requested. The body is deliberately not
                // selected, so the message text is never loaded.
                arrayOf(Telephony.Sms.ADDRESS, Telephony.Sms.DATE),
                null,
                null,
                "${Telephony.Sms.DATE} DESC",
            )?.use { cursor ->
                val addressIndex = cursor.getColumnIndex(Telephony.Sms.ADDRESS)
                val dateIndex = cursor.getColumnIndex(Telephony.Sms.DATE)
                if (addressIndex < 0 || dateIndex < 0) return@use
                var read = 0
                while (cursor.moveToNext() && read < maxMessages) {
                    read++
                    val address = cursor.getString(addressIndex)?.trim().orEmpty()
                    if (address.isEmpty()) continue
                    val receivedAt = cursor.getLong(dateIndex)
                    val existing = byAddress[address.lowercase()]
                    if (existing == null) {
                        byAddress[address.lowercase()] = MutableCandidate(address, receivedAt, 1)
                    } else {
                        existing.count++
                        if (receivedAt > existing.lastReceivedAt) existing.lastReceivedAt = receivedAt
                    }
                }
            }
        } catch (exception: SecurityException) {
            Log.w(tag, "The inbox could not be read.")
            return emptyList()
        } catch (exception: Exception) {
            Log.w(tag, "The inbox could not be read.")
            return emptyList()
        }
        val senders = byAddress.values
            .map { candidate ->
                SenderCandidate(
                    address = candidate.address,
                    lastReceivedAt = candidate.lastReceivedAt,
                    messageCount = candidate.count,
                    // The provider is guessed from the real address against the
                    // catalog the server publishes, never from message text.
                    providerHint = providerForAddress(candidate.address, knownProviders),
                )
            }
            .sortedByDescending { it.lastReceivedAt }
            .take(maxSenders)
        return senders
    }

    /**
     * Finds the provider whose published addresses include this address. A
     * personal number matches nothing, which is the point: a message body that
     * happens to contain a provider name must never identify a provider.
     */
    fun providerForAddress(address: String, knownProviders: List<ProviderInfo>): String? {
        val normalized = address.trim().lowercase()
        if (normalized.isEmpty()) return null
        for (provider in knownProviders) {
            if (!provider.enabled) continue
            if (provider.senderAddresses.any { it.trim().lowercase() == normalized }) {
                return provider.provider
            }
        }
        return null
    }

    /** The content URI the inbox lives behind, exposed for a settings link. */
    fun inboxUri(): Uri = Telephony.Sms.Inbox.CONTENT_URI

    /**
     * Reads what the given senders have already sent, newest first.
     *
     * [senders] maps a provider to the address the merchant trusted, and only
     * those addresses are read: the first pass takes the row ids from the address
     * column alone, so an address the merchant did not just trust never has its
     * text loaded, not even into memory. A message that looks like a credential
     * is refused by the same filter the live receiver uses.
     *
     * Returns the messages oldest first, which is the order the queue uploads
     * them in.
     */
    fun importRecent(context: Context, senders: List<Pair<String, String>>, nowMillis: Long): InboxImport {
        if (!hasPermission(context) || senders.isEmpty()) return InboxImport(emptyList(), 0)
        val sinceMillis = nowMillis - importLookbackDays * 24L * 60L * 60L * 1000L
        val providerByAddress = senders.associate { (provider, address) -> address.trim().lowercase() to provider }

        val ids = mutableListOf<Long>()
        var matched = 0
        try {
            context.contentResolver.query(
                Telephony.Sms.Inbox.CONTENT_URI,
                arrayOf(Telephony.Sms._ID, Telephony.Sms.ADDRESS),
                "${Telephony.Sms.DATE} >= ?",
                arrayOf(sinceMillis.toString()),
                "${Telephony.Sms.DATE} DESC",
            )?.use { cursor ->
                val idIndex = cursor.getColumnIndex(Telephony.Sms._ID)
                val addressIndex = cursor.getColumnIndex(Telephony.Sms.ADDRESS)
                if (idIndex < 0 || addressIndex < 0) return@use
                while (cursor.moveToNext()) {
                    val address = cursor.getString(addressIndex)?.trim().orEmpty().lowercase()
                    if (!providerByAddress.containsKey(address)) continue
                    matched++
                    // Everything past the cap is counted but not read, so the
                    // screen can say how much was left behind.
                    if (ids.size < maxImportMessages) ids.add(cursor.getLong(idIndex))
                }
            }
        } catch (exception: Exception) {
            Log.w(tag, "The inbox could not be read for an import.")
            return InboxImport(emptyList(), 0)
        }
        if (ids.isEmpty()) return InboxImport(emptyList(), matched)

        val messages = mutableListOf<InboxMessage>()
        try {
            val placeholders = ids.joinToString(",") { "?" }
            context.contentResolver.query(
                Telephony.Sms.Inbox.CONTENT_URI,
                arrayOf(Telephony.Sms.ADDRESS, Telephony.Sms.DATE, Telephony.Sms.BODY),
                "${Telephony.Sms._ID} IN ($placeholders)",
                ids.map { it.toString() }.toTypedArray(),
                "${Telephony.Sms.DATE} DESC",
            )?.use { cursor ->
                val addressIndex = cursor.getColumnIndex(Telephony.Sms.ADDRESS)
                val dateIndex = cursor.getColumnIndex(Telephony.Sms.DATE)
                val bodyIndex = cursor.getColumnIndex(Telephony.Sms.BODY)
                if (addressIndex < 0 || dateIndex < 0 || bodyIndex < 0) return@use
                while (cursor.moveToNext()) {
                    val address = cursor.getString(addressIndex)?.trim().orEmpty()
                    val body = cursor.getString(bodyIndex)?.trim().orEmpty()
                    val provider = providerByAddress[address.lowercase()] ?: continue
                    if (body.isEmpty()) continue
                    if (PaymentParsing.SENSITIVE.containsMatchIn(body)) continue
                    messages.add(InboxMessage(provider, address, body, isoTimestamp(cursor.getLong(dateIndex))))
                }
            }
        } catch (exception: Exception) {
            Log.w(tag, "The inbox could not be read for an import.")
            return InboxImport(emptyList(), matched)
        }
        return InboxImport(messages.reversed(), matched)
    }

    /** The format the upload endpoint expects, matching what the receiver sends. */
    private fun isoTimestamp(millis: Long): String {
        val format = SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss.SSS'Z'", Locale.US)
        format.timeZone = TimeZone.getTimeZone("UTC")
        return format.format(Date(millis))
    }

    private class MutableCandidate(val address: String, var lastReceivedAt: Long, var count: Int)
}
