package bd.swippay.app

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


object SenderInbox {
    private const val tag = "SwipPayInbox"

    
    private const val maxMessages = 500
    private const val maxSenders = 60

    
    private const val maxImportMessages = 500

    
    const val importLookbackDays = 30

    fun hasPermission(context: Context): Boolean =
        ContextCompat.checkSelfPermission(context, Manifest.permission.READ_SMS) == PackageManager.PERMISSION_GRANTED

    
    fun candidates(context: Context, knownProviders: List<ProviderInfo>): List<SenderCandidate> {
        if (!hasPermission(context)) return emptyList()
        val byAddress = LinkedHashMap<String, MutableCandidate>()
        try {
            context.contentResolver.query(
                Telephony.Sms.Inbox.CONTENT_URI,
                
                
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
                    
                    
                    providerHint = providerForAddress(candidate.address, knownProviders),
                )
            }
            .sortedByDescending { it.lastReceivedAt }
            .take(maxSenders)
        return senders
    }

    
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

    
    fun inboxUri(): Uri = Telephony.Sms.Inbox.CONTENT_URI

    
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

    
    private fun isoTimestamp(millis: Long): String {
        val format = SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss.SSS'Z'", Locale.US)
        format.timeZone = TimeZone.getTimeZone("UTC")
        return format.format(Date(millis))
    }

    private class MutableCandidate(val address: String, var lastReceivedAt: Long, var count: Int)
}
