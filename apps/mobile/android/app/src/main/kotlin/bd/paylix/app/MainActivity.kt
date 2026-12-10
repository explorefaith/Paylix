package bd.paylix.app

import android.Manifest
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import android.os.Build
import android.provider.Settings
import android.util.Log
import androidx.core.content.ContextCompat
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodCall
import io.flutter.plugin.common.MethodChannel

class MainActivity : FlutterActivity() {
    private val channelName = "bd.paylix/device"
    private val requestCode = 7001
    private var pendingResult: MethodChannel.Result? = null

    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, channelName).setMethodCallHandler { call, result ->
            handle(call, result)
        }
    }

    private fun handle(call: MethodCall, result: MethodChannel.Result) {
        when (call.method) {
            "configure" -> configure(call, result)
            "setSenders" -> setSenders(call, result)
            "status" -> result.success(statusMap())
            "messages" -> result.success(messagesMap())
            "clearMessages" -> {
                MessageStore.clear(this)
                result.success(null)
            }
            "retryNow" -> {
                val settings = LocalStore.settings(this)
                if (settings == null || !settings.enabled) {
                    result.error("not_paired", "This phone is not paired.", null)
                } else {
                    startServiceSafely()
                    result.success(true)
                }
            }
            "pause" -> {
                LocalStore.setEnabled(this, false)
                stopService(Intent(this, SmsForegroundService::class.java))
                result.success(null)
            }
            "resume" -> {
                val settings = LocalStore.settings(this)
                if (settings == null) {
                    result.error("not_paired", "This phone is not paired.", null)
                } else {
                    LocalStore.setEnabled(this, true)
                    startServiceSafely()
                    result.success(null)
                }
            }
            "disconnect" -> {
                stopService(Intent(this, SmsForegroundService::class.java))
                LocalStore.clear(this)
                QueueStore.clear(this)
                result.success(null)
            }
            "permissions" -> result.success(permissionsMap())
            "requestPermissions" -> requestPermissions(call.argument<Boolean>("camera") == true, result)
            "openSettings" -> {
                startActivity(
                    Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.parse("package:$packageName"))
                        .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                )
                result.success(null)
            }
            else -> result.notImplemented()
        }
    }

    private fun configure(call: MethodCall, result: MethodChannel.Result) {
        val serverUrl = call.argument<String>("server_url")?.trim()?.trimEnd('/')
        val deviceId = call.argument<String>("device_id")?.trim()
        val secret = call.argument<String>("secret")?.trim()
        val senders = call.argument<List<String>>("senders")?.distinct() ?: emptyList()
        if (serverUrl.isNullOrEmpty() || deviceId.isNullOrEmpty() || secret.isNullOrEmpty()) {
            result.error("invalid_config", "The device configuration is incomplete.", null)
            return
        }
        if (!serverAllowed(serverUrl)) {
            result.error("https_required", "Paylix requires HTTPS outside local development.", null)
            return
        }
        val saved = LocalStore.save(
            this,
            DeviceSettings(serverUrl, deviceId, secret, senders, enabled = true),
        )
        if (!saved) {
            result.error("save_failed", "Could not save the device configuration.", null)
            return
        }
        startServiceSafely()
        result.success(null)
    }

    private fun setSenders(call: MethodCall, result: MethodChannel.Result) {
        val senders = call.argument<List<String>>("senders")?.distinct() ?: emptyList()
        if (!LocalStore.setSenders(this, senders)) {
            result.error("save_failed", "Could not save the sender list.", null)
            return
        }
        result.success(null)
    }

    private fun startServiceSafely() {
        if (ContextCompat.checkSelfPermission(this, Manifest.permission.RECEIVE_SMS) != PackageManager.PERMISSION_GRANTED) return
        try {
            SmsForegroundService.start(this)
        } catch (exception: RuntimeException) {
            Log.w("PaylixService", "Android did not allow the foreground service to start.")
        }
    }

    private fun requestPermissions(camera: Boolean, result: MethodChannel.Result) {
        if (pendingResult != null) {
            result.error("busy", "A permission request is already open.", null)
            return
        }
        val permissions = mutableListOf(Manifest.permission.RECEIVE_SMS)
        if (Build.VERSION.SDK_INT >= 33) permissions.add(Manifest.permission.POST_NOTIFICATIONS)
        if (camera) permissions.add(Manifest.permission.CAMERA)
        val missing = permissions.filter {
            ContextCompat.checkSelfPermission(this, it) != PackageManager.PERMISSION_GRANTED
        }
        if (missing.isEmpty()) {
            result.success(true)
            return
        }
        pendingResult = result
        requestPermissions(missing.toTypedArray(), requestCode)
    }

    override fun onRequestPermissionsResult(requestCode: Int, permissions: Array<out String>, grantResults: IntArray) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults)
        if (requestCode != this.requestCode) return
        pendingResult?.success(grantResults.isNotEmpty() && grantResults.all { it == PackageManager.PERMISSION_GRANTED })
        pendingResult = null
    }

    private fun permissionsMap(): Map<String, Boolean> {
        val notifications = Build.VERSION.SDK_INT < 33 ||
            ContextCompat.checkSelfPermission(this, Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED
        return mapOf(
            "sms" to (ContextCompat.checkSelfPermission(this, Manifest.permission.RECEIVE_SMS) == PackageManager.PERMISSION_GRANTED),
            "notifications" to notifications,
            "camera" to (ContextCompat.checkSelfPermission(this, Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED),
        )
    }

    private fun statusMap(): Map<String, Any> {
        return mapOf(
            "running" to SmsForegroundService.isRunning,
            "queued" to QueueStore.count(this),
        )
    }

    private fun messagesMap(): List<Map<String, Any?>> {
        return MessageStore.all(this).map { record ->
            mapOf(
                "id" to record.id,
                "provider" to record.provider,
                "sender_id" to record.senderId,
                "amount" to record.amount,
                "trx_id" to record.trxId,
                "reference" to record.reference,
                "received_at" to record.receivedAt,
                "status" to record.status,
                "attempts" to record.attempts,
            )
        }
    }

    private fun serverAllowed(value: String): Boolean {
        val uri = Uri.parse(value)
        if (uri.scheme == "https" && !uri.host.isNullOrEmpty()) return true
        return uri.scheme == "http" && (uri.host == "10.0.2.2" || uri.host == "localhost" || uri.host == "127.0.0.1")
    }
}
