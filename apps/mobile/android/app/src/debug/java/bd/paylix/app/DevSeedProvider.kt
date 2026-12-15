package bd.paylix.app

import android.content.ContentProvider
import android.content.ContentValues
import android.content.Context
import android.database.Cursor
import android.net.Uri
import android.util.Log
import java.io.File
import java.text.SimpleDateFormat
import java.util.Calendar
import java.util.Date
import java.util.Locale
import java.util.TimeZone

/**
 * Debug-only seeding so the UI can be reviewed on an emulator without a server.
 *
 * Runs before any activity and follows two marker files under `<files>/devseed/`:
 *
 *  - `on`       seed the synthetic review device and start inside the app shell.
 *  - `unpaired` clear everything and start at onboarding.
 *
 * With neither marker present the stored state is left exactly as it is, so a
 * real pairing made in the app survives the next launch. The markers live in the
 * app's own files directory, so a debugging build sets them through `run-as`:
 *
 *   adb shell run-as bd.paylix.app mkdir -p files/devseed
 *   adb shell run-as bd.paylix.app touch  files/devseed/on
 *
 * This class lives in the debug source set and is not part of a release build.
 */
class DevSeedProvider : ContentProvider() {
    override fun onCreate(): Boolean {
        val context = context ?: return true
        try {
            val markers = markerDirectory(context)
            when {
                File(markers, "unpaired").exists() -> {
                    clear(context)
                    Log.i("SwipPayDevSeed", "Unpaired marker present; the app starts unpaired.")
                }
                File(markers, "on").exists() -> {
                    seed(context)
                    Log.i("SwipPayDevSeed", "Review marker present; seeded a local review device config.")
                }
                else -> Log.i("SwipPayDevSeed", "No marker present; leaving the stored state alone.")
            }
        } catch (exception: Exception) {
            Log.w("SwipPayDevSeed", "Seeding failed.", exception)
        }
        return true
    }

    /**
     * The review device is pointed at [ApiConfig.DEFAULT_URL] so the server-backed
     * screens work against a locally running API. The seeded secret is not a real
     * one, so signed device calls still fail until the phone is paired for real.
     */
    private fun markerDirectory(context: Context): File = File(context.filesDir, "devseed")

    private fun clear(context: Context) {
        DeviceStore.clear(context)
        MessageStore.clear(context)
        QueueStore.clear(context)
        LocalStore.clear(context)
    }

    private fun seed(context: Context) {
        clear(context)
        val config = DeviceConfig(
            serverUrl = ApiConfig.DEFAULT_URL,
            deviceId = "3f2a91c4-77ab-4d19-9a02-8c1e5b0d4f77",
            secret = "review-secret",
            deviceName = "Counter phone",
            senderIds = listOf("bkash:16247", "nagad:16247"),
        )
        DeviceStore.save(context, config)
        LocalStore.save(
            context,
            DeviceSettings(config.serverUrl, config.deviceId, config.secret, config.senderIds, enabled = true),
        )

        val calendar = Calendar.getInstance()
        for (index in 0 until 14) {
            val at = Calendar.getInstance().apply { add(Calendar.MINUTE, -(23 * index + 4)) }.time
            val provider = if (index % 3 == 2) "nagad" else "bkash"
            val amount = listOf("1250.00", "750.00", "320.50", "4899.00", "95.00", "2150.75")[index % 6]
            val body = if (provider == "nagad") {
                "Nagad: You have received Tk $amount from 01800000000. Trx ID NGD${10000 + index}FAKE. Ref: order-${200 + index}. Fake test data only."
            } else {
                "You have received Tk $amount from 01700000000. TrxID FAKE${10000 + index}. Reference: order-${200 + index}. Your new balance is Tk 5000.00. This is a fake test message."
            }
            MessageStore.add(context, "seed-$index", provider, "16247", body, iso(at))
        }
        // A few statuses so the pills show every tone.
        MessageStore.mark(context, "seed-1", "forwarded", 1)
        MessageStore.mark(context, "seed-2", "forwarded", 1)
        MessageStore.mark(context, "seed-3", "rejected", 2)
        MessageStore.mark(context, "seed-7", "forwarded", 1)

        QueueStore.add(context, "bkash", "16247", "queued-1", iso(calendar.time))
        QueueStore.add(context, "nagad", "16247", "queued-2", iso(calendar.time))
    }

    private fun iso(at: Date): String {
        val format = SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss.SSS'Z'", Locale.US)
        format.timeZone = TimeZone.getTimeZone("UTC")
        return format.format(at)
    }

    override fun query(uri: Uri, projection: Array<out String>?, selection: String?, selectionArgs: Array<out String>?, sortOrder: String?): Cursor? = null
    override fun getType(uri: Uri): String? = null
    override fun insert(uri: Uri, values: ContentValues?): Uri? = null
    override fun delete(uri: Uri, selection: String?, selectionArgs: Array<out String>?): Int = 0
    override fun update(uri: Uri, values: ContentValues?, selection: String?, selectionArgs: Array<out String>?): Int = 0
}
