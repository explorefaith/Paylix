package bd.swippay.app

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.os.Build
import android.os.Handler
import android.os.IBinder
import android.os.Looper
import androidx.core.app.NotificationCompat
import androidx.core.content.ContextCompat
import java.util.concurrent.Executors

class SmsForegroundService : Service() {
    companion object {
        private const val channelId = "swippay_forwarding"
        private const val notificationId = 4101
        @Volatile
        var isRunning = false
            private set

        fun start(context: Context) {
            ContextCompat.startForegroundService(context, Intent(context, SmsForegroundService::class.java))
        }
    }

    private val worker = Executors.newSingleThreadExecutor()
    private val handler = Handler(Looper.getMainLooper())
    private var processing = false
    private var processAgain = false
    private var retry: Runnable? = null
    private val heartbeat = object : Runnable {
        override fun run() {
            val settings = LocalStore.settings(this@SmsForegroundService)
            if (settings != null && settings.enabled) {
                worker.execute { RustCore.heartbeat(settings) }
            }
            handler.postDelayed(this, 15 * 60 * 1000L)
        }
    }

    override fun onCreate() {
        super.onCreate()
        createChannel()
        handler.postDelayed(heartbeat, 15 * 60 * 1000L)
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        startForegroundNow()
        isRunning = true
        val settings = LocalStore.settings(this)
        if (settings == null || !settings.enabled) {
            stopSelf()
            return START_NOT_STICKY
        }
        updateNotification(QueueStore.count(this))
        requestProcess()
        return START_STICKY
    }

    override fun onDestroy() {
        isRunning = false
        handler.removeCallbacksAndMessages(null)
        worker.shutdownNow()
        super.onDestroy()
    }

    override fun onBind(intent: Intent?): IBinder? = null

    private fun requestProcess() {
        if (processing) {
            processAgain = true
            return
        }
        processing = true
        worker.execute {
            val nextDelay = try {
                processQueue()
            } catch (exception: Exception) {
                android.util.Log.w("SwipPayService", "Local queue processing failed; it will retry.")
                60_000L
            }
            handler.post {
                processing = false
                updateNotification(QueueStore.count(this))
                if (processAgain) {
                    processAgain = false
                    requestProcess()
                } else if (nextDelay > 0 && isRunning) {
                    schedule(nextDelay)
                }
            }
        }
    }

    private fun processQueue(): Long {
        val settings = LocalStore.settings(this)
        if (settings == null || !settings.enabled) return -1
        var nextDelay = Long.MAX_VALUE
        val now = System.currentTimeMillis()
        for (message in QueueStore.all(this)) {
            if (message.nextAttemptAt > now) {
                nextDelay = minOf(nextDelay, message.nextAttemptAt - now)
                continue
            }
            when (RustCore.uploadOutcome(settings, message)) {
                UploadOutcome.DELIVERED -> {
                    QueueStore.remove(this, message.id)
                    MessageStore.mark(this, message.id, "forwarded", message.attempts)
                }
                UploadOutcome.DROP -> {
                    QueueStore.remove(this, message.id)
                    MessageStore.mark(this, message.id, "rejected", message.attempts)
                }
                UploadOutcome.RETRY -> {
                    val attempts = message.attempts + 1
                    val delay = backoff(attempts)
                    QueueStore.markRetry(this, message.id, attempts, now + delay)
                    MessageStore.mark(this, message.id, "waiting", attempts)
                    nextDelay = minOf(nextDelay, delay)
                }
            }
        }
        return if (nextDelay == Long.MAX_VALUE) 0 else nextDelay
    }

    private fun schedule(delay: Long) {
        retry?.let { handler.removeCallbacks(it) }
        retry = Runnable { requestProcess() }.also { handler.postDelayed(it, delay) }
    }

    private fun backoff(attempt: Int): Long = when {
        attempt <= 1 -> 30_000L
        attempt == 2 -> 120_000L
        attempt == 3 -> 600_000L
        else -> 1_800_000L
    }

    private fun createChannel() {
        if (Build.VERSION.SDK_INT < 26) return
        val manager = getSystemService(NotificationManager::class.java)
        val channel = NotificationChannel(channelId, "SwipPay SMS forwarding", NotificationManager.IMPORTANCE_LOW)
        channel.description = "Shows while SwipPay is receiving and uploading allowed payment messages."
        manager.createNotificationChannel(channel)
    }

    private fun notification(count: Int): Notification {
        val open = PendingIntent.getActivity(
            this,
            0,
            Intent(this, bd.swippay.app.ui.MainActivity::class.java),
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
        )
        val text = if (count > 0) "$count message${if (count == 1) "" else "s"} waiting to upload." else "Watching for allowed payment messages."
        return NotificationCompat.Builder(this, channelId)
            .setSmallIcon(R.drawable.ic_stat_swippay)
            .setContentTitle("SwipPay is on")
            .setContentText(text)
            .setContentIntent(open)
            .setOngoing(true)
            .setOnlyAlertOnce(true)
            .setSilent(true)
            .setCategory(NotificationCompat.CATEGORY_SERVICE)
            .build()
    }

    private fun startForegroundNow() {
        if (Build.VERSION.SDK_INT >= 34) {
            startForeground(notificationId, notification(QueueStore.count(this)), ServiceInfo.FOREGROUND_SERVICE_TYPE_DATA_SYNC)
        } else {
            startForeground(notificationId, notification(QueueStore.count(this)))
        }
    }

    private fun updateNotification(count: Int) {
        getSystemService(NotificationManager::class.java).notify(notificationId, notification(count))
    }
}
