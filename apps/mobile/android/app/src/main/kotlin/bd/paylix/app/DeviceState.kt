package bd.paylix.app

import android.Manifest
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import android.os.Build
import android.provider.Settings
import androidx.core.content.ContextCompat
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import bd.paylix.app.ui.PaymentMessage
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

class DeviceState(
    var config: DeviceConfig,
    private val appContext: Context,
) {
    var running by mutableStateOf(false)
    var queued by mutableStateOf(0)
    var messages by mutableStateOf<List<PaymentMessage>>(emptyList())
    var permissions by mutableStateOf<PermissionState?>(null)
    var loading by mutableStateOf(true)
    var busy by mutableStateOf(false)
    var error by mutableStateOf<String?>(null)
    val permissionsReady: Boolean get() = permissions?.sms == true && permissions?.notifications == true

    private val scope = CoroutineScope(Dispatchers.Main + Job())
    private var timerJob: Job? = null

    val todayMessages: List<PaymentMessage>
        get() {
            val now = java.util.Calendar.getInstance()
            return messages.filter { msg ->
                val at = msg.receivedAt ?: return@filter false
                val cal = java.util.Calendar.getInstance().apply { time = at }
                cal.get(java.util.Calendar.YEAR) == now.get(java.util.Calendar.YEAR) &&
                    cal.get(java.util.Calendar.MONTH) == now.get(java.util.Calendar.MONTH) &&
                    cal.get(java.util.Calendar.DAY_OF_MONTH) == now.get(java.util.Calendar.DAY_OF_MONTH)
            }
        }

    val forwardedCount: Int get() = messages.count { it.state == PaymentState.FORWARDED }
    val rejectedCount: Int get() = messages.count { it.state == PaymentState.REJECTED }
    val recent: List<PaymentMessage> get() = messages.take(3)

    fun start() {
        refresh(silent = false)
        timerJob?.cancel()
        timerJob = scope.launch {
            while (isActive) {
                delay(12_000)
                refresh(silent = true)
            }
        }
    }

    fun stop() {
        timerJob?.cancel()
        timerJob = null
    }

    fun refresh(silent: Boolean = false) {
        if (!silent) {
            if (messages.isEmpty()) loading = true
        }
        scope.launch(Dispatchers.IO) {
            val newRunning = SmsForegroundService.isRunning
            val newQueued = QueueStore.count(appContext)
            val newMessages = MessageStore.all(appContext).map { bd.paylix.app.ui.PaymentMessage(it) }
            val newPermissions = readPermissions()
            withContext(Dispatchers.Main) {
                running = newRunning
                queued = newQueued
                messages = newMessages
                permissions = newPermissions
                error = null
                loading = false
            }
        }
    }

    fun readPermissions(): PermissionState {
        val sms = ContextCompat.checkSelfPermission(appContext, Manifest.permission.RECEIVE_SMS) == PackageManager.PERMISSION_GRANTED
        val notifications = Build.VERSION.SDK_INT < 33 ||
            ContextCompat.checkSelfPermission(appContext, Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED
        return PermissionState(sms = sms, notifications = notifications)
    }

    fun toggleForwarding() {
        if (busy) return
        busy = true
        scope.launch(Dispatchers.IO) {
            try {
                if (running) {
                    LocalStore.setEnabled(appContext, false)
                    appContext.stopService(Intent(appContext, SmsForegroundService::class.java))
                } else {
                    LocalStore.setEnabled(appContext, true)
                    try {
                        SmsForegroundService.start(appContext)
                    } catch (_: RuntimeException) {
                    }
                }
            } catch (_: Exception) {
            }
            withContext(Dispatchers.Main) {
                busy = false
                refresh(silent = true)
            }
        }
    }

    fun retryNow(): Boolean {
        val settings = LocalStore.settings(appContext) ?: return false
        if (!settings.enabled) return false
        try {
            SmsForegroundService.start(appContext)
        } catch (_: RuntimeException) {
            return false
        }
        refresh(silent = true)
        return true
    }

    fun clearMessages() {
        MessageStore.clear(appContext)
        refresh(silent = true)
    }

    fun openSettings() {
        val intent = Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.parse("package:${appContext.packageName}"))
            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        appContext.startActivity(intent)
    }

    fun disconnect() {
        appContext.stopService(Intent(appContext, SmsForegroundService::class.java))
        LocalStore.clear(appContext)
        QueueStore.clear(appContext)
        DeviceStore.clear(appContext)
    }
}
