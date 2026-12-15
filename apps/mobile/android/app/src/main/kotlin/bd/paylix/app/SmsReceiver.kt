package bd.paylix.app

import android.Manifest
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.provider.Telephony
import android.util.Log
import androidx.core.content.ContextCompat
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale
import java.util.TimeZone

class SmsReceiver : BroadcastReceiver() {
    /** The shared credential filter, so the live path and the import cannot drift. */
    private val sensitive = PaymentParsing.SENSITIVE

    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action != Telephony.Sms.Intents.SMS_RECEIVED_ACTION) return
        if (ContextCompat.checkSelfPermission(context, Manifest.permission.RECEIVE_SMS) != PackageManager.PERMISSION_GRANTED) return
        val settings = LocalStore.settings(context) ?: return
        if (!settings.enabled) return
        val messages = Telephony.Sms.Intents.getMessagesFromIntent(intent) ?: return
        if (messages.isEmpty()) return
        val sender = messages.first().originatingAddress ?: return
        val body = messages.joinToString(separator = "") { it.messageBody ?: "" }
        if (sender.isBlank() || body.isBlank()) return
        if (sensitive.containsMatchIn(body)) return
        val allowed = settings.senders.firstOrNull { it.substringAfter(':', "").equals(sender, ignoreCase = true) } ?: return
        val provider = allowed.substringBefore(':').lowercase()
        // Every provider the server catalog and the parsers know, not a hardcoded
        // pair: a trusted Rocket sender must not be dropped on the phone.
        if (provider !in PaymentParsing.TRUSTED_PROVIDERS) return
        val receivedAt = timestamp(messages.minOf { it.timestampMillis })
        val id = QueueStore.add(context, provider, sender, body, receivedAt)
        MessageStore.add(context, id, provider, sender, body, receivedAt)
        try {
            SmsForegroundService.start(context)
        } catch (exception: RuntimeException) {
            Log.w("SwipPaySms", "Android did not allow the foreground service to start.")
        }
    }

    private fun timestamp(value: Long): String {
        val format = SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss.SSS'Z'", Locale.US)
        format.timeZone = TimeZone.getTimeZone("UTC")
        return format.format(Date(value))
    }
}
