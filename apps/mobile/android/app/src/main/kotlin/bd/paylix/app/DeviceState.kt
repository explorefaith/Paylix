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

    /** The trusted sender list, as the server holds it. */
    var senders by mutableStateOf<List<AllowedSender>>(emptyList())
    /** The provider catalog the server publishes. */
    var providers by mutableStateOf<List<ProviderInfo>>(emptyList())
    /** The trusted sender change history. */
    var history by mutableStateOf<List<ConfigChange>>(emptyList())
    /** The server's view of this phone and its payments. */
    var summary by mutableStateOf<DeviceSummary?>(null)
    var sendersBusy by mutableStateOf(false)
    var sendersError by mutableStateOf<String?>(null)
    /**
     * The inbox import: whether it is running, and what it did. Set when a sender
     * is trusted and by [importNow], so the screen can show it and the merchant
     * can run it again.
     */
    var import by mutableStateOf<ImportState?>(null)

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
        loadServerState()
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

    /**
     * Loads the trusted senders, the provider catalog, the change history and the
     * server summary. The server is the only judge of trust, so this list is
     * mirrored from it rather than decided on the phone.
     */
    fun loadServerState(includeHistory: Boolean = false) {
        scope.launch(Dispatchers.IO) {
            try {
                val current = LocalStore.settings(appContext) ?: return@launch
                val deviceConfig = config
                val freshProviders = runCatching { ApiClient.providers(deviceConfig) }.getOrDefault(providers)
                val freshSenders = ApiClient.senders(deviceConfig)
                val freshSummary = runCatching { ApiClient.summary(deviceConfig) }.getOrNull()
                val freshHistory = if (includeHistory) {
                    runCatching { ApiClient.configHistory(deviceConfig) }.getOrDefault(history)
                } else {
                    history
                }
                // Keep the local receive path in step with the server list, so a
                // message from a paused sender is not queued on the phone.
                val keys = freshSenders.filter { it.active }.map { it.key }
                LocalStore.setSenders(appContext, keys)
                LocalStore.setEnabled(appContext, current.enabled)
                val version = freshSummary?.configVersion ?: config.configVersion
                LocalStore.setConfigVersion(appContext, version)
                withContext(Dispatchers.Main) {
                    providers = freshProviders
                    senders = freshSenders
                    summary = freshSummary
                    history = freshHistory
                    sendersError = null
                    config = config.copyWith(senderIds = keys, configVersion = version)
                }
            } catch (exception: ApiException) {
                withContext(Dispatchers.Main) { sendersError = exception.message }
            } catch (_: Exception) {
                withContext(Dispatchers.Main) { sendersError = "Could not load the trusted senders." }
            }
        }
    }

    /**
     * Adds the chosen senders to the trusted list on the server.
     *
     * The result arrives through [sendersBusy] and [sendersError]; [onDone] runs
     * on the main thread once the call has finished, so a screen can close itself
     * only after the server has accepted the change.
     */
    fun addSenders(chosen: List<Pair<String, String>>, source: String, onDone: (Boolean) -> Unit = {}) {
        if (sendersBusy) return
        sendersBusy = true
        scope.launch {
            var ok = false
            try {
                val update = withContext(Dispatchers.IO) {
                    ApiClient.setSenders(config, chosen, "add", source)
                }
                withContext(Dispatchers.IO) {
                    LocalStore.setSenders(appContext, update.senders.filter { it.active }.map { it.key })
                    LocalStore.setConfigVersion(appContext, update.configVersion)
                }
                withContext(Dispatchers.Main) {
                    senders = update.senders
                    config = config.copyWith(configVersion = update.configVersion)
                    sendersError = null
                }
                ok = true
                refresh(silent = true)
                // The messages that arrived before this sender was trusted exist
                // only on the phone, so read them in now. It runs after the trust
                // write has been accepted and on its own, so it cannot hold up the
                // screen that started it.
                importInbox(chosen)
            } catch (exception: ApiException) {
                withContext(Dispatchers.Main) { sendersError = exception.message }
            } catch (_: Exception) {
                withContext(Dispatchers.Main) { sendersError = "Could not save the trusted senders." }
            } finally {
                withContext(Dispatchers.Main) { sendersBusy = false }
                onDone(ok)
            }
        }
    }

    /**
     * Imports what the trusted senders have already sent, so a sender's history
     * on the dashboard is not empty the moment it is added.
     *
     * The messages go into the same queue the live SMS receiver writes to, which
     * means the same upload path, the same retry and the same backoff — an
     * imported message is not a second way in. Reading the text at all is the
     * merchant's own action: it happens only for the senders just trusted, never
     * while monitoring runs. See docs/monitoring.md.
     */
    private fun importInbox(senders: List<Pair<String, String>>) {
        val unique = senders.map { (provider, address) -> provider to address.trim() }
            .filter { (provider, address) -> provider.isNotEmpty() && address.isNotEmpty() }
            .distinct()
        if (unique.isEmpty()) return
        import = ImportState(running = true)
        scope.launch {
            val outcome = withContext(Dispatchers.IO) {
                runCatching {
                    val read = SenderInbox.importRecent(appContext, unique, System.currentTimeMillis())
                    for (message in read.messages) {
                        val id = QueueStore.add(
                            appContext,
                            message.provider,
                            message.address,
                            message.body,
                            message.receivedAt,
                        )
                        MessageStore.add(appContext, id, message.provider, message.address, message.body, message.receivedAt)
                    }
                    ImportSummary(
                        queued = read.messages.size,
                        skipped = (read.matched - read.messages.size).coerceAtLeast(0),
                        senders = unique.size,
                    )
                }
            }
            if (outcome.isSuccess) {
                // Nudge the uploader; the queue drains on its own if it is off and
                // the phone is being watched, and stays queued if it is not.
                try {
                    SmsForegroundService.start(appContext)
                } catch (_: RuntimeException) {
                }
            }
            withContext(Dispatchers.Main) {
                import = ImportState(
                    running = false,
                    summary = outcome.getOrNull(),
                    error = if (outcome.isSuccess) null else "The inbox could not be read.",
                )
                refresh(silent = true)
            }
        }
    }

    /**
     * Imports the inbox again for the senders already trusted.
     *
     * The automatic import after trusting a sender can come up short — the queue
     * was full, the phone was busy, the permission was granted later — so there
     * has to be a way to run it a second time.
     */
    fun importNow() {
        val active = senders.filter { it.active }.map { it.provider to it.senderId }
        if (active.isEmpty()) {
            import = ImportState(running = false, error = "Trust a sender first — there is nothing to import from.")
            return
        }
        if (import?.running == true) return
        importInbox(active)
    }

    /** Removes one sender from the trusted list. */
    fun removeSender(id: String) {
        if (sendersBusy) return
        sendersBusy = true
        scope.launch {
            try {
                val version = withContext(Dispatchers.IO) { ApiClient.deleteSender(config, id) }
                val updated = withContext(Dispatchers.IO) {
                    ApiClient.senders(config)
                }
                withContext(Dispatchers.IO) {
                    LocalStore.setSenders(appContext, updated.filter { it.active }.map { it.key })
                    LocalStore.setConfigVersion(appContext, version)
                }
                withContext(Dispatchers.Main) {
                    senders = updated
                    config = config.copyWith(configVersion = version)
                    sendersError = null
                }
                refresh(silent = true)
            } catch (exception: ApiException) {
                withContext(Dispatchers.Main) { sendersError = exception.message }
            } catch (_: Exception) {
                withContext(Dispatchers.Main) { sendersError = "Could not remove the sender." }
            } finally {
                withContext(Dispatchers.Main) { sendersBusy = false }
            }
        }
    }

    /** Pauses or resumes one sender without losing its history. */
    fun setSenderStatus(id: String, status: String) {
        if (sendersBusy) return
        sendersBusy = true
        scope.launch {
            try {
                val version = withContext(Dispatchers.IO) { ApiClient.setSenderStatus(config, id, status) }
                val updated = withContext(Dispatchers.IO) { ApiClient.senders(config) }
                withContext(Dispatchers.IO) {
                    LocalStore.setSenders(appContext, updated.filter { it.active }.map { it.key })
                    LocalStore.setConfigVersion(appContext, version)
                }
                withContext(Dispatchers.Main) {
                    senders = updated
                    config = config.copyWith(configVersion = version)
                    sendersError = null
                }
                refresh(silent = true)
            } catch (exception: ApiException) {
                withContext(Dispatchers.Main) { sendersError = exception.message }
            } catch (_: Exception) {
                withContext(Dispatchers.Main) { sendersError = "Could not change the sender." }
            } finally {
                withContext(Dispatchers.Main) { sendersBusy = false }
            }
        }
    }

    fun readPermissions(): PermissionState {
        val sms = ContextCompat.checkSelfPermission(appContext, Manifest.permission.RECEIVE_SMS) == PackageManager.PERMISSION_GRANTED
        val notifications = Build.VERSION.SDK_INT < 33 ||
            ContextCompat.checkSelfPermission(appContext, Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED
        val inbox = ContextCompat.checkSelfPermission(appContext, Manifest.permission.READ_SMS) == PackageManager.PERMISSION_GRANTED
        return PermissionState(sms = sms, notifications = notifications, inbox = inbox)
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
