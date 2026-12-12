package bd.paylix.app.ui

import android.Manifest
import android.content.pm.PackageManager
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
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
import androidx.compose.material.icons.filled.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.core.content.ContextCompat
import bd.paylix.app.*
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.util.Calendar

@Composable
fun TopBar(title: String, onBack: (() -> Unit)? = null) {
    Row(
        Modifier.fillMaxWidth().padding(horizontal = 8.dp, vertical = 6.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        if (onBack != null) {
            IconButton(onClick = onBack) {
                Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = "Back", tint = palette.ink)
            }
        }
        Text(title, style = MaterialTheme.typography.titleLarge, color = palette.ink)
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
            PaylixMark(26, palette.ink)
            Spacer(Modifier.width(10.dp))
            Text("Paylix", style = MaterialTheme.typography.titleLarge, color = palette.ink)
        }
        Spacer(Modifier.height(36.dp))
        Text(
            "Your store confirms\na payment in seconds.",
            style = MaterialTheme.typography.displayMedium,
            color = palette.ink,
        )
        Spacer(Modifier.height(12.dp))
        Text(
            "Paylix reads allowed bKash and Nagad SMS on this phone and shows the result in your dashboard. It never holds or moves money.",
            style = MaterialTheme.typography.bodyLarge,
            color = palette.inkSoft,
        )
        Spacer(Modifier.height(22.dp))
        PaylixCard(Modifier.fillMaxWidth()) {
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
            "Paylix is independent and not affiliated with bKash or Nagad. It never holds or moves money.",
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
    var serverUrl by remember { mutableStateOf(ApiConfig.DEFAULT_URL) }
    var showServer by remember { mutableStateOf(false) }

    fun serverAllowed(value: String): Boolean {
        val uri = android.net.Uri.parse(value) ?: return false
        if (uri.scheme == "https" && !uri.host.isNullOrEmpty()) return true
        return uri.scheme == "http" && (uri.host == "10.0.2.2" || uri.host == "localhost" || uri.host == "127.0.0.1")
    }

    Column(Modifier.fillMaxSize()) {
        TopBar("Pair this phone", onBack)
        Column(
            Modifier.weight(1f).verticalScroll(rememberScrollState()).padding(horizontal = 22.dp),
        ) {
            Text("Connect this phone\nto your store.", style = MaterialTheme.typography.displayMedium, color = palette.ink)
            Spacer(Modifier.height(12.dp))
            Text(
                "Type the one-time code from your Paylix dashboard. It expires after five minutes.",
                style = MaterialTheme.typography.bodyMedium,
                color = palette.inkSoft,
            )
            Spacer(Modifier.height(22.dp))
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
            TextButton(onClick = { showServer = !showServer }) {
                Text(if (showServer) "Hide server URL" else "Server URL", color = palette.bronze)
            }
            if (showServer) {
                OutlinedTextField(
                    value = serverUrl,
                    onValueChange = { serverUrl = it },
                    placeholder = { Text("https://…") },
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth(),
                    shape = RoundedCornerShape(12.dp),
                )
                Spacer(Modifier.height(6.dp))
                Text("Default is your Paylix site address. It must use HTTPS.", style = MaterialTheme.typography.bodySmall, color = palette.inkSoft)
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
        Box(Modifier.padding(horizontal = 22.dp, vertical = 16.dp)) {
            Button(
                onClick = {
                    val trimmedCode = code.trim()
                    val trimmedName = name.trim()
                    when {
                        !Regex("^\\d{8}$").matches(trimmedCode) -> error = "Enter the 8-digit pairing code."
                        trimmedName.isEmpty() || trimmedName.length > 60 -> error = "Use a phone name between 1 and 60 characters."
                        !serverAllowed(serverUrl.trim()) -> error = "The Paylix server must use HTTPS."
                        else -> {
                            busy = true
                            error = null
                            notice = null
                            scope.launch {
                                try {
                                    val result = withContext(Dispatchers.IO) {
                                        ApiClient.pair(serverUrl.trim(), trimmedCode, trimmedName)
                                    }
                                    val preview = DeviceConfig(
                                        serverUrl = serverUrl.trim().trimEnd('/'),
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
                PaylixMark(34, palette.ink)
            }
            Spacer(Modifier.height(18.dp))
            PaylixCard(Modifier.fillMaxWidth(), color = if (ready && state.running) palette.night else palette.surface) {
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
                Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                    OutlinedButton(
                        onClick = onOpenService,
                        shape = RoundedCornerShape(12.dp),
                    ) { Text("Service", color = fg) }
                    Button(
                        onClick = { state.toggleForwarding() },
                        enabled = !state.busy,
                        shape = RoundedCornerShape(12.dp),
                        colors = ButtonDefaults.buttonColors(containerColor = palette.bronze, contentColor = palette.surface),
                    ) { Text(if (state.running) "Pause" else "Resume") }
                    Button(
                        onClick = { state.retryNow() },
                        enabled = state.running && !state.busy,
                        shape = RoundedCornerShape(12.dp),
                        colors = ButtonDefaults.buttonColors(containerColor = palette.tint, contentColor = palette.ink),
                    ) { Text("Retry now") }
                }
            }
            Spacer(Modifier.height(16.dp))
            Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                StatCard(Modifier.weight(1f), "Today", state.todayMessages.size.toString(), palette.bronzeSoft, palette.bronze)
                StatCard(Modifier.weight(1f), "Forwarded", state.forwardedCount.toString(), palette.pineSoft, palette.pine)
                StatCard(Modifier.weight(1f), "Queued", state.queued.toString(), palette.tint, palette.inkSoft)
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
                PaylixCard(Modifier.fillMaxWidth()) {
                    state.recent.forEachIndexed { index, msg ->
                        if (index > 0) HorizontalDivider(color = palette.line, modifier = Modifier.padding(start = 68.dp))
                        MessageTile(msg) { onOpenMessage(msg) }
                    }
                }
            }
            item {
                Spacer(Modifier.height(20.dp))
                PaylixCard(Modifier.fillMaxWidth(), color = palette.tint) {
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

@Composable
private fun StatCard(modifier: Modifier, label: String, value: String, bg: androidx.compose.ui.graphics.Color, fg: androidx.compose.ui.graphics.Color) {
    Column(
        modifier.clip(RoundedCornerShape(16.dp)).background(bg).padding(14.dp),
    ) {
        Text(label, style = MaterialTheme.typography.labelMedium, color = fg)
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
    Column(Modifier.fillMaxSize().padding(horizontal = 20.dp)) {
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
            PaylixCard(Modifier.fillMaxWidth()) {
                Column {
                    visible.forEachIndexed { index, msg ->
                        if (index > 0) HorizontalDivider(color = palette.line, modifier = Modifier.padding(start = 68.dp))
                        MessageTile(msg) { onOpenMessage(msg) }
                    }
                }
            }
        }
    }
}

@Composable
fun MessageDetailScreen(message: PaymentMessage, state: DeviceState, onBack: () -> Unit) {
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState())) {
        TopBar("Payment message", onBack)
        Column(Modifier.padding(horizontal = 20.dp)) {
            PaylixCard(Modifier.fillMaxWidth()) {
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
                    style = MaterialTheme.typography.displayMedium,
                    color = palette.ink,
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
        Text(label, style = MaterialTheme.typography.bodySmall, color = palette.inkSoft, modifier = Modifier.width(110.dp))
        Text(value, style = MaterialTheme.typography.bodyMedium, color = palette.ink, modifier = Modifier.weight(1f))
    }
}

@Composable
fun ServiceScreen(state: DeviceState, onBack: () -> Unit) {
    val ready = state.permissionsReady
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState())) {
        TopBar("Notifications & service", onBack)
        Column(Modifier.padding(horizontal = 20.dp, vertical = 4.dp)) {
            PaylixCard(Modifier.fillMaxWidth()) {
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
            PaylixCard(Modifier.fillMaxWidth()) {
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
            StepRow("4", "Paylix signs the upload and retries while offline.")
            Spacer(Modifier.height(18.dp))
            PaylixCard(Modifier.fillMaxWidth(), color = palette.tint) {
                Row(verticalAlignment = Alignment.Top) {
                    Icon(Icons.Filled.Visibility, contentDescription = null, tint = palette.inkSoft, modifier = Modifier.size(18.dp))
                    Spacer(Modifier.width(10.dp))
                    Text(
                        "The foreground service is always visible in the notification shade. Paylix has no hidden mode. Pausing stops forwarding but keeps the phone paired.",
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

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun SmsConfigScreen(config: DeviceConfig, onBack: () -> Unit, onSaved: (DeviceConfig) -> Unit) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var senders by remember { mutableStateOf<List<AllowedSender>>(emptyList()) }
    var selected by remember { mutableStateOf(config.senderIds.toSet()) }
    var loading by remember { mutableStateOf(true) }
    var busy by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }

    fun load() {
        loading = true
        error = null
        scope.launch {
            try {
                val result = withContext(Dispatchers.IO) { ApiClient.senders(config) }
                senders = result
                val keys = result.map { it.key }.toSet()
                selected = selected.intersect(keys)
            } catch (e: ApiException) {
                error = e.message
            } catch (_: Exception) {
                error = "Could not load the sender list."
            } finally {
                loading = false
            }
        }
    }

    LaunchedEffect(Unit) { load() }

    Column(Modifier.fillMaxSize()) {
        TopBar("SMS configuration", onBack)
        Column(Modifier.weight(1f).verticalScroll(rememberScrollState()).padding(horizontal = 20.dp)) {
            Text("Allowed senders", style = MaterialTheme.typography.headlineMedium, color = palette.ink)
            Spacer(Modifier.height(4.dp))
            Text("Add or remove senders in your Paylix dashboard, then refresh here.", style = MaterialTheme.typography.bodySmall, color = palette.inkSoft)
            Spacer(Modifier.height(14.dp))
            if (loading) {
                Box(Modifier.fillMaxWidth().padding(32.dp), contentAlignment = Alignment.Center) { CircularProgressIndicator(color = palette.bronze) }
            } else if (senders.isEmpty()) {
                PaylixCard(Modifier.fillMaxWidth()) {
                    Text("No sender is allowed in your Paylix account yet. Add one on the dashboard, then refresh.", style = MaterialTheme.typography.bodyMedium, color = palette.inkSoft)
                }
            } else {
                PaylixCard(Modifier.fillMaxWidth()) {
                    Column {
                        senders.forEachIndexed { index, sender ->
                            if (index > 0) HorizontalDivider(color = palette.line, modifier = Modifier.padding(start = 52.dp))
                            Row(
                                Modifier.fillMaxWidth().clickable {
                                    selected = if (selected.contains(sender.key)) selected - sender.key else selected + sender.key
                                }.padding(horizontal = 8.dp, vertical = 10.dp),
                                verticalAlignment = Alignment.CenterVertically,
                            ) {
                                Checkbox(
                                    checked = selected.contains(sender.key),
                                    onCheckedChange = { checked ->
                                        selected = if (checked) selected + sender.key else selected - sender.key
                                    },
                                )
                                Spacer(Modifier.width(8.dp))
                                Column {
                                    Text(sender.senderId, style = MaterialTheme.typography.titleMedium, color = palette.ink)
                                    Text(sender.providerName, style = MaterialTheme.typography.bodySmall, color = palette.inkSoft)
                                }
                            }
                        }
                    }
                }
            }
            if (error != null) {
                Spacer(Modifier.height(12.dp))
                Text(error!!, color = palette.clay, style = MaterialTheme.typography.bodyMedium)
            }
            Spacer(Modifier.height(12.dp))
            OutlinedButton(onClick = { load() }, modifier = Modifier.fillMaxWidth(), shape = RoundedCornerShape(12.dp)) {
                Text("Refresh sender list", color = palette.ink)
            }
        }
        Box(Modifier.padding(horizontal = 20.dp, vertical = 12.dp)) {
            Button(
                onClick = {
                    busy = true
                    scope.launch {
                        val updated = config.copyWith(senderIds = selected.toList())
                        val ok1 = withContext(Dispatchers.IO) { DeviceStore.save(context, updated) }
                        val ok2 = withContext(Dispatchers.IO) {
                            LocalStore.setSenders(context, updated.senderIds)
                        }
                        busy = false
                        if (ok1 && ok2) onSaved(updated) else error = "Could not save the sender list."
                    }
                },
                enabled = !busy && !loading,
                modifier = Modifier.fillMaxWidth().height(52.dp),
                shape = RoundedCornerShape(14.dp),
                colors = ButtonDefaults.buttonColors(containerColor = palette.night, contentColor = palette.surface),
            ) { Text(if (busy) "Saving…" else "Save on this phone") }
        }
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
            PaylixCard(Modifier.fillMaxWidth()) {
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
            PaylixCard(Modifier.fillMaxWidth()) {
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
                "The device secret is stored in the Android Keystore and signs each upload. It is never shown here. Revoke this phone from your Paylix dashboard to stop its requests immediately.",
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
            text = { Text("The secret and queue on this phone will be deleted. Your Paylix account history stays on the server.") },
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
        Text(value, style = MaterialTheme.typography.bodyMedium.copy(fontWeight = FontWeight.Medium), color = palette.ink)
    }
}

@Composable
fun SecurityScreen(state: DeviceState, onBack: () -> Unit) {
    val scope = rememberCoroutineScope()
    var clearing by remember { mutableStateOf(false) }
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState())) {
        TopBar("Security & privacy", onBack)
        Column(Modifier.padding(horizontal = 20.dp)) {
            Text("Stored on this phone", style = MaterialTheme.typography.labelMedium, color = palette.inkSoft)
            Spacer(Modifier.height(8.dp))
            PaylixCard(Modifier.fillMaxWidth()) {
                Text(
                    "Your device secret, the encrypted queue and payment history stay on this phone. The secret is encrypted with the Android Keystore.",
                    style = MaterialTheme.typography.bodyMedium,
                    color = palette.inkSoft,
                )
            }
            Spacer(Modifier.height(24.dp))
            Text("What leaves the phone", style = MaterialTheme.typography.labelMedium, color = palette.inkSoft)
            Spacer(Modifier.height(8.dp))
            PaylixCard(Modifier.fillMaxWidth()) {
                Text(
                    "Only a payment message from an allowed sender is signed and sent, with the device ID. Paylix does not send your contacts, location, other SMS or app usage.",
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
            PaylixCard(Modifier.fillMaxWidth()) {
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
                    modifier = Modifier.fillMaxWidth().height(46.dp),
                    shape = RoundedCornerShape(12.dp),
                ) { Text(if (clearing) "Clearing…" else "Clear payment history", color = palette.ink) }
            }
            Spacer(Modifier.height(20.dp))
            Row(verticalAlignment = Alignment.Top) {
                Icon(Icons.Filled.Info, contentDescription = null, tint = palette.inkMute, modifier = Modifier.size(16.dp))
                Spacer(Modifier.width(8.dp))
                Text(
                    "Unpairing this phone deletes the secret and the queue. Your Paylix account history stays on the server.",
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
        TopBar("About Paylix", onBack)
        Column(Modifier.padding(horizontal = 20.dp)) {
            Column(Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
                PaylixMark(64, palette.ink)
                Spacer(Modifier.height(14.dp))
                Text("Paylix", style = MaterialTheme.typography.displayMedium, color = palette.ink)
                Spacer(Modifier.height(4.dp))
                Text("Version 0.1.0 · Early development", style = MaterialTheme.typography.bodySmall, color = palette.inkSoft)
            }
            Spacer(Modifier.height(28.dp))
            Text(
                "Payment verification for sellers in Bangladesh. Paylix reads payment SMS from senders you choose, so your store can confirm an order without you checking your phone.",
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
            PaylixCard(Modifier.fillMaxWidth(), color = palette.tint) {
                Text("Independence", style = MaterialTheme.typography.titleSmall, color = palette.ink)
                Spacer(Modifier.height(6.dp))
                Text(
                    "Paylix is independent and not affiliated with bKash or Nagad. It never holds or moves money, and a forwarded SMS is not proof of settlement by itself.",
                    style = MaterialTheme.typography.bodySmall,
                    color = palette.inkSoft,
                )
            }
            Spacer(Modifier.height(20.dp))
            Text(
                "Support and account details are on your Paylix dashboard. Revoking this phone there stops its uploads immediately.",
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
        Entry(Icons.Filled.Sms, "SMS configuration", "${state.config.senderIds.size} allowed sender${if (state.config.senderIds.size == 1) "" else "s"}", onOpenSmsConfig),
        Entry(Icons.Filled.Shield, "Security & privacy", "What this phone stores and sends", onOpenSecurity),
        Entry(Icons.Filled.Info, "About Paylix", "Version, independence and support", onOpenAbout),
        Entry(Icons.Filled.PhoneAndroid, "This phone", state.config.deviceName, onOpenAccount),
    )
    val query = search.trim().lowercase()
    val visible = if (query.isEmpty()) entries else entries.filter { "${it.title} ${it.subtitle}".lowercase().contains(query) }
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp)) {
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
            PaylixCard(Modifier.fillMaxWidth(), onTap = onOpenAccount) {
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
            PaylixCard(Modifier.fillMaxWidth()) {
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
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp)) {
        Spacer(Modifier.height(12.dp))
        Text("More", style = MaterialTheme.typography.headlineMedium, color = palette.ink)
        Spacer(Modifier.height(4.dp))
        Text("Your phone, your data, your account.", style = MaterialTheme.typography.bodySmall, color = palette.inkSoft)
        Spacer(Modifier.height(20.dp))
        PaylixCard(Modifier.fillMaxWidth(), onTap = onOpenAccount) {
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
            Text("Paired to $host", style = MaterialTheme.typography.bodySmall, color = palette.inkSoft, maxLines = 1)
            Spacer(Modifier.height(14.dp))
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text("View device details", style = MaterialTheme.typography.labelLarge, color = palette.bronze)
                Icon(Icons.Filled.ArrowForward, contentDescription = null, tint = palette.bronze, modifier = Modifier.size(16.dp))
            }
        }
        Spacer(Modifier.height(26.dp))
        Text("Sending", style = MaterialTheme.typography.labelMedium, color = palette.inkSoft)
        Spacer(Modifier.height(8.dp))
        PaylixCard(Modifier.fillMaxWidth()) {
            Column {
                SettingTile(Icons.Filled.Sms, "SMS configuration", "Choose the senders this phone may read") { onOpenSmsConfig() }
                HorizontalDivider(color = palette.line, modifier = Modifier.padding(start = 50.dp))
                SettingTile(Icons.Filled.FilterAlt, "What Paylix filters out", "OTP, PIN and unknown senders") { showFilter = true }
            }
        }
        Spacer(Modifier.height(24.dp))
        Text("App", style = MaterialTheme.typography.labelMedium, color = palette.inkSoft)
        Spacer(Modifier.height(8.dp))
        PaylixCard(Modifier.fillMaxWidth()) {
            Column {
                SettingTile(Icons.Filled.Shield, "Security & privacy", "Stored data and local history") { onOpenSecurity() }
                HorizontalDivider(color = palette.line, modifier = Modifier.padding(start = 50.dp))
                SettingTile(Icons.Filled.Info, "About Paylix", "Version 0.1.0 · Early development") { onOpenAbout() }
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
            "Paylix is independent and not affiliated with bKash or Nagad. It never holds or moves money.",
            style = MaterialTheme.typography.bodySmall,
            color = palette.inkSoft,
            textAlign = TextAlign.Center,
            modifier = Modifier.fillMaxWidth(),
        )
        Spacer(Modifier.height(24.dp))
    }
    if (showFilter) {
        ModalBottomSheet(onDismissRequest = { showFilter = false }) {
            Column(Modifier.padding(horizontal = 22.dp, vertical = 8.dp)) {
                Text("What stays on the phone", style = MaterialTheme.typography.headlineSmall, color = palette.ink)
                Spacer(Modifier.height(14.dp))
                FilterLine(Icons.Filled.Block, "OTP and PIN messages", "Dropped before upload. They are never sent.")
                FilterLine(Icons.Filled.PersonOff, "Unknown senders", "Any sender not on your allowlist is ignored.")
                FilterLine(Icons.Filled.Article, "Message text", "Only amount, TrxID, reference and sender are kept in local history.")
                Spacer(Modifier.height(8.dp))
                Text(
                    "The sender list is checked on this phone and again on the Paylix server.",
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
