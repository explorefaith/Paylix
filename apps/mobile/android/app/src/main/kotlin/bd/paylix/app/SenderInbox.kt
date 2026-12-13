package bd.paylix.app

import android.Manifest
import android.content.Context
import android.content.pm.PackageManager
import android.net.Uri
import android.provider.Telephony
import android.util.Log
import androidx.core.content.ContextCompat

/**
 * Reads the phone's own message inbox for one purpose: to list the addresses
 * that have sent a message, so the merchant can pick which senders Paylix should
 * trust.
 *
 * The message text is never read into memory, never shown and never uploaded.
 * Only the originating address, when it last wrote, and how many messages came
 * from it. See docs/monitoring.md.
 */
object SenderInbox {
    private const val tag = "PaylixInbox"

    /** Cap the scan so a very large inbox cannot make the screen slow. */
    private const val maxMessages = 500
    private const val maxSenders = 60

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

    private class MutableCandidate(val address: String, var lastReceivedAt: Long, var count: Int)
}
