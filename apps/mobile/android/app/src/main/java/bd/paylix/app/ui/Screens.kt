package bd.paylix.app.ui

import android.Manifest
import android.content.pm.PackageManager
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.automirrored.filled.ArrowForward
import androidx.compose.material.icons.automirrored.filled.Article
import androidx.compose.material.icons.filled.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.core.content.ContextCompat
import bd.paylix.app.*
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.util.Calendar

@Composable
fun TopBar(
    title: String,
    onBack: (() -> Unit)? = null,
    actions: (@Composable RowScope.() -> Unit)? = null,
) {
    Row(
        Modifier.fillMaxWidth().padding(horizontal = 8.dp, vertical = 6.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        if (onBack != null) {
            IconButton(onClick = onBack) {
                Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = "Back", tint = palette.ink)
            }
        }
        Text(title, style = MaterialTheme.typography.titleLarge, color = palette.ink, modifier = Modifier.weight(1f))
        if (actions != null) actions()
    }
}

@Composable
fun OnboardingScreen(
    onRequestPermissions: () -> Unit,
    onPair: () -> Unit,
    permissions: PermissionState?,
    error: String?,
    busy: Boolean,
) {
    val ready = permissions?.sms == true && permissions.notifications == true
    Column(
        Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(horizontal = 22.dp, vertical = 16.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            SwipPayMark(26)
            Spacer(Modifier.width(10.dp))
            Text("SwipPay", style = MaterialTheme.typography.titleLarge, color = palette.ink)
        }
        Spacer(Modifier.height(36.dp))
        Text(
            "Your store confirms\na payment in seconds.",
            style = MaterialTheme.typography.displayMedium,
            color = palette.ink,
        )
        Spacer(Modifier.height(12.dp))
        Text(
            "SwipPay reads allowed bKash and Nagad SMS on this phone and shows the result in your dashboard. It never holds or moves money.",
            style = MaterialTheme.typography.bodyLarge,
            color = palette.inkSoft,
        )
        Spacer(Modifier.height(22.dp))
        SwipPayCard(Modifier.fillMaxWidth()) {
            FactRow(Icons.Filled.Sms, "Allowed senders only", "Only senders you allow are read. Everything else stays untouched.")
            Spacer(Modifier.height(14.dp))
            FactRow(Icons.Filled.Shield, "OTP and PIN dropped", "Sensitive messages are dropped on this phone. They are never sent.")
            Spacer(Modifier.height(14.dp))
            FactRow(Icons.Filled.CloudUpload, "Signed uploads", "Each upload is signed. Offline messages wait in an encrypted queue.")
        }
        Spacer(Modifier.height(16.dp))
        PermissionRow("Receive SMS", permissions?.sms)
        PermissionRow("Notifications", permissions?.notifications)
        if (error != null) {
            Spacer(Modifier.height(10.dp))
            Text(error, color = palette.clay, style = MaterialTheme.typography.bodyMedium)
        }
        Spacer(Modifier.height(22.dp))
        Button(
            onClick = onRequestPermissions,
            enabled = !busy,
            modifier = Modifier.fillMaxWidth(),
            shape = RoundedCornerShape(14.dp),
            colors = ButtonDefaults.buttonColors(containerColor = palette.night, contentColor = palette.surface),
        ) {
            Text(if (busy) "Requesting…" else if (ready) "Permissions allowed" else "Allow permissions")
        }
        Spacer(Modifier.height(12.dp))
        OutlinedButton(
            onClick = onPair,
            modifier = Modifier.fillMaxWidth(),
            shape = RoundedCornerShape(14.dp),
        ) {
            Text("Pair this phone", color = palette.ink)
        }
        Spacer(Modifier.height(16.dp))
        Text(
            "SwipPay is independent and not affiliated with bKash or Nagad. It never holds or moves money.",
            style = MaterialTheme.typography.bodySmall,
            color = palette.inkSoft,
        )
    }
}

@Composable
private fun FactRow(icon: androidx.compose.ui.graphics.vector.ImageVector, title: String, body: String) {
    Row(verticalAlignment = Alignment.Top) {
        Icon(icon, contentDescription = null, tint = palette.bronze, modifier = Modifier.size(20.dp))
        Spacer(Modifier.width(12.dp))
        Column {
            Text(title, style = MaterialTheme.typography.titleSmall, color = palette.ink)
            Text(body, style = MaterialTheme.typography.bodySmall, color = palette.inkSoft)
        }
    }
}

@Composable
private fun PermissionRow(label: String, granted: Boolean?) {
    Row(Modifier.fillMaxWidth().padding(vertical = 6.dp), verticalAlignment = Alignment.CenterVertically) {
        Icon(
            when {
                granted == null -> Icons.Filled.Circle
                granted -> Icons.Filled.CheckCircle
                else -> Icons.Filled.ErrorOutline
            },
            contentDescription = null,
            tint = when {
                granted == true -> palette.pine
                granted == false -> palette.clay
                else -> palette.field
            },
            modifier = Modifier.size(18.dp),
        )
        Spacer(Modifier.width(10.dp))
        Column {
            Text(label, style = MaterialTheme.typography.bodyMedium, color = palette.ink)
            Text(
                when {
                    granted == null -> "Checking"
                    granted -> "Allowed"
                    else -> "Not allowed"
                },
                style = MaterialTheme.typography.bodySmall,
                color = if (granted == false) palette.clay else palette.inkSoft,
            )
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun PairingScreen(
    onBack: () -> Unit,
    onPaired: (DeviceConfig) -> Unit,
) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var code by remember { mutableStateOf("") }
    var name by remember { mutableStateOf("My phone") }
    var busy by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    var notice by remember { mutableStateOf<String?>(null) }
    var showScanner by remember { mutableStateOf(false) }
    // The production address, but editable: an unreachable server is the one
    // failure a merchant cannot get past from inside the app.
    var serverUrl by remember { mutableStateOf(ApiConfig.DEFAULT_URL) }
    var showServer by remember { mutableStateOf(false) }

    fun openScanner() {
        val granted = ContextCompat.checkSelfPermission(context, Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED
        if (granted) {
            showScanner = true
            return
        }
        val activity = context.findMainActivity()
        if (activity == null) {
            error = "Camera permission is needed to scan the pairing QR code."
            return
        }
        activity.requestPermissionsCompat(listOf(Manifest.permission.CAMERA)) { result ->
            if (result[Manifest.permission.CAMERA] == true) {
                error = null
                showScanner = true
            } else {
                error = "Camera permission is needed to scan the pairing QR code."
            }
        }
    }

    if (showScanner) {
        QrScannerScreen(
            onBack = { showScanner = false },
            onCode = { scanned ->
                showScanner = false
                code = scanned
                error = null
                notice = "Code scanned. Add a phone name, then tap Pair."
            },
        )
        return
    }

    Column(Modifier.fillMaxSize()) {
        TopBar("Pair this phone", onBack)
        Column(
            Modifier.weight(1f).verticalScroll(rememberScrollState()).padding(horizontal = 22.dp),
        ) {
            Text("Connect this phone\nto your store.", style = MaterialTheme.typography.displayMedium, color = palette.ink)
            Spacer(Modifier.height(12.dp))
            Text(
                "Scan the QR code from your SwipPay dashboard, or type the one-time code. It expires after five minutes.",
                style = MaterialTheme.typography.bodyMedium,
                color = palette.inkSoft,
            )
            Spacer(Modifier.height(16.dp))
            OutlinedButton(
                onClick = { openScanner() },
                modifier = Modifier.fillMaxWidth(),
                shape = RoundedCornerShape(14.dp),
            ) {
                Icon(Icons.Filled.QrCodeScanner, contentDescription = null, tint = palette.ink, modifier = Modifier.size(20.dp))
                Spacer(Modifier.width(8.dp))
                Text("Scan QR code", color = palette.ink)
            }
            Spacer(Modifier.height(20.dp))
            Text("Pairing code", style = MaterialTheme.typography.labelLarge, color = palette.ink)
            Spacer(Modifier.height(6.dp))
            OutlinedTextField(
                value = code,
                onValueChange = { code = it.filter { c -> c.isDigit() }.take(8) },
                placeholder = { Text("8-digit code") },
                singleLine = true,
                modifier = Modifier.fillMaxWidth(),
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number),
                shape = RoundedCornerShape(12.dp),
            )
            Spacer(Modifier.height(14.dp))
            Text("Phone name", style = MaterialTheme.typography.labelLarge, color = palette.ink)
            Spacer(Modifier.height(6.dp))
            OutlinedTextField(
                value = name,
                onValueChange = { if (it.length <= 60) name = it },
                placeholder = { Text("My phone") },
                singleLine = true,
                modifier = Modifier.fillMaxWidth(),
                shape = RoundedCornerShape(12.dp),
            )
            Spacer(Modifier.height(10.dp))
            // Folded away by default: a merchant should never need it, but it is
            // the only way out when the build's address is wrong or the server
            // has moved.
            TextButton(onClick = { showServer = !showServer }) {
                Text(
                    if (showServer) "Hide server address" else "Server address",
                    style = MaterialTheme.typography.labelLarge,
                    color = palette.inkSoft,
                )
            }
            if (showServer) {
                Spacer(Modifier.height(6.dp))
                Text("Server address", style = MaterialTheme.typography.labelLarge, color = palette.ink)
                Spacer(Modifier.height(6.dp))
                OutlinedTextField(
                    value = serverUrl,
                    onValueChange = { if (it.length <= 200) serverUrl = it },
                    placeholder = { Text(ApiConfig.DEFAULT_URL) },
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth(),
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri),
                    shape = RoundedCornerShape(12.dp),
                )
                Spacer(Modifier.height(6.dp))
                Text(
                    "Leave this as it is unless you are running your own server. It must start with http:// or https://.",
                    style = MaterialTheme.typography.bodySmall,
                    color = palette.inkSoft,
                )
            }
            if (notice != null) {
                Spacer(Modifier.height(10.dp))
                Text(notice!!, color = palette.pine, style = MaterialTheme.typography.bodyMedium)
            }
            if (error != null) {
                Spacer(Modifier.height(10.dp))
                Text(error!!, color = palette.clay, style = MaterialTheme.typography.bodyMedium)
            }
        }
        Box(Modifier.padding(horizontal = 22.dp, vertical = 16.dp).imePadding().navigationBarsPadding()) {
            Button(
                onClick = {
                    val trimmedCode = code.trim()
                    val trimmedName = name.trim()
                    when {
                        !Regex("^\\d{8}$").matches(trimmedCode) -> error = "Enter the 8-digit pairing code, or scan the QR code."
                        trimmedName.isEmpty() || trimmedName.length > 60 -> error = "Use a phone name between 1 and 60 characters."
                        !ApiConfig.looksUsable(serverUrl) -> error = "The server address must be an http:// or https:// address."
                        else -> {
                            busy = true
                            error = null
                            notice = null
                            scope.launch {
                                try {
                                    val result = withContext(Dispatchers.IO) {
                                        ApiClient.pair(ApiConfig.normalize(serverUrl), trimmedCode, trimmedName)
                                    }
                                    val preview = DeviceConfig(
                                        serverUrl = ApiConfig.normalize(serverUrl),
                                        deviceId = result.deviceId,
                                        secret = result.secret,
                                        deviceName = trimmedName,
                                        senderIds = emptyList(),
                                    )
                                    var senderIds: List<String> = emptyList()
                                    var warning: String? = null
                                    try {
                                        val senders = withContext(Dispatchers.IO) { ApiClient.senders(preview) }
                                        senderIds = senders.map { it.key }
                                    } catch (_: ApiException) {
                                        warning = "The phone paired, but the sender list could not load. Open SMS configuration to try again."
                                    }
                                    val config = preview.copyWith(senderIds = senderIds)
                                    val saved = withContext(Dispatchers.IO) { DeviceStore.save(context, config) }
                                    if (!saved) throw ApiException("Could not save the device configuration.")
                                    val nativeSaved = withContext(Dispatchers.IO) {
                                        LocalStore.save(context, DeviceSettings(config.serverUrl, config.deviceId, config.secret, config.senderIds, enabled = true))
                                    }
                                    if (!nativeSaved) throw ApiException("Could not save the device configuration.")
                                    if (warning != null) notice = warning
                                    onPaired(config)
                                } catch (e: ApiException) {
                                    error = e.message
                                } catch (_: Exception) {
                                    error = "Could not pair this phone. Check the server connection."
                                } finally {
                                    busy = false
                                }
                            }
                        }
                    }
                },
                enabled = !busy,
                modifier = Modifier.fillMaxWidth().height(52.dp),
                shape = RoundedCornerShape(14.dp),
                colors = ButtonDefaults.buttonColors(containerColor = palette.night, contentColor = palette.surface),
            ) {
                Text(if (busy) "Pairing…" else "Pair this phone")
            }
        }
    }
}

@Composable
fun HomeScreen(
    state: DeviceState,
    onOpenMessages: () -> Unit,
    onOpenService: () -> Unit,
    onOpenMessage: (PaymentMessage) -> Unit,
) {
    val ready = state.permissionsReady
    val subtitle = when {
        !ready -> "Android is blocking SMS or notifications. Forwarding cannot run."
        state.running -> "Watching for payment SMS from ${state.config.senderIds.size} allowed sender${if (state.config.senderIds.size == 1) "" else "s"}."
        else -> "Messages wait on this phone until you resume forwarding."
    }
    LazyColumn(
        Modifier.fillMaxSize(),
        contentPadding = PaddingValues(horizontal = 20.dp, vertical = 12.dp),
    ) {
        item {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Column(Modifier.weight(1f)) {
                    Text(greeting(), style = MaterialTheme.typography.bodySmall, color = palette.inkSoft)
                    Text(state.config.deviceName, style = MaterialTheme.typography.headlineMedium, color = palette.ink)
                }
                SwipPayMark(34)
            }
            Spacer(Modifier.height(18.dp))
            SwipPayCard(Modifier.fillMaxWidth(), color = if (ready && state.running) palette.night else palette.surface) {
                val fg = if (ready && state.running) palette.surface else palette.ink
                val sub = if (ready && state.running) palette.surface.copy(alpha = 0.85f) else palette.inkSoft
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Icon(
                        if (ready && state.running) Icons.Filled.PlayArrow else Icons.Filled.Pause,
                        contentDescription = null,
                        tint = palette.bronze,
                    )
                    Spacer(Modifier.width(8.dp))
                    Text(
                        when {
                            !ready -> "Permission needed"
                            state.running -> "Forwarding on"
                            else -> "Forwarding paused"
                        },
                        style = MaterialTheme.typography.titleMedium,
                        color = fg,
                    )
                    Spacer(Modifier.weight(1f))
                    StatusPill(
                        label = when {
                            !ready -> "Off"
                            state.running -> "On"
                            else -> "Paused"
                        },
                        tone = when {
                            !ready -> "error"
                            state.running -> "success"
                            else -> "warn"
                        },
                        compact = true,
                    )
                }
                Spacer(Modifier.height(6.dp))
                Text(subtitle, style = MaterialTheme.typography.bodySmall, color = sub)
                Spacer(Modifier.height(12.dp))
                val adaptive = LocalAdaptive.current
                if (adaptive.stackButtons) {
                    Button(
                        onClick = { state.toggleForwarding() },
                        enabled = !state.busy,
                        modifier = Modifier.fillMaxWidth(),
                        shape = RoundedCornerShape(12.dp),
                        colors = ButtonDefaults.buttonColors(containerColor = palette.bronze, contentColor = palette.surface),
                    ) { Text(if (state.running) "Pause forwarding" else "Resume forwarding") }
                    Spacer(Modifier.height(adaptive.tightGap))
                    Row(horizontalArrangement = Arrangement.spacedBy(adaptive.tightGap)) {
                        OutlinedButton(
                            onClick = onOpenService,
                            modifier = Modifier.weight(1f),
                            shape = RoundedCornerShape(12.dp),
                            contentPadding = PaddingValues(horizontal = 8.dp, vertical = 8.dp),
                        ) { Text("Service", color = fg, maxLines = 1) }
                        Button(
                            onClick = { state.retryNow() },
                            enabled = state.running && !state.busy,
                            modifier = Modifier.weight(1f),
                            shape = RoundedCornerShape(12.dp),
                            contentPadding = PaddingValues(horizontal = 8.dp, vertical = 8.dp),
                            colors = ButtonDefaults.buttonColors(containerColor = palette.tint, contentColor = palette.ink),
                        ) { Text("Retry now", maxLines = 1) }
                    }
                } else {
                    Row(horizontalArrangement = Arrangement.spacedBy(adaptive.tightGap)) {
                        OutlinedButton(
                            onClick = onOpenService,
                            modifier = Modifier.weight(1f),
                            shape = RoundedCornerShape(12.dp),
                            contentPadding = PaddingValues(horizontal = 8.dp, vertical = 8.dp),
                        ) { Text("Service", color = fg, maxLines = 1) }
                        Button(
                            onClick = { state.toggleForwarding() },
                            enabled = !state.busy,
                            modifier = Modifier.weight(1f),
                            shape = RoundedCornerShape(12.dp),
                            contentPadding = PaddingValues(horizontal = 8.dp, vertical = 8.dp),
                            colors = ButtonDefaults.buttonColors(containerColor = palette.bronze, contentColor = palette.surface),
                        ) { Text(if (state.running) "Pause" else "Resume", maxLines = 1) }
                        Button(
                            onClick = { state.retryNow() },
                            enabled = state.running && !state.busy,
                            modifier = Modifier.weight(1f),
                            shape = RoundedCornerShape(12.dp),
                            contentPadding = PaddingValues(horizontal = 8.dp, vertical = 8.dp),
                            colors = ButtonDefaults.buttonColors(containerColor = palette.tint, contentColor = palette.ink),
                        ) { Text("Retry now", maxLines = 1) }
                    }
                }
            }
            Spacer(Modifier.height(16.dp))

            // What the server has verified for this account, taken from the
            // server counters rather than estimated on the phone.
            val summary = state.summary
            SectionHeading("Payment activity", null)
            Spacer(Modifier.height(8.dp))
            Row(
                Modifier.fillMaxWidth().height(IntrinsicSize.Min),
                horizontalArrangement = Arrangement.spacedBy(12.dp),
            ) {
                StatCard(
                    Modifier.weight(1f),
                    "Verified",
                    (summary?.verifiedPayments ?: 0).toString(),
                    palette.pineSoft,
                    palette.pine,
                )
                StatCard(
                    Modifier.weight(1f),
                    "Messages read",
                    (summary?.smsTotal ?: state.messages.size).toString(),
                    palette.bronzeSoft,
                    palette.bronze,
                )
                StatCard(
                    Modifier.weight(1f),
                    "Queued here",
                    state.queued.toString(),
                    palette.tint,
                    palette.inkSoft,
                )
            }
            Spacer(Modifier.height(12.dp))
            Row(
                Modifier.fillMaxWidth().height(IntrinsicSize.Min),
                horizontalArrangement = Arrangement.spacedBy(12.dp),
            ) {
                StatCard(
                    Modifier.weight(1f),
                    "Rejected senders",
                    (summary?.senderRejected ?: state.rejectedCount).toString(),
                    palette.tint,
                    palette.clay,
                )
                StatCard(
                    Modifier.weight(1f),
                    "Under review",
                    (summary?.underReview ?: 0).toString(),
                    palette.bronzeSoft,
                    palette.bronze,
                )
                StatCard(
                    Modifier.weight(1f),
                    "Trusted senders",
                    (summary?.activeSenders ?: state.senders.count { it.active }).toString(),
                    palette.pineSoft,
                    palette.pine,
                )
            }

            Spacer(Modifier.height(20.dp))
            SectionHeading("Account and device", null)
            Spacer(Modifier.height(8.dp))
            SwipPayCard(Modifier.fillMaxWidth()) {
                InfoLine("Connected merchant", summary?.merchantEmail ?: "Signed in on this phone")
                HorizontalDivider(color = palette.line, modifier = Modifier.padding(vertical = 8.dp))
                InfoLine("Registered device", summary?.deviceName?.takeIf { it.isNotEmpty() } ?: state.config.deviceName)
                HorizontalDivider(color = palette.line, modifier = Modifier.padding(vertical = 8.dp))
                InfoLine("Monitoring", monitoringLabel(state))
                HorizontalDivider(color = palette.line, modifier = Modifier.padding(vertical = 8.dp))
                InfoLine("Last server sync", summary?.lastSyncAt?.let { formatIsoSync(it) } ?: "Not yet")
                HorizontalDivider(color = palette.line, modifier = Modifier.padding(vertical = 8.dp))
                InfoLine("Configuration version", state.config.configVersion.toString())
            }

            if ((summary?.underReview ?: 0) > 0 || (summary?.openFraudEvents ?: 0) > 0) {
                Spacer(Modifier.height(12.dp))
                Notice(
                    Icons.Filled.ReportProblem,
                    buildString {
                        if ((summary?.underReview ?: 0) > 0) {
                            append("${summary?.underReview} payment(s) are waiting for your review in the dashboard.")
                        }
                        if ((summary?.openFraudEvents ?: 0) > 0) {
                            if (isNotEmpty()) append(" ")
                            append("${summary?.openFraudEvents} suspicious event(s) are recorded.")
                        }
                    },
                )
            }

            Spacer(Modifier.height(24.dp))
            SectionHeading("Recent activity", if (state.messages.isEmpty()) null else "See all", onOpenMessages)
            Spacer(Modifier.height(8.dp))
        }
        if (state.loading && state.messages.isEmpty()) {
            item { Box(Modifier.fillMaxWidth().padding(48.dp), contentAlignment = Alignment.Center) { CircularProgressIndicator(color = palette.bronze) } }
        } else if (state.messages.isEmpty()) {
            item {
                EmptyState(Icons.Filled.Inbox, "No payments yet", "A payment SMS from an allowed bKash or Nagad sender will appear here after it arrives.")
            }
        } else {
            item {
                SwipPayCard(Modifier.fillMaxWidth()) {
                    state.recent.forEachIndexed { index, msg ->
                        if (index > 0) HorizontalDivider(color = palette.line, modifier = Modifier.padding(start = 68.dp))
                        MessageTile(msg) { onOpenMessage(msg) }
                    }
                }
            }
            item {
                Spacer(Modifier.height(20.dp))
                SwipPayCard(Modifier.fillMaxWidth(), color = palette.tint) {
                    Row(verticalAlignment = Alignment.Top) {
                        Icon(Icons.Filled.Lock, contentDescription = null, tint = palette.inkSoft, modifier = Modifier.size(18.dp))
                        Spacer(Modifier.width(10.dp))
                        Text(
                            "Only payment SMS from senders you allow are read. OTP and PIN messages are dropped on this phone.",
                            style = MaterialTheme.typography.bodySmall,
                            color = palette.inkSoft,
                        )
                    }
                }
                if (state.error != null) {
                    Spacer(Modifier.height(12.dp))
                    Text(state.error!!, color = palette.clay, style = MaterialTheme.typography.bodyMedium)
                }
            }
        }
    }
}

/** The monitoring state as a sentence a merchant can act on. */
private fun monitoringLabel(state: DeviceState): String {
    if (state.permissions?.sms != true || state.permissions?.notifications != true) {
        return "Blocked by Android permissions"
    }
    if (!state.running) return "Paused on this phone"
    val summary = state.summary
    return when (summary?.monitoringState) {
        "monitoring" -> "Monitoring, last sync ${summary.lastSyncAt?.let { formatIsoSync(it) } ?: "just now"}"
        "never_synced" -> "Monitoring, waiting for the first sync"
        "monitoring_off" -> "Monitoring is switched off"
        else -> "Monitoring"
    }
}

private fun formatIsoSync(value: String): String {
    return try {
        val parser = java.text.SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss", java.util.Locale.US)
        parser.timeZone = java.util.TimeZone.getTimeZone("UTC")
        val date = parser.parse(value.take(19)) ?: return value
        return formatTime(date)
    } catch (_: Exception) {
        value
    }
}

/**
 * One label/value pair. The two sides get a fixed share of the row: without it
 * a long value claims its whole intrinsic width and squeezes the label down to
 * a few pixels, which wraps the label one character per line.
 */
@Composable
private fun InfoLine(label: String, value: String) {
    Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
        Text(
            label,
            style = MaterialTheme.typography.bodySmall,
            color = palette.inkSoft,
            modifier = Modifier.weight(0.42f),
        )
        Spacer(Modifier.width(12.dp))
        Text(
            value,
            style = MaterialTheme.typography.bodySmall,
            color = palette.ink,
            fontWeight = FontWeight.Medium,
            textAlign = TextAlign.End,
            modifier = Modifier.weight(0.58f),
        )
    }
}

@Composable
private fun StatCard(modifier: Modifier, label: String, value: String, bg: androidx.compose.ui.graphics.Color, fg: androidx.compose.ui.graphics.Color) {
    Column(
        modifier.fillMaxHeight().clip(RoundedCornerShape(16.dp)).background(bg).padding(LocalAdaptive.current.cardPad * 0.75f),
    ) {
        // Two lines, because "Trusted senders" and "Rejected senders" do not fit
        // on one line at three columns on a 360dp phone, and an ellipsis there
        // would read as "Trusted send…".
        Text(label, style = MaterialTheme.typography.labelMedium, color = fg, maxLines = 2, overflow = TextOverflow.Ellipsis)
        Spacer(Modifier.height(4.dp))
        Text(value, style = MaterialTheme.typography.headlineSmall, color = palette.ink)
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun MessagesScreen(state: DeviceState, onOpenMessage: (PaymentMessage) -> Unit) {
    var search by remember { mutableStateOf("") }
    var filter by remember { mutableStateOf(0) } // 0 all, 1 bkash, 2 nagad
    val visible = state.messages.filter { msg ->
        if (filter == 1 && msg.provider != "bkash") return@filter false
        if (filter == 2 && msg.provider != "nagad") return@filter false
        val q = search.trim().lowercase()
        if (q.isEmpty()) return@filter true
        listOf(msg.amountLabel, msg.amount ?: "", msg.trxId ?: "", msg.senderId, msg.reference ?: "", msg.providerName)
            .any { it.lowercase().contains(q) }
    }
    Column(Modifier.fillMaxSize().imePadding().padding(horizontal = 20.dp)) {
        Spacer(Modifier.height(12.dp))
        Text("Messages", style = MaterialTheme.typography.headlineMedium, color = palette.ink)
        Spacer(Modifier.height(14.dp))
        OutlinedTextField(
            value = search,
            onValueChange = { search = it },
            placeholder = { Text("Search amount, TrxID or sender") },
            leadingIcon = { Icon(Icons.Filled.Search, contentDescription = null, tint = palette.inkMute) },
            singleLine = true,
            modifier = Modifier.fillMaxWidth(),
            shape = RoundedCornerShape(14.dp),
        )
        Spacer(Modifier.height(14.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            listOf("All", "bKash", "Nagad").forEachIndexed { index, label ->
                val selected = filter == index
                Box(
                    Modifier
                        .clip(RoundedCornerShape(50))
                        .background(if (selected) palette.night else palette.surface)
                        .border(1.dp, palette.line, RoundedCornerShape(50))
                        .clickable { filter = index }
                        .padding(horizontal = 14.dp, vertical = 8.dp),
                ) {
                    Text(label, color = if (selected) palette.surface else palette.ink, style = MaterialTheme.typography.labelLarge)
                }
            }
        }
        Spacer(Modifier.height(12.dp))
        if (visible.isEmpty()) {
            EmptyState(
                Icons.Filled.Inbox,
                if (state.messages.isEmpty()) "No payments yet" else "No message matches",
                if (state.messages.isEmpty()) "Allowed payment SMS will appear here." else "Try another search or filter.",
            )
        } else {
            Column(Modifier.weight(1f).verticalScroll(rememberScrollState()).graphicsLayer { compositingStrategy = androidx.compose.ui.graphics.CompositingStrategy.Auto }) {
                SwipPayCard(Modifier.fillMaxWidth()) {
                    visible.forEachIndexed { index, msg ->
                        if (index > 0) HorizontalDivider(color = palette.line, modifier = Modifier.padding(start = 68.dp))
                        MessageTile(msg) { onOpenMessage(msg) }
                    }
                }
                Spacer(Modifier.height(16.dp))
            }
        }
    }
}

@Composable
fun MessageDetailScreen(message: PaymentMessage, state: DeviceState, onBack: () -> Unit) {
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState())) {
        TopBar("Payment message", onBack)
        Column(Modifier.padding(horizontal = 20.dp)) {
            SwipPayCard(Modifier.fillMaxWidth()) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    ProviderBadge(message.provider, 44)
                    Spacer(Modifier.width(12.dp))
                    Column {
                        Text(message.providerName, style = MaterialTheme.typography.titleMedium, color = palette.ink)
                        Text(message.senderId, style = MaterialTheme.typography.bodySmall, color = palette.inkSoft)
                    }
                }
                Spacer(Modifier.height(16.dp))
                Text(
                    if (message.amount != null) message.amountLabel else "Unreadable payment",
                    style = if (message.amountLabel.length > 12) MaterialTheme.typography.headlineMedium else MaterialTheme.typography.displayMedium,
                    color = palette.ink,
                    maxLines = 2,
                    overflow = TextOverflow.Ellipsis,
                )
                Spacer(Modifier.height(12.dp))
                DetailRow("Status", message.stateLabel)
                DetailRow("Time", formatTime(message.receivedAt))
                if (message.trxId != null) DetailRow("TrxID", message.trxId)
                if (message.reference != null) DetailRow("Reference", message.reference)
                DetailRow("Attempts", message.attempts.toString())
            }
            Spacer(Modifier.height(16.dp))
            Text(
                "This is only what this phone parsed from the SMS. The server checks the same values again.",
                style = MaterialTheme.typography.bodySmall,
                color = palette.inkSoft,
            )
        }
    }
}

@Composable
private fun DetailRow(label: String, value: String) {
    Row(Modifier.fillMaxWidth().padding(vertical = 7.dp)) {
        Text(label, style = MaterialTheme.typography.bodySmall, color = palette.inkSoft, modifier = Modifier.width(84.dp))
        Text(value, style = MaterialTheme.typography.bodyMedium, color = palette.ink, modifier = Modifier.weight(1f), maxLines = 2, overflow = TextOverflow.Ellipsis)
    }
}

@Composable
fun ServiceScreen(state: DeviceState, onBack: () -> Unit) {
    val ready = state.permissionsReady
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState())) {
        TopBar("Notifications & service", onBack)
        Column(Modifier.padding(horizontal = 20.dp, vertical = 4.dp)) {
            SwipPayCard(Modifier.fillMaxWidth()) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    StatusDot(if (ready) (if (state.running) palette.pine else palette.bronze) else palette.clay)
                    Spacer(Modifier.width(9.dp))
                    Text(
                        when {
                            !ready -> "Permission needed"
                            state.running -> "Forwarding on"
                            else -> "Forwarding paused"
                        },
                        style = MaterialTheme.typography.titleLarge,
                        color = palette.ink,
                        modifier = Modifier.weight(1f),
                    )
                    Switch(
                        checked = state.running,
                        onCheckedChange = { if (ready && !state.busy) state.toggleForwarding() },
                        enabled = ready && !state.busy,
                    )
                }
                Spacer(Modifier.height(6.dp))
                Text("${state.queued} message${if (state.queued == 1) "" else "s"} waiting in the encrypted queue.", style = MaterialTheme.typography.bodySmall, color = palette.inkSoft)
            }
            Spacer(Modifier.height(16.dp))
            Text("Permissions", style = MaterialTheme.typography.labelMedium, color = palette.inkSoft)
            Spacer(Modifier.height(8.dp))
            SwipPayCard(Modifier.fillMaxWidth()) {
                PermissionTile(Icons.Filled.Sms, "Receive SMS", "Reads messages from allowed senders only.", state.permissions?.sms)
                HorizontalDivider(color = palette.line, modifier = Modifier.padding(start = 50.dp))
                PermissionTile(Icons.Filled.Notifications, "Notifications", "Android needs this to show the ongoing service.", state.permissions?.notifications)
            }
            Spacer(Modifier.height(14.dp))
            Button(
                onClick = { state.refresh(silent = true) },
                enabled = !ready,
                modifier = Modifier.fillMaxWidth(),
                shape = RoundedCornerShape(14.dp),
                colors = ButtonDefaults.buttonColors(containerColor = palette.night, contentColor = palette.surface),
            ) { Text(if (ready) "Permissions granted" else "Allow permissions") }
            Spacer(Modifier.height(10.dp))
            OutlinedButton(onClick = { state.openSettings() }, modifier = Modifier.fillMaxWidth(), shape = RoundedCornerShape(14.dp)) {
                Text("Open Android app settings", color = palette.ink)
            }
            Spacer(Modifier.height(28.dp))
            Text("How an upload works", style = MaterialTheme.typography.titleLarge, color = palette.ink)
            Spacer(Modifier.height(12.dp))
            StepRow("1", "An SMS arrives from a sender you allowed.")
            StepRow("2", "An OTP or PIN match is dropped on this phone.")
            StepRow("3", "The message waits in an encrypted local queue.")
            StepRow("4", "SwipPay signs the upload and retries while offline.")
            Spacer(Modifier.height(18.dp))
            SwipPayCard(Modifier.fillMaxWidth(), color = palette.tint) {
                Row(verticalAlignment = Alignment.Top) {
                    Icon(Icons.Filled.Visibility, contentDescription = null, tint = palette.inkSoft, modifier = Modifier.size(18.dp))
                    Spacer(Modifier.width(10.dp))
                    Text(
                        "The foreground service is always visible in the notification shade. SwipPay has no hidden mode. Pausing stops forwarding but keeps the phone paired.",
                        style = MaterialTheme.typography.bodySmall,
                        color = palette.inkSoft,
                    )
                }
            }
            Spacer(Modifier.height(24.dp))
        }
    }
}

@Composable
private fun PermissionTile(icon: androidx.compose.ui.graphics.vector.ImageVector, title: String, body: String, granted: Boolean?) {
    Row(Modifier.fillMaxWidth().padding(vertical = 12.dp), verticalAlignment = Alignment.CenterVertically) {
        Icon(icon, contentDescription = null, tint = palette.bronze, modifier = Modifier.size(22.dp))
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(title, style = MaterialTheme.typography.titleSmall, color = palette.ink)
            Text(body, style = MaterialTheme.typography.bodySmall, color = palette.inkSoft)
        }
        StatusPill(
            label = when (granted) { null -> "Checking"; true -> "Allowed"; false -> "Off" },
            tone = when (granted) { null -> "neutral"; true -> "success"; false -> "error" },
            compact = true,
        )
    }
}

@Composable
private fun StepRow(number: String, text: String) {
    Row(Modifier.fillMaxWidth().padding(bottom = 12.dp), verticalAlignment = Alignment.Top) {
        Box(
            Modifier.size(24.dp).clip(RoundedCornerShape(8.dp)).background(palette.tint),
            contentAlignment = Alignment.Center,
        ) { Text(number, style = MaterialTheme.typography.labelSmall, color = palette.ink) }
        Spacer(Modifier.width(12.dp))
        Text(text, style = MaterialTheme.typography.bodyMedium, color = palette.inkSoft, modifier = Modifier.weight(1f))
    }
}

@Composable
fun AccountScreen(state: DeviceState, onDisconnected: () -> Unit, onBack: () -> Unit) {
    val context = LocalContext.current
    var confirm by remember { mutableStateOf(false) }
    val host = try { java.net.URI(state.config.serverUrl).host ?: state.config.serverUrl } catch (_: Exception) { state.config.serverUrl }
    val shortId = if (state.config.deviceId.length > 13) state.config.deviceId.take(8) + "…" else state.config.deviceId
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState())) {
        TopBar("This phone", onBack)
        Column(Modifier.padding(horizontal = 20.dp)) {
            SwipPayCard(Modifier.fillMaxWidth()) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Column(Modifier.weight(1f)) {
                        Text("Paired device", style = MaterialTheme.typography.labelMedium, color = palette.inkSoft)
                        Spacer(Modifier.height(2.dp))
                        Text(state.config.deviceName, style = MaterialTheme.typography.titleLarge, color = palette.ink)
                    }
                    StatusPill(
                        label = if (state.permissionsReady) (if (state.running) "Active" else "Paused") else "Attention",
                        tone = if (state.permissionsReady) (if (state.running) "success" else "warn") else "error",
                        compact = true,
                    )
                }
            }
            Spacer(Modifier.height(20.dp))
            Text("Connection", style = MaterialTheme.typography.labelMedium, color = palette.inkSoft)
            Spacer(Modifier.height(8.dp))
            SwipPayCard(Modifier.fillMaxWidth()) {
                InfoRow("Server", host)
                HorizontalDivider(color = palette.line)
                InfoRow("Device ID", shortId)
                HorizontalDivider(color = palette.line)
                InfoRow("Allowed senders", state.config.senderIds.size.toString())
                HorizontalDivider(color = palette.line)
                InfoRow("Queue", "${state.queued} waiting")
                HorizontalDivider(color = palette.line)
                InfoRow("Payment history", "${state.messages.size} on this phone")
            }
            Spacer(Modifier.height(16.dp))
            Text(
                "The device secret is stored in the Android Keystore and signs each upload. It is never shown here. Revoke this phone from your SwipPay dashboard to stop its requests immediately.",
                style = MaterialTheme.typography.bodySmall,
                color = palette.inkSoft,
            )
            Spacer(Modifier.height(28.dp))
            OutlinedButton(
                onClick = { confirm = true },
                modifier = Modifier.fillMaxWidth(),
                shape = RoundedCornerShape(12.dp),
            ) {
                Icon(Icons.Filled.LinkOff, contentDescription = null, tint = palette.clay, modifier = Modifier.size(18.dp))
                Spacer(Modifier.width(8.dp))
                Text("Disconnect this phone", color = palette.clay)
            }
            Spacer(Modifier.height(24.dp))
        }
    }
    if (confirm) {
        AlertDialog(
            onDismissRequest = { confirm = false },
            title = { Text("Disconnect this phone?") },
            text = { Text("The secret and queue on this phone will be deleted. Your SwipPay account history stays on the server.") },
            confirmButton = {
                TextButton(onClick = {
                    confirm = false
                    state.disconnect()
                    onDisconnected()
                }) { Text("Disconnect", color = palette.clay) }
            },
            dismissButton = { TextButton(onClick = { confirm = false }) { Text("Cancel") } },
        )
    }
}

@Composable
private fun InfoRow(label: String, value: String) {
    Row(Modifier.fillMaxWidth().padding(horizontal = 4.dp, vertical = 14.dp)) {
        Text(label, style = MaterialTheme.typography.bodySmall, color = palette.inkSoft, modifier = Modifier.weight(1f))
        Text(value, style = MaterialTheme.typography.bodyMedium.copy(fontWeight = FontWeight.Medium), color = palette.ink, modifier = Modifier.weight(1f), textAlign = TextAlign.End, maxLines = 1, overflow = TextOverflow.Ellipsis)
    }
}

@Composable
fun SecurityScreen(state: DeviceState, onBack: () -> Unit) {
    val scope = rememberCoroutineScope()
    val context = LocalContext.current
    var clearing by remember { mutableStateOf(false) }
    var hasPin by remember { mutableStateOf(PinStore.hasPin(context)) }
    var biometricOn by remember { mutableStateOf(PinStore.biometricEnabled(context)) }
    var showPinFlow by remember { mutableStateOf(false) }
    val bioAvailable = remember { biometricAvailable(context) }
    if (showPinFlow) {
        PinSetupScreen(
            heading = if (hasPin) "Change app PIN" else "Set app PIN",
            onCancel = { showPinFlow = false },
            onFinished = { saved ->
                showPinFlow = false
                if (saved) hasPin = true
            },
        )
        return
    }
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState())) {
        TopBar("Security & privacy", onBack)
        Column(Modifier.padding(horizontal = 20.dp)) {
            Text("Stored on this phone", style = MaterialTheme.typography.labelMedium, color = palette.inkSoft)
            Spacer(Modifier.height(8.dp))
            SwipPayCard(Modifier.fillMaxWidth()) {
                Text(
                    "Your device secret, the encrypted queue and payment history stay on this phone. The secret is encrypted with the Android Keystore.",
                    style = MaterialTheme.typography.bodyMedium,
                    color = palette.inkSoft,
                )
            }
            Spacer(Modifier.height(24.dp))
            Text("App lock", style = MaterialTheme.typography.labelMedium, color = palette.inkSoft)
            Spacer(Modifier.height(8.dp))
            SwipPayCard(Modifier.fillMaxWidth()) {
                Text(
                    when {
                        biometricOn && hasPin -> "The app opens locked and accepts your fingerprint or face, with the PIN as the fallback. Payment SMS still arrive in the background."
                        biometricOn -> "The app opens locked and waits for your fingerprint or face. Payment SMS still arrive in the background."
                        hasPin -> "The app opens locked and asks for your PIN. Payment SMS still arrive in the background."
                        else -> "Lock the app with your fingerprint or face, or with a 4-digit PIN, so other people cannot open it."
                    },
                    style = MaterialTheme.typography.bodyMedium,
                    color = palette.inkSoft,
                )
                Spacer(Modifier.height(14.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    OutlinedButton(
                        onClick = { showPinFlow = true },
                        modifier = Modifier.weight(1f),
                        shape = RoundedCornerShape(12.dp),
                    ) { Text(if (hasPin) "Change PIN" else "Set PIN", color = palette.ink) }
                    if (hasPin) {
                        OutlinedButton(
                            onClick = {
                                PinStore.clearPin(context)
                                hasPin = false
                            },
                            modifier = Modifier.weight(1f),
                            shape = RoundedCornerShape(12.dp),
                        ) { Text("Remove PIN", color = palette.clay) }
                    }
                }
                if (bioAvailable) {
                    Spacer(Modifier.height(6.dp))
                    HorizontalDivider(color = palette.line, modifier = Modifier.padding(vertical = 8.dp))
                    Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                        Icon(Icons.Filled.Fingerprint, contentDescription = null, tint = palette.bronze, modifier = Modifier.size(22.dp))
                        Spacer(Modifier.width(12.dp))
                        Column(Modifier.weight(1f)) {
                            Text("Fingerprint / face unlock", style = MaterialTheme.typography.titleSmall, color = palette.ink)
                            Text(
                                if (hasPin) {
                                    "Unlock with the phone's biometric instead of typing the PIN."
                                } else {
                                    "Use the fingerprint or face already set up on this phone. Its screen lock is the fallback."
                                },
                                style = MaterialTheme.typography.bodySmall,
                                color = palette.inkSoft,
                            )
                        }
                        Switch(
                            checked = biometricOn,
                            onCheckedChange = { checked ->
                                biometricOn = PinStore.setBiometricEnabled(context, checked) && checked
                            },
                        )
                    }
                }
            }
            Spacer(Modifier.height(24.dp))
            Text("What leaves the phone", style = MaterialTheme.typography.labelMedium, color = palette.inkSoft)
            Spacer(Modifier.height(8.dp))
            SwipPayCard(Modifier.fillMaxWidth()) {
                Text(
                    "Only a payment message from an allowed sender is signed and sent, with the device ID. SwipPay does not send your contacts, location, other SMS or app usage.",
                    style = MaterialTheme.typography.bodyMedium,
                    color = palette.inkSoft,
                )
                Spacer(Modifier.height(14.dp))
                HorizontalDivider(color = palette.line)
                Spacer(Modifier.height(14.dp))
                Text(
                    "Messages that look like an OTP or PIN are dropped on this phone. The original SMS text is not kept in your payment history.",
                    style = MaterialTheme.typography.bodySmall,
                    color = palette.inkSoft,
                )
            }
            Spacer(Modifier.height(24.dp))
            Text("Local history", style = MaterialTheme.typography.labelMedium, color = palette.inkSoft)
            Spacer(Modifier.height(8.dp))
            SwipPayCard(Modifier.fillMaxWidth()) {
                Text(
                    "${state.messages.size} payment message${if (state.messages.size == 1) "" else "s"} stored on this phone.",
                    style = MaterialTheme.typography.bodyMedium,
                    color = palette.ink,
                )
                Spacer(Modifier.height(14.dp))
                OutlinedButton(
                    onClick = {
                        clearing = true
                        scope.launch {
                            withContext(Dispatchers.IO) { state.clearMessages() }
                            clearing = false
                        }
                    },
                    enabled = !clearing && state.messages.isNotEmpty(),
                    modifier = Modifier.fillMaxWidth().heightIn(min = 46.dp),
                    shape = RoundedCornerShape(12.dp),
                ) { Text(if (clearing) "Clearing…" else "Clear payment history", color = palette.ink) }
            }
            Spacer(Modifier.height(20.dp))
            Row(verticalAlignment = Alignment.Top) {
                Icon(Icons.Filled.Info, contentDescription = null, tint = palette.inkMute, modifier = Modifier.size(16.dp))
                Spacer(Modifier.width(8.dp))
                Text(
                    "Unpairing this phone deletes the secret and the queue. Your SwipPay account history stays on the server.",
                    style = MaterialTheme.typography.bodySmall,
                    color = palette.inkSoft,
                )
            }
            Spacer(Modifier.height(24.dp))
        }
    }
}

@Composable
fun AboutScreen(onBack: () -> Unit) {
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState())) {
        TopBar("About SwipPay", onBack)
        Column(Modifier.padding(horizontal = 20.dp)) {
            Column(Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
                SwipPayMark(64)
                Spacer(Modifier.height(14.dp))
                Text("SwipPay", style = MaterialTheme.typography.displayMedium, color = palette.ink)
                Spacer(Modifier.height(4.dp))
                Text(AppInfo.VERSION_LABEL, style = MaterialTheme.typography.bodySmall, color = palette.inkSoft)
            }
            Spacer(Modifier.height(28.dp))
            Text(
                "Payment verification for sellers in Bangladesh. SwipPay reads payment SMS from senders you choose, so your store can confirm an order without you checking your phone.",
                style = MaterialTheme.typography.bodyLarge,
                color = palette.inkSoft,
            )
            Spacer(Modifier.height(24.dp))
            Text("What this phone does", style = MaterialTheme.typography.titleMedium, color = palette.ink)
            Spacer(Modifier.height(10.dp))
            PointRow("Listens only to bKash and Nagad senders you allowed.")
            PointRow("Drops OTP and PIN messages before any upload.")
            PointRow("Keeps a signed, encrypted queue when the network drops.")
            PointRow("Shows the forwarding result for every payment message.")
            Spacer(Modifier.height(24.dp))
            SwipPayCard(Modifier.fillMaxWidth(), color = palette.tint) {
                Text("Independence", style = MaterialTheme.typography.titleSmall, color = palette.ink)
                Spacer(Modifier.height(6.dp))
                Text(
                    "SwipPay is independent and not affiliated with bKash or Nagad. It never holds or moves money, and a forwarded SMS is not proof of settlement by itself.",
                    style = MaterialTheme.typography.bodySmall,
                    color = palette.inkSoft,
                )
            }
            Spacer(Modifier.height(20.dp))
            Text(
                "Support and account details are on your SwipPay dashboard. Revoking this phone there stops its uploads immediately.",
                style = MaterialTheme.typography.bodySmall,
                color = palette.inkSoft,
            )
            Spacer(Modifier.height(28.dp))
            HorizontalDivider(color = palette.line)
            Spacer(Modifier.height(14.dp))
            Text(
                "Made for small shops that would rather serve the next customer.",
                style = MaterialTheme.typography.bodySmall,
                color = palette.inkSoft,
                textAlign = TextAlign.Center,
                modifier = Modifier.fillMaxWidth(),
            )
            Spacer(Modifier.height(24.dp))
        }
    }
}

@Composable
private fun PointRow(text: String) {
    Row(Modifier.fillMaxWidth().padding(bottom = 10.dp), verticalAlignment = Alignment.Top) {
        Icon(Icons.Filled.Check, contentDescription = null, tint = palette.pine, modifier = Modifier.size(16.dp))
        Spacer(Modifier.width(10.dp))
        Text(text, style = MaterialTheme.typography.bodyMedium, color = palette.ink, modifier = Modifier.weight(1f))
    }
}

@Composable
fun SettingsScreen(
    state: DeviceState,
    onDisconnected: () -> Unit,
    onOpenService: () -> Unit,
    onOpenSmsConfig: () -> Unit,
    onOpenSecurity: () -> Unit,
    onOpenAbout: () -> Unit,
    onOpenAccount: () -> Unit,
) {
    var search by remember { mutableStateOf("") }
    data class Entry(val icon: androidx.compose.ui.graphics.vector.ImageVector, val title: String, val subtitle: String, val action: () -> Unit)
    val entries = listOf(
        Entry(Icons.Filled.Notifications, "Notifications & service", if (state.running) "Forwarding on · ${state.queued} waiting" else "Forwarding paused", onOpenService),
        Entry(Icons.Filled.Sms, "SMS Configuration", "${state.senders.count { it.active }} trusted sender${if (state.senders.count { it.active } == 1) "" else "s"}", onOpenSmsConfig),
        Entry(Icons.Filled.Shield, "Security & privacy", "What this phone stores and sends", onOpenSecurity),
        Entry(Icons.Filled.Info, "About SwipPay", "Version, independence and support", onOpenAbout),
        Entry(Icons.Filled.PhoneAndroid, "This phone", state.config.deviceName, onOpenAccount),
    )
    val query = search.trim().lowercase()
    val visible = if (query.isEmpty()) entries else entries.filter { "${it.title} ${it.subtitle}".lowercase().contains(query) }
    Column(Modifier.fillMaxSize().imePadding().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp)) {
        Spacer(Modifier.height(12.dp))
        Text("Settings", style = MaterialTheme.typography.headlineMedium, color = palette.ink)
        Spacer(Modifier.height(14.dp))
        OutlinedTextField(
            value = search,
            onValueChange = { search = it },
            placeholder = { Text("Find a setting") },
            leadingIcon = { Icon(Icons.Filled.Search, contentDescription = null, tint = palette.inkMute) },
            singleLine = true,
            modifier = Modifier.fillMaxWidth(),
            shape = RoundedCornerShape(14.dp),
        )
        Spacer(Modifier.height(20.dp))
        if (query.isEmpty()) {
            SwipPayCard(Modifier.fillMaxWidth(), onTap = onOpenAccount) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Box(
                        Modifier.size(46.dp).clip(RoundedCornerShape(14.dp)).background(palette.bronzeSoft),
                        contentAlignment = Alignment.Center,
                    ) { Icon(Icons.Filled.Storefront, contentDescription = null, tint = palette.bronze) }
                    Spacer(Modifier.width(14.dp))
                    Column(Modifier.weight(1f)) {
                        Text(state.config.deviceName, style = MaterialTheme.typography.titleMedium, color = palette.ink)
                        Text(
                            try { java.net.URI(state.config.serverUrl).host ?: state.config.serverUrl } catch (_: Exception) { state.config.serverUrl },
                            style = MaterialTheme.typography.bodySmall,
                            color = palette.inkSoft,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                        )
                    }
                    StatusPill(
                        label = if (state.permissionsReady) (if (state.running) "On" else "Paused") else "Off",
                        tone = if (state.permissionsReady) (if (state.running) "success" else "warn") else "error",
                        compact = true,
                    )
                }
            }
            Spacer(Modifier.height(24.dp))
            Text("Preferences", style = MaterialTheme.typography.labelMedium, color = palette.inkSoft)
            Spacer(Modifier.height(8.dp))
        }
        if (visible.isEmpty()) {
            EmptyState(Icons.Filled.SearchOff, "No setting found", "Try a different word, such as SMS, security or phone.")
        } else {
            SwipPayCard(Modifier.fillMaxWidth()) {
                Column {
                    visible.forEachIndexed { index, entry ->
                        if (index > 0) HorizontalDivider(color = palette.line, modifier = Modifier.padding(start = 50.dp))
                        SettingTile(entry.icon, entry.title, entry.subtitle, onTap = entry.action)
                    }
                }
            }
        }
        Spacer(Modifier.height(24.dp))
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun MoreScreen(
    state: DeviceState,
    onDisconnected: () -> Unit,
    onOpenSmsConfig: () -> Unit,
    onOpenSecurity: () -> Unit,
    onOpenAbout: () -> Unit,
    onOpenAccount: () -> Unit,
) {
    var showFilter by remember { mutableStateOf(false) }
    val host = try { java.net.URI(state.config.serverUrl).host ?: state.config.serverUrl } catch (_: Exception) { state.config.serverUrl }
    Column(Modifier.fillMaxSize().imePadding().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp)) {
        Spacer(Modifier.height(12.dp))
        Text("More", style = MaterialTheme.typography.headlineMedium, color = palette.ink)
        Spacer(Modifier.height(4.dp))
        Text("Your phone, your data, your account.", style = MaterialTheme.typography.bodySmall, color = palette.inkSoft)
        Spacer(Modifier.height(20.dp))
        SwipPayCard(Modifier.fillMaxWidth(), onTap = onOpenAccount) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                ProviderBadge("bkash", 38)
                Spacer(Modifier.width(10.dp))
                ProviderBadge("nagad", 38)
                Spacer(Modifier.weight(1f))
                StatusPill(
                    label = if (state.permissionsReady) (if (state.running) "Active" else "Paused") else "Attention",
                    tone = if (state.permissionsReady) (if (state.running) "success" else "warn") else "error",
                    compact = true,
                )
            }
            Spacer(Modifier.height(16.dp))
            Text(state.config.deviceName, style = MaterialTheme.typography.titleLarge, color = palette.ink)
            Spacer(Modifier.height(3.dp))
            Text("Paired to $host", style = MaterialTheme.typography.bodySmall, color = palette.inkSoft, maxLines = 1, overflow = TextOverflow.Ellipsis)
            Spacer(Modifier.height(14.dp))
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text("View device details", style = MaterialTheme.typography.labelLarge, color = palette.bronze)
                Icon(Icons.AutoMirrored.Filled.ArrowForward, contentDescription = null, tint = palette.bronze, modifier = Modifier.size(16.dp))
            }
        }
        Spacer(Modifier.height(26.dp))
        Text("Sending", style = MaterialTheme.typography.labelMedium, color = palette.inkSoft)
        Spacer(Modifier.height(8.dp))
        SwipPayCard(Modifier.fillMaxWidth()) {
            Column {
                SettingTile(Icons.Filled.Sms, "SMS Configuration", "Choose which payment message sources SwipPay monitors") { onOpenSmsConfig() }
                HorizontalDivider(color = palette.line, modifier = Modifier.padding(start = 50.dp))
                SettingTile(Icons.Filled.FilterAlt, "What SwipPay filters out", "OTP, PIN and unknown senders") { showFilter = true }
            }
        }
        Spacer(Modifier.height(24.dp))
        Text("App", style = MaterialTheme.typography.labelMedium, color = palette.inkSoft)
        Spacer(Modifier.height(8.dp))
        SwipPayCard(Modifier.fillMaxWidth()) {
            Column {
                SettingTile(Icons.Filled.Shield, "Security & privacy", "Stored data and local history") { onOpenSecurity() }
                HorizontalDivider(color = palette.line, modifier = Modifier.padding(start = 50.dp))
                SettingTile(Icons.Filled.Info, "About SwipPay", AppInfo.VERSION_LABEL) { onOpenAbout() }
            }
        }
        Spacer(Modifier.height(26.dp))
        TextButton(onClick = onOpenAccount, modifier = Modifier.fillMaxWidth()) {
            Icon(Icons.Filled.LinkOff, contentDescription = null, tint = palette.clay, modifier = Modifier.size(18.dp))
            Spacer(Modifier.width(8.dp))
            Text("Disconnect this phone", color = palette.clay)
        }
        Spacer(Modifier.height(10.dp))
        Text(
            "SwipPay is independent and not affiliated with bKash or Nagad. It never holds or moves money.",
            style = MaterialTheme.typography.bodySmall,
            color = palette.inkSoft,
            textAlign = TextAlign.Center,
            modifier = Modifier.fillMaxWidth(),
        )
        Spacer(Modifier.height(24.dp))
    }
    if (showFilter) {
        ModalBottomSheet(onDismissRequest = { showFilter = false }) {
            Column(Modifier.verticalScroll(rememberScrollState()).navigationBarsPadding().imePadding().padding(horizontal = 22.dp, vertical = 8.dp)) {
                Text("What stays on the phone", style = MaterialTheme.typography.headlineSmall, color = palette.ink)
                Spacer(Modifier.height(14.dp))
                FilterLine(Icons.Filled.Block, "OTP and PIN messages", "Dropped before upload. They are never sent.")
                FilterLine(Icons.Filled.PersonOff, "Unknown senders", "Any sender not on your allowlist is ignored.")
                FilterLine(Icons.AutoMirrored.Filled.Article, "Message text", "Only amount, TrxID, reference and sender are kept in local history.")
                Spacer(Modifier.height(8.dp))
                Text(
                    "The sender list is checked on this phone and again on the SwipPay server.",
                    style = MaterialTheme.typography.bodySmall,
                    color = palette.inkSoft,
                )
                Spacer(Modifier.height(20.dp))
            }
        }
    }
}

@Composable
private fun FilterLine(icon: androidx.compose.ui.graphics.vector.ImageVector, title: String, body: String) {
    Row(Modifier.fillMaxWidth().padding(bottom = 16.dp), verticalAlignment = Alignment.Top) {
        Icon(icon, contentDescription = null, tint = palette.bronze, modifier = Modifier.size(19.dp))
        Spacer(Modifier.width(10.dp))
        Column {
            Text(title, style = MaterialTheme.typography.titleSmall, color = palette.ink)
            Text(body, style = MaterialTheme.typography.bodySmall, color = palette.inkSoft)
        }
    }
}
