package bd.paylix.app.ui

import android.Manifest
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import bd.paylix.app.AllowedSender
import bd.paylix.app.ApiClient
import bd.paylix.app.ApiException
import bd.paylix.app.AppInfo
import bd.paylix.app.ConfigChange
import bd.paylix.app.DeviceState
import bd.paylix.app.ImportSummary
import bd.paylix.app.ProviderInfo
import bd.paylix.app.SenderCandidate
import bd.paylix.app.SenderInbox
import bd.paylix.app.providerLabel
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/**
 * SMS Configuration.
 *
 * The merchant chooses which payment message sources SwipPay should monitor. The
 * list is built from the addresses that actually wrote to this phone, and the
 * server is told about every change.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun SmsConfigScreen(state: DeviceState, onBack: () -> Unit, onOpenManage: () -> Unit) {
    val context = androidx.compose.ui.platform.LocalContext.current
    val scope = rememberCoroutineScope()
    var pickerOpen by remember { mutableStateOf(false) }
    var permissionAsked by remember { mutableStateOf(false) }

    LaunchedEffect(Unit) { state.loadServerState(includeHistory = false) }

    Scaffold(
        containerColor = palette.canvas,
        topBar = {
            TopBar(
                title = "SMS Configuration",
                onBack = onBack,
                actions = {
                    IconButton(onClick = onOpenManage) {
                        Icon(Icons.Filled.Tune, contentDescription = "Manage trusted senders", tint = palette.ink)
                    }
                },
            )
        },
        floatingActionButton = {
            FloatingActionButton(
                onClick = { pickerOpen = true },
                containerColor = palette.night,
                contentColor = palette.surface,
            ) {
                Icon(Icons.Filled.Add, contentDescription = "Add a trusted sender")
            }
        },
    ) { padding ->
        Box(Modifier.padding(padding).fillMaxSize()) {
            Column(Modifier.fillMaxSize()) {
                Column(
                    Modifier
                        .weight(1f)
                        .verticalScroll(rememberScrollState())
                        .padding(horizontal = 20.dp),
                ) {
                    Spacer(Modifier.height(8.dp))
                    Text(
                        "Choose which payment message sources SwipPay should monitor.",
                        style = MaterialTheme.typography.bodyMedium,
                        color = palette.inkSoft,
                    )
                    Spacer(Modifier.height(6.dp))
                    Text(
                        "A sender is trusted by its real address, never by what a message says. Once a sender is trusted, " +
                            "the messages it has already sent are read too, so their history appears on the dashboard.",
                        style = MaterialTheme.typography.bodySmall,
                        color = palette.inkMute,
                    )
                    Spacer(Modifier.height(20.dp))

                    if (state.sendersError != null) {
                        Text(
                            state.sendersError!!,
                            style = MaterialTheme.typography.bodySmall,
                            color = palette.clay,
                        )
                        Spacer(Modifier.height(12.dp))
                    }

                    val active = state.senders.filter { it.active }
                    when {
                        state.sendersBusy && state.senders.isEmpty() -> {
                            Box(Modifier.fillMaxWidth().padding(40.dp), contentAlignment = Alignment.Center) {
                                CircularProgressIndicator(color = palette.bronze)
                            }
                        }
                        active.isEmpty() -> EmptySenderState(onAdd = { pickerOpen = true })
                        else -> {
                            SectionHeading("Trusted senders", "${active.size}")
                            Spacer(Modifier.height(8.dp))
                            SwipPayCard(Modifier.fillMaxWidth()) {
                                active.forEachIndexed { index, sender ->
                                    if (index > 0) {
                                        HorizontalDivider(color = palette.line, modifier = Modifier.padding(start = 52.dp))
                                    }
                                    TrustedSenderRow(sender)
                                }
                            }
                            Spacer(Modifier.height(16.dp))
                            Notice(
                                Icons.Filled.Lock,
                                "Messages from these senders are read for the amount, the transaction ID and the payer number. The text is never shown here.",
                            )
                        }
                    }

                    if (state.senders.any { !it.active }) {
                        Spacer(Modifier.height(20.dp))
                        SectionHeading("Paused senders", null)
                        Spacer(Modifier.height(8.dp))
                        SwipPayCard(Modifier.fillMaxWidth()) {
                            state.senders.filter { !it.active }.forEach { sender ->
                                TrustedSenderRow(sender)
                            }
                        }
                    }

                    Spacer(Modifier.height(24.dp))
                    if (state.senders.isNotEmpty()) {
                        Text(
                            "Configuration version ${state.config.configVersion}",
                            style = MaterialTheme.typography.bodySmall,
                            color = palette.inkMute,
                        )
                    }
                    Spacer(Modifier.height(96.dp))
                }
            }
        }
    }

    if (pickerOpen) {
        SenderPickerSheet(
            state = state,
            permissionAsked = permissionAsked,
            onPermissionAsked = { permissionAsked = true },
            onClose = { pickerOpen = false },
        )
    }
}

@Composable
private fun EmptySenderState(onAdd: () -> Unit) {
    SwipPayCard(Modifier.fillMaxWidth()) {
        Column(Modifier.fillMaxWidth().padding(vertical = 12.dp), horizontalAlignment = Alignment.CenterHorizontally) {
            Box(
                Modifier.size(56.dp).clip(RoundedCornerShape(18.dp)).background(palette.bronzeSoft),
                contentAlignment = Alignment.Center,
            ) {
                Icon(Icons.Filled.Sms, contentDescription = null, tint = palette.bronze, modifier = Modifier.size(26.dp))
            }
            Spacer(Modifier.height(14.dp))
            Text("No sender is trusted yet", style = MaterialTheme.typography.titleMedium, color = palette.ink)
            Spacer(Modifier.height(6.dp))
            Text(
                "Tap the + button to see the senders that have written to this phone, then pick the payment senders to monitor.",
                style = MaterialTheme.typography.bodySmall,
                color = palette.inkSoft,
                modifier = Modifier.padding(horizontal = 8.dp),
            )
            Spacer(Modifier.height(16.dp))
            Button(
                onClick = onAdd,
                shape = RoundedCornerShape(12.dp),
                colors = ButtonDefaults.buttonColors(containerColor = palette.night, contentColor = palette.surface),
            ) { Text("Choose senders") }
        }
    }
}

@Composable
private fun TrustedSenderRow(sender: AllowedSender) {
    Row(Modifier.fillMaxWidth().padding(horizontal = 4.dp, vertical = 12.dp), verticalAlignment = Alignment.CenterVertically) {
        ProviderBadge(sender.provider, 40)
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(
                sender.senderId,
                style = MaterialTheme.typography.titleSmall,
                color = palette.ink,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Text(
                buildString {
                    append(sender.providerName)
                    if (sender.providerConfidence == "unconfirmed") append(" · provider not confirmed")
                },
                style = MaterialTheme.typography.bodySmall,
                color = palette.inkSoft,
            )
        }
        Spacer(Modifier.width(8.dp))
        StatusPill(
            label = if (sender.active) "Monitoring" else "Paused",
            tone = if (sender.active) "success" else "warn",
            compact = true,
        )
    }
}

/**
 * The sender picker. It reads the phone's own message inbox for the addresses
 * that wrote to it, and never loads the message text.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun SenderPickerSheet(
    state: DeviceState,
    permissionAsked: Boolean,
    onPermissionAsked: () -> Unit,
    onClose: () -> Unit,
) {
    val context = androidx.compose.ui.platform.LocalContext.current
    val activity = context.findMainActivity()
    val scope = rememberCoroutineScope()
    var candidates by remember { mutableStateOf<List<SenderCandidate>?>(null) }
    var selected by remember { mutableStateOf<Set<String>>(emptySet()) }
    // There is deliberately no default provider. An address the catalog cannot
    // name is the merchant's call: guessing bKash would trust a Nagad sender as
    // bKash, which then refuses every one of its messages.
    var manualProvider by remember { mutableStateOf<String?>(null) }
    var manualAddress by remember { mutableStateOf("") }
    // One choice per inbox row that no provider claims.
    var chosenProviders by remember { mutableStateOf<Map<String, String>>(emptyMap()) }
    var message by remember { mutableStateOf<String?>(null) }
    var inboxGranted by remember { mutableStateOf(SenderInbox.hasPermission(context)) }

    fun candidateFor(address: String): SenderCandidate? =
        candidates?.firstOrNull { it.address.equals(address, ignoreCase = true) }

    /**
     * The provider an address will be trusted under, or null when nothing can
     * decide it yet. An inbox row uses the provider the server's catalog names
     * for that address; failing that, the merchant's own choice for that row. A
     * hand-typed address uses the chips in the section below.
     */
    fun providerFor(address: String): String? {
        val candidate = candidateFor(address)
        return if (candidate != null) candidate.providerHint ?: chosenProviders[address] else manualProvider
    }

    val unresolved = selected.filter { providerFor(it) == null }

    fun submit() {
        val chosen = selected.mapNotNull { address ->
            val provider = providerFor(address)
            if (address.isBlank() || provider == null) null else provider to address
        }
        if (chosen.isEmpty()) {
            message = "Choose at least one sender."
            return
        }
        state.addSenders(chosen, source = if (inboxGranted) "app_inbox" else "app_manual") { ok ->
            if (ok) onClose()
        }
    }

    fun scan() {
        if (!inboxGranted) {
            val host = activity
            if (host == null) {
                message = "Could not ask Android for permission."
                return
            }
            host.requestPermissionsCompat(listOf(Manifest.permission.READ_SMS)) { result ->
                inboxGranted = result[Manifest.permission.READ_SMS] == true
                onPermissionAsked()
                if (inboxGranted) {
                    // Read the inbox straight away. Without this the list stayed
                    // empty after the permission was granted and only filled in the
                    // next time the sheet was opened, which reads as "no senders".
                    scan()
                } else {
                    message = "Without the inbox permission you can still add a sender by hand below."
                }
            }
            return
        }
        candidates = null
        scope.launch {
            val found = withContext(Dispatchers.IO) { SenderInbox.candidates(context, state.providers) }
            candidates = found
            if (found.isEmpty()) message = "No message was found in the inbox."
        }
    }

    LaunchedEffect(Unit) {
        if (inboxGranted) scan()
    }

    ModalBottomSheet(
        onDismissRequest = onClose,
        containerColor = palette.canvas,
    ) {
        // The sheet scrolls: the inbox list, the per-address provider choices and
        // the save button together can be taller than a phone, and a control that
        // cannot be reached is the same as one that is missing.
        Column(
            Modifier
                .fillMaxWidth()
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 20.dp)
                .padding(bottom = 24.dp),
        ) {
            Text("Choose payment senders", style = MaterialTheme.typography.headlineSmall, color = palette.ink)
            Spacer(Modifier.height(4.dp))
            Text(
                if (inboxGranted) {
                    "These are the addresses that have sent a message to this phone. Choosing one here reads the " +
                        "address only. The messages that sender has already sent are read afterwards, so their " +
                        "history reaches the dashboard."
                } else {
                    "SwipPay needs the inbox permission to list the addresses that wrote to this phone."
                },
                style = MaterialTheme.typography.bodySmall,
                color = palette.inkSoft,
            )
            Spacer(Modifier.height(16.dp))

            if (!inboxGranted) {
                Button(
                    onClick = { scan() },
                    modifier = Modifier.fillMaxWidth(),
                    shape = RoundedCornerShape(12.dp),
                    colors = ButtonDefaults.buttonColors(containerColor = palette.night, contentColor = palette.surface),
                ) { Text("Allow inbox access") }
                Spacer(Modifier.height(16.dp))
            }

            val list = candidates
            if (inboxGranted && list == null) {
                Box(Modifier.fillMaxWidth().padding(24.dp), contentAlignment = Alignment.Center) {
                    CircularProgressIndicator(color = palette.bronze)
                }
            } else if (list != null && list.isNotEmpty()) {
                LazyColumn(Modifier.fillMaxWidth().heightIn(max = 320.dp)) {
                    items(list, key = { it.address }) { candidate ->
                        val key = "${candidate.providerHint ?: "unknown"}:${candidate.address}"
                        val checked = selected.contains(candidate.address)
                        Row(
                            Modifier
                                .fillMaxWidth()
                                .clickable(interactionSource = remember { MutableInteractionSource() }, indication = null) {
                                    selected = if (checked) selected - candidate.address else selected + candidate.address
                                }
                                .padding(vertical = 6.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Checkbox(
                                checked = checked,
                                onCheckedChange = { now ->
                                    selected = if (now) selected + candidate.address else selected - candidate.address
                                },
                            )
                            Spacer(Modifier.width(8.dp))
                            Column(Modifier.weight(1f)) {
                                Text(
                                    candidate.address,
                                    style = MaterialTheme.typography.titleSmall,
                                    color = palette.ink,
                                    maxLines = 1,
                                    overflow = TextOverflow.Ellipsis,
                                )
                                Text(
                                    buildString {
                                        val known = candidate.providerHint
                                        val chosen = chosenProviders[candidate.address]
                                        when {
                                            known != null -> append(providerLabel(known))
                                            chosen != null -> append("${providerLabel(chosen)} · your choice")
                                            else -> append("Provider not recognised")
                                        }
                                        append(" · ${candidate.messageCount} message")
                                        if (candidate.messageCount != 1) append("s")
                                        append(" · ${formatInboxTime(candidate.lastReceivedAt)}")
                                        // Only while it is still unanswered: once the
                                        // merchant has picked a provider the line says so,
                                        // and asking again would read as if it were ignored.
                                        if (known == null && chosen == null) append(" · needs your provider choice")
                                    },
                                    style = MaterialTheme.typography.bodySmall,
                                    color = palette.inkSoft,
                                    maxLines = 2,
                                    overflow = TextOverflow.Ellipsis,
                                )
                            }
                        }
                    }
                }
                Spacer(Modifier.height(8.dp))
            }

            // A sender can always be added by hand, so the screen still works when
            // inbox access is refused.
            SectionHeading("Add a sender by hand", null)
            Spacer(Modifier.height(6.dp))
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                state.providers.filter { it.enabled }.forEach { provider ->
                    FilterChip(
                        selected = manualProvider == provider.provider,
                        onClick = { manualProvider = provider.provider },
                        label = { Text(provider.displayName) },
                    )
                }
            }
            Spacer(Modifier.height(8.dp))
            OutlinedTextField(
                value = manualAddress,
                onValueChange = { manualAddress = it.take(32) },
                label = { Text("Sender address, for example bKash") },
                singleLine = true,
                modifier = Modifier.fillMaxWidth(),
            )
            Spacer(Modifier.height(8.dp))
            TextButton(
                onClick = {
                    val address = manualAddress.trim()
                    if (address.length < 3) {
                        message = "Enter the sender address as it appears on the message."
                        return@TextButton
                    }
                    val provider = manualProvider
                    if (provider == null) {
                        message = "Choose which provider this address belongs to first."
                        return@TextButton
                    }
                    selected = selected + address
                    manualAddress = ""
                    message = "$address will be added as ${providerLabel(provider)}."
                },
            ) { Text("Add to the selection", color = palette.bronze) }

            message?.let {
                Spacer(Modifier.height(8.dp))
                Text(it, style = MaterialTheme.typography.bodySmall, color = palette.inkSoft)
            }

            // An address the catalog does not know has to be decided here, one row
            // at a time. The button below stays disabled until every one of them
            // has an answer, so nothing is ever trusted under a guessed provider.
            if (unresolved.isNotEmpty()) {
                Spacer(Modifier.height(12.dp))
                Text(
                    "Choose a provider for each of these addresses. SwipPay will not guess one.",
                    style = MaterialTheme.typography.bodySmall,
                    color = palette.clay,
                )
                Spacer(Modifier.height(6.dp))
                unresolved.forEach { address ->
                    Column(Modifier.fillMaxWidth().padding(bottom = 10.dp)) {
                        Text(
                            address,
                            style = MaterialTheme.typography.titleSmall,
                            color = palette.ink,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                        )
                        Spacer(Modifier.height(4.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            state.providers.filter { it.enabled }.forEach { provider ->
                                FilterChip(
                                    selected = chosenProviders[address] == provider.provider,
                                    onClick = { chosenProviders = chosenProviders + (address to provider.provider) },
                                    label = { Text(provider.displayName) },
                                )
                            }
                        }
                    }
                }
            }

            // A failed save has to be visible where it was made. The sheet only
            // closes on success, so without this the merchant sees the sheet stay
            // open and nothing else — which is what made a timed out write look
            // like a write that did nothing.
            state.sendersError?.let { error ->
                Spacer(Modifier.height(8.dp))
                Text(error, style = MaterialTheme.typography.bodySmall, color = palette.clay)
                TextButton(onClick = { submit() }, enabled = !state.sendersBusy) {
                    Text("Try again", color = palette.bronze)
                }
            }

            Spacer(Modifier.height(16.dp))
            Button(
                onClick = { submit() },
                enabled = !state.sendersBusy && selected.isNotEmpty() && unresolved.isEmpty(),
                modifier = Modifier.fillMaxWidth().height(52.dp),
                shape = RoundedCornerShape(14.dp),
                colors = ButtonDefaults.buttonColors(containerColor = palette.night, contentColor = palette.surface),
            ) {
                Text(if (state.sendersBusy) "Saving…" else "Set to Trusted List")
            }
            Spacer(Modifier.height(8.dp))
            Text(
                if (unresolved.isEmpty()) {
                    "The server validates every address before it becomes trusted."
                } else {
                    "Pick a provider for the addresses above, then the list can be saved."
                },
                style = MaterialTheme.typography.bodySmall,
                color = palette.inkMute,
            )
        }
    }
}

/** Trusted sender management: the metadata, the pause and the removal. */
@Composable
fun TrustedSendersScreen(state: DeviceState, onBack: () -> Unit, onAdd: () -> Unit) {
    LaunchedEffect(Unit) { state.loadServerState(includeHistory = true) }

    Scaffold(
        containerColor = palette.canvas,
        topBar = { TopBar("Trusted senders", onBack) },
        floatingActionButton = {
            FloatingActionButton(
                onClick = onAdd,
                containerColor = palette.night,
                contentColor = palette.surface,
            ) { Icon(Icons.Filled.Add, contentDescription = "Add a trusted sender") }
        },
    ) { padding ->
        LazyColumn(
            Modifier.padding(padding).fillMaxSize(),
            contentPadding = PaddingValues(horizontal = 20.dp, vertical = 12.dp),
        ) {
            item {
                Text(
                    "Every sender SwipPay is watching, with when it was added and when it last wrote.",
                    style = MaterialTheme.typography.bodySmall,
                    color = palette.inkSoft,
                )
                Spacer(Modifier.height(16.dp))
                state.sendersError?.let {
                    Text(it, style = MaterialTheme.typography.bodySmall, color = palette.clay)
                    Spacer(Modifier.height(12.dp))
                }
                ImportCard(state)
                Spacer(Modifier.height(12.dp))
            }
            if (state.senders.isEmpty()) {
                item {
                    EmptyState(
                        Icons.Filled.Sms,
                        "No trusted sender",
                        "Tap + to choose the payment senders SwipPay should monitor.",
                    )
                }
            } else {
                items(state.senders, key = { it.id }) { sender ->
                    SwipPayCard(Modifier.fillMaxWidth().padding(bottom = 12.dp)) {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            ProviderBadge(sender.provider, 42)
                            Spacer(Modifier.width(12.dp))
                            Column(Modifier.weight(1f)) {
                                Text(sender.senderId, style = MaterialTheme.typography.titleMedium, color = palette.ink)
                                Text(sender.providerName, style = MaterialTheme.typography.bodySmall, color = palette.inkSoft)
                            }
                            StatusPill(
                                label = if (sender.active) "Monitoring" else "Paused",
                                tone = if (sender.active) "success" else "warn",
                                compact = true,
                            )
                        }
                        Spacer(Modifier.height(12.dp))
                        MetaLine("Added", formatIsoDate(sender.createdAt))
                        MetaLine("Last detected message", formatIsoDate(sender.lastSeenAt))
                        MetaLine("Messages matched", sender.messageCount.toString())
                        MetaLine("Source", sourceLabel(sender.source))
                        MetaLine("Provider confidence", confidenceLabel(sender.providerConfidence))
                        Spacer(Modifier.height(10.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            OutlinedButton(
                                onClick = {
                                    state.setSenderStatus(sender.id, if (sender.active) "disabled" else "active")
                                },
                                enabled = !state.sendersBusy,
                                shape = RoundedCornerShape(12.dp),
                            ) {
                                Text(if (sender.active) "Pause monitoring" else "Resume monitoring", color = palette.ink)
                            }
                            TextButton(
                                onClick = { state.removeSender(sender.id) },
                                enabled = !state.sendersBusy,
                            ) { Text("Remove", color = palette.clay) }
                        }
                    }
                }
            }

            item {
                Spacer(Modifier.height(8.dp))
                SectionHeading("Configuration history", null)
                Spacer(Modifier.height(8.dp))
            }
            if (state.history.isEmpty()) {
                item {
                    Text(
                        "No configuration change has been recorded yet.",
                        style = MaterialTheme.typography.bodySmall,
                        color = palette.inkMute,
                    )
                }
            } else {
                items(state.history, key = { it.id }) { change ->
                    ConfigChangeRow(change)
                }
            }
            item { Spacer(Modifier.height(96.dp)) }
        }
    }
}

/**
 * What the inbox import is doing, and what it last did.
 *
 * A sender's messages that arrived before it was trusted live only on this
 * phone, so they are read once when the sender is trusted. This is where that
 * shows, and where it can be run again when it came up short.
 */
@Composable
private fun ImportCard(state: DeviceState) {
    val current = state.import
    SwipPayCard(Modifier.fillMaxWidth()) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            if (current?.running == true) {
                CircularProgressIndicator(
                    modifier = Modifier.size(18.dp),
                    color = palette.bronze,
                    strokeWidth = 2.dp,
                )
            } else {
                Icon(Icons.Filled.Refresh, contentDescription = null, tint = palette.inkSoft, modifier = Modifier.size(18.dp))
            }
            Spacer(Modifier.width(10.dp))
            Column(Modifier.weight(1f)) {
                Text("Earlier messages", style = MaterialTheme.typography.titleSmall, color = palette.ink)
                Text(
                    when {
                        current?.running == true -> "Reading this phone's inbox and queueing what it finds…"
                        current?.error != null -> current.error
                        current?.summary != null -> importSummaryLine(current.summary)
                        else -> "The messages a sender had already sent are read when you trust it, so its history is " +
                            "not empty on the dashboard."
                    },
                    style = MaterialTheme.typography.bodySmall,
                    color = if (current?.error != null) palette.clay else palette.inkSoft,
                )
            }
        }
        Spacer(Modifier.height(10.dp))
        Row(verticalAlignment = Alignment.CenterVertically) {
            OutlinedButton(
                onClick = { state.importNow() },
                enabled = !state.sendersBusy && current?.running != true && state.senders.any { it.active },
                shape = RoundedCornerShape(12.dp),
            ) { Text("Import again", color = palette.ink) }
            if (state.queued > 0) {
                Spacer(Modifier.width(12.dp))
                Text(
                    "${state.queued} waiting to upload",
                    style = MaterialTheme.typography.bodySmall,
                    color = palette.inkMute,
                )
            }
        }
    }
}

/** One line for what an import did, including the messages it left behind. */
private fun importSummaryLine(summary: ImportSummary): String {
    val queued = if (summary.queued == 1) "1 message" else "${summary.queued} messages"
    val senders = if (summary.senders == 1) "1 sender" else "${summary.senders} senders"
    val tail = if (summary.skipped > 0) {
        " ${summary.skipped} left in the inbox — a credential, or past the import's limit."
    } else {
        ""
    }
    return "Queued $queued from $senders.$tail"
}

@Composable
private fun ConfigChangeRow(change: ConfigChange) {
    Row(
        Modifier.fillMaxWidth().padding(vertical = 8.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        StatusDot(if (change.action.endsWith("removed") || change.action.endsWith("disabled")) palette.clay else palette.pine)
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(changeLabel(change.action), style = MaterialTheme.typography.titleSmall, color = palette.ink)
            Text(
                buildString {
                    if (change.senderId.isNotEmpty()) append(change.senderId)
                    if (change.provider.isNotEmpty()) {
                        if (isNotEmpty()) append(" · ")
                        append(providerLabel(change.provider))
                    }
                    if (isNotEmpty()) append(" · ")
                    append(if (change.actorType == "device") "from this phone" else "from the dashboard")
                },
                style = MaterialTheme.typography.bodySmall,
                color = palette.inkSoft,
            )
        }
        Text(formatIsoDate(change.createdAt), style = MaterialTheme.typography.bodySmall, color = palette.inkMute)
    }
}

@Composable
private fun MetaLine(label: String, value: String) {
    Row(Modifier.fillMaxWidth().padding(vertical = 3.dp)) {
        Text(label, style = MaterialTheme.typography.bodySmall, color = palette.inkMute, modifier = Modifier.weight(1f))
        Text(value, style = MaterialTheme.typography.bodySmall, color = palette.ink, fontWeight = FontWeight.Medium)
    }
}

/** A small inline notice with an icon. */
@Composable
fun Notice(icon: androidx.compose.ui.graphics.vector.ImageVector, text: String) {
    SwipPayCard(Modifier.fillMaxWidth(), color = palette.tint) {
        Row(verticalAlignment = Alignment.Top) {
            Icon(icon, contentDescription = null, tint = palette.inkSoft, modifier = Modifier.size(18.dp))
            Spacer(Modifier.width(10.dp))
            Text(text, style = MaterialTheme.typography.bodySmall, color = palette.inkSoft)
        }
    }
}

private fun sourceLabel(source: String): String = when (source) {
    "app_inbox" -> "Chosen from the inbox"
    "app_manual" -> "Added by hand"
    "server_admin" -> "Set by SwipPay administration"
    "migrated" -> "Carried over from the earlier website setting"
    else -> source
}

private fun confidenceLabel(confidence: String): String = when (confidence) {
    "catalog" -> "Known address for this provider"
    "confirmed" -> "Confirmed against a real message"
    else -> "Not confirmed yet"
}

private fun changeLabel(action: String): String = when (action) {
    "trusted_sender.added" -> "Sender added"
    "trusted_sender.updated" -> "Sender updated"
    "trusted_sender.removed" -> "Sender removed"
    "trusted_sender.enabled" -> "Sender resumed"
    "trusted_sender.disabled" -> "Sender paused"
    "trusted_sender.disabled_unlisted" -> "Unlisted senders paused"
    else -> action
}

private fun formatInboxTime(millis: Long): String {
    val calendar = java.util.Calendar.getInstance().apply { timeInMillis = millis }
    val now = java.util.Calendar.getInstance()
    val sameDay = calendar.get(java.util.Calendar.YEAR) == now.get(java.util.Calendar.YEAR) &&
        calendar.get(java.util.Calendar.DAY_OF_YEAR) == now.get(java.util.Calendar.DAY_OF_YEAR)
    val day = calendar.get(java.util.Calendar.DAY_OF_MONTH)
    val month = arrayOf("Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec")[calendar.get(java.util.Calendar.MONTH)]
    return if (sameDay) "today" else "$day $month"
}

/** A calendar date from an RFC3339 timestamp, or a plain note when absent. */
private fun formatIsoDate(value: String?): String {
    if (value.isNullOrEmpty()) return "Never"
    return try {
        val parser = java.text.SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss", java.util.Locale.US)
        parser.timeZone = java.util.TimeZone.getTimeZone("UTC")
        val date = parser.parse(value.take(19)) ?: return value
        val out = java.text.SimpleDateFormat("d MMM yyyy, HH:mm", java.util.Locale.US)
        out.format(date)
    } catch (_: Exception) {
        value
    }
}
