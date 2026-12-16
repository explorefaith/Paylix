package bd.swippay.app

import android.Manifest
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.util.Log
import androidx.core.content.ContextCompat

class BootReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action != Intent.ACTION_BOOT_COMPLETED) return
        val settings = LocalStore.settings(context) ?: return
        if (!settings.enabled) return
        if (ContextCompat.checkSelfPermission(context, Manifest.permission.RECEIVE_SMS) != PackageManager.PERMISSION_GRANTED) return
        try {
            SmsForegroundService.start(context)
        } catch (exception: RuntimeException) {
            Log.w("SwipPayBoot", "Android did not allow the service to restart after boot.")
        }
    }
}
