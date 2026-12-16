package bd.swippay.app.ui

import android.Manifest
import android.content.Context
import android.content.ContextWrapper
import android.content.pm.PackageManager
import android.os.Build
import android.os.Bundle
import androidx.fragment.app.FragmentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.*
import androidx.compose.material3.*
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.scale
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.ui.draw.blur
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.clickable
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.unit.dp
import androidx.core.app.ActivityCompat
import androidx.core.content.ContextCompat
import bd.swippay.app.DeviceConfig
import bd.swippay.app.DeviceState
import bd.swippay.app.DeviceStore
import bd.swippay.app.PermissionState
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext


fun Context.findMainActivity(): MainActivity? {
    var current: Context? = this
    while (current is ContextWrapper) {
        if (current is MainActivity) return current
        current = current.baseContext
    }
    return null
}

class MainActivity : FragmentActivity() {
    private var permissionCallback: ((Map<String, Boolean>) -> Unit)? = null

    
    fun requestPermissionsCompat(permissions: List<String>, onResult: (Map<String, Boolean>) -> Unit) {
        if (permissions.isEmpty()) {
            onResult(emptyMap())
            return
        }
        permissionCallback = onResult
        ActivityCompat.requestPermissions(this, permissions.toTypedArray(), PERMISSIONS_REQUEST_CODE)
    }

    override fun onRequestPermissionsResult(
        requestCode: Int,
        permissions: Array<out String>,
        grantResults: IntArray,
    ) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults)
        if (requestCode != PERMISSIONS_REQUEST_CODE) return
        val callback = permissionCallback ?: return
        permissionCallback = null
        val result = HashMap<String, Boolean>(permissions.size)
        for (index in permissions.indices) {
            result[permissions[index]] = grantResults.getOrNull(index) == PackageManager.PERMISSION_GRANTED
        }
        callback(result)
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        setContent {
            SwipPayTheme {
                SwipPayAppRoot()
            }
        }
    }

    private companion object {
        const val PERMISSIONS_REQUEST_CODE = 0x5041
    }
}

@Composable
private fun SwipPayAppRoot() {
    val context = androidx.compose.ui.platform.LocalContext.current
    val activity = context.findMainActivity()
    val scope = rememberCoroutineScope()

    var config by remember { mutableStateOf<DeviceConfig?>(null) }
    var loaded by remember { mutableStateOf(false) }
    var loadFailed by remember { mutableStateOf(false) }
    var state by remember { mutableStateOf<DeviceState?>(null) }
    var detailMessage by remember { mutableStateOf<PaymentMessage?>(null) }
    var showService by remember { mutableStateOf(false) }
    var showSmsConfig by remember { mutableStateOf(false) }
    var showTrustedSenders by remember { mutableStateOf(false) }
    var showSecurity by remember { mutableStateOf(false) }
    var showAbout by remember { mutableStateOf(false) }
    var showAccount by remember { mutableStateOf(false) }
    var permissionsState by remember { mutableStateOf<PermissionState?>(null) }
    var permBusy by remember { mutableStateOf(false) }
    var permError by remember { mutableStateOf<String?>(null) }
    var unlocked by remember { mutableStateOf(false) }
    var setupAnswered by remember { mutableStateOf(false) }
    var hasPin by remember { mutableStateOf(false) }
    var biometricEnabled by remember { mutableStateOf(false) }
    var preferPin by remember { mutableStateOf(false) }
    val biometricReady = remember { biometricAvailable(context) }

    fun readPermissions(): PermissionState {
        val sms = ContextCompat.checkSelfPermission(context, Manifest.permission.RECEIVE_SMS) == PackageManager.PERMISSION_GRANTED
        val notifications = Build.VERSION.SDK_INT < 33 ||
            ContextCompat.checkSelfPermission(context, Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED
        val inbox = ContextCompat.checkSelfPermission(context, Manifest.permission.READ_SMS) == PackageManager.PERMISSION_GRANTED
        return PermissionState(sms = sms, notifications = notifications, inbox = inbox)
    }

    fun refreshPermissions() {
        scope.launch {
            try {
                val value = withContext(Dispatchers.IO) { readPermissions() }
                permissionsState = value
                permError = null
            } catch (_: Exception) {
                permError = "Could not read the Android permission state."
            }
        }
    }

    fun requestPermissions() {
        val list = mutableListOf(Manifest.permission.RECEIVE_SMS)
        if (Build.VERSION.SDK_INT >= 33) list.add(Manifest.permission.POST_NOTIFICATIONS)
        val missing = list.filter {
            ContextCompat.checkSelfPermission(context, it) != PackageManager.PERMISSION_GRANTED
        }
        if (missing.isEmpty()) {
            refreshPermissions()
            return
        }
        permBusy = true
        permError = null
        val host = activity
        if (host == null) {
            permBusy = false
            permError = "Could not ask Android for permission."
            return
        }
        host.requestPermissionsCompat(missing) {
            permBusy = false
            refreshPermissions()
        }
    }

    LaunchedEffect(Unit) {
        try {
            val loadedConfig = withContext(Dispatchers.IO) { DeviceStore.load(context) }
            config = loadedConfig
            if (loadedConfig != null) {
                val deviceState = DeviceState(loadedConfig, context.applicationContext)
                state = deviceState
                deviceState.start()
            }
        } catch (_: Exception) {
            loadFailed = true
        } finally {
            loaded = true
            hasPin = withContext(Dispatchers.IO) { bd.swippay.app.PinStore.hasPin(context) }
            biometricEnabled = withContext(Dispatchers.IO) { bd.swippay.app.PinStore.biometricEnabled(context) }
            setupAnswered = withContext(Dispatchers.IO) { bd.swippay.app.PinStore.setupAnswered(context) }
            refreshPermissions()
        }
    }

    DisposableEffect(Unit) {
        onDispose { state?.stop() }
    }

    Surface(
        modifier = Modifier.fillMaxSize().windowInsetsPadding(WindowInsets.systemBars).windowInsetsPadding(WindowInsets.displayCutout),
        color = palette.canvas,
    ) {
        when {
            loaded && config != null && !setupAnswered -> {
                if (biometricReady && !preferPin) {
                    BiometricSetupScreen(
                        onUsePin = { preferPin = true },
                        onFinished = { enabled ->
                            if (enabled) {
                                biometricEnabled = true
                                unlocked = true
                            }
                            setupAnswered = true
                        },
                    )
                } else {
                    PinSetupScreen(
                        heading = "Lock SwipPay with a PIN",
                        allowSkip = true,
                        onFinished = { saved ->
                            if (saved) {
                                hasPin = true
                                unlocked = true
                            } else {
                                scope.launch(Dispatchers.IO) { bd.swippay.app.PinStore.markSetupAnswered(context) }
                            }
                            setupAnswered = true
                        },
                    )
                }
            }
            loaded && config != null && !unlocked && (hasPin || biometricEnabled) -> {
                LockScreen(
                    hasPin = hasPin,
                    biometricEnabled = biometricEnabled,
                    onUnlocked = { unlocked = true },
                )
            }
            !loaded -> {
                Splash()
            }
            loadFailed -> {
                Column(
                    Modifier.fillMaxSize().padding(24.dp),
                    horizontalAlignment = Alignment.CenterHorizontally,
                    verticalArrangement = Arrangement.Center,
                ) {
                    Text("Could not open the saved device configuration.", style = MaterialTheme.typography.bodyLarge, color = palette.ink)
                    Spacer(Modifier.height(20.dp))
                    Button(onClick = {
                        scope.launch {
                            loadFailed = false
                            loaded = false
                            val loadedConfig = withContext(Dispatchers.IO) { DeviceStore.load(context) }
                            config = loadedConfig
                            if (loadedConfig != null) {
                                val deviceState = DeviceState(loadedConfig, context.applicationContext)
                                state = deviceState
                                deviceState.start()
                            }
                            loaded = true
                        }
                    }) { Text("Try again") }
                }
            }
            config == null -> {
                
                var pairing by remember { mutableStateOf(false) }
                if (pairing) {
                    PairingScreen(
                        onBack = { pairing = false },
                        onPaired = { paired ->
                            config = paired
                            val deviceState = DeviceState(paired, context.applicationContext)
                            state = deviceState
                            deviceState.start()
                            try {
                                bd.swippay.app.SmsForegroundService.start(context)
                            } catch (_: RuntimeException) {
                            }
                        },
                    )
                } else {
                    OnboardingScreen(
                        onRequestPermissions = { requestPermissions() },
                        onPair = { pairing = true },
                        permissions = permissionsState,
                        error = permError,
                        busy = permBusy,
                    )
                }
            }
            else -> {
                val currentState = state
                val currentConfig = config!!
                if (currentState == null) {
                    Splash()
                } else {
                    when {
                        detailMessage != null -> {
                            MessageDetailScreen(
                                message = detailMessage!!,
                                state = currentState,
                                onBack = { detailMessage = null },
                            )
                        }
                        showService -> ServiceScreen(currentState) { showService = false }
                        showSmsConfig -> SmsConfigScreen(
                            state = currentState,
                            onBack = {
                                showSmsConfig = false
                                
                                
                                scope.launch(Dispatchers.IO) { DeviceStore.save(context, currentState.config) }
                            },
                            onOpenManage = { showTrustedSenders = true },
                        )
                        showTrustedSenders -> TrustedSendersScreen(
                            state = currentState,
                            onBack = { showTrustedSenders = false },
                            onAdd = {
                                showTrustedSenders = false
                                showSmsConfig = true
                            },
                        )
                        showSecurity -> SecurityScreen(currentState) { showSecurity = false }
                        showAbout -> AboutScreen { showAbout = false }
                        showAccount -> AccountScreen(
                            state = currentState,
                            onDisconnected = {
                                state?.stop()
                                config = null
                                state = null
                                showAccount = false
                                refreshPermissions()
                            },
                            onBack = { showAccount = false },
                        )
                        else -> {
                            AppShell(
                                state = currentState,
                                onOpenMessage = { detailMessage = it },
                                onOpenService = { showService = true },
                                onOpenSmsConfig = { showSmsConfig = true },
                                onOpenSecurity = { showSecurity = true },
                                onOpenAbout = { showAbout = true },
                                onOpenAccount = { showAccount = true },
                                onDisconnected = {
                                    currentState.stop()
                                    config = null
                                    state = null
                                    refreshPermissions()
                                },
                            )
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun Splash() {
    Column(
        Modifier.fillMaxSize().background(palette.canvas),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center,
    ) {
        SwipPayMark(58)
        Spacer(Modifier.height(16.dp))
        Text("SwipPay", style = MaterialTheme.typography.displayMedium, color = palette.ink)
        Spacer(Modifier.height(10.dp))
        Text("Payment verification, quietly done.", style = MaterialTheme.typography.bodySmall, color = palette.inkSoft)
        Spacer(Modifier.height(28.dp))
        CircularProgressIndicator(color = palette.bronze, modifier = Modifier.size(22.dp))
    }
}

@Composable
private fun AppShell(
    state: DeviceState,
    onOpenMessage: (PaymentMessage) -> Unit,
    onOpenService: () -> Unit,
    onOpenSmsConfig: () -> Unit,
    onOpenSecurity: () -> Unit,
    onOpenAbout: () -> Unit,
    onOpenAccount: () -> Unit,
    onDisconnected: () -> Unit,
) {
    var index by remember { mutableIntStateOf(0) }
    Scaffold(
        containerColor = palette.canvas,
        contentWindowInsets = WindowInsets(0, 0, 0, 0),
        bottomBar = {
            Box(
                Modifier
                    .fillMaxWidth()
                    .navigationBarsPadding()
                    .padding(horizontal = 16.dp, vertical = 10.dp),
                contentAlignment = Alignment.BottomCenter,
            ) {
                Surface(
                    shape = RoundedCornerShape(28.dp),
                    color = palette.surface.copy(alpha = 0.72f),
                    tonalElevation = 0.dp,
                    shadowElevation = 8.dp,
                    border = BorderStroke(0.5.dp, palette.inkMute.copy(alpha = 0.25f)),
                    modifier = Modifier
                        .blur(12.dp)
                        .widthIn(max = 420.dp),
                ) {
                    Row(
                        Modifier.padding(horizontal = 8.dp, vertical = 6.dp),
                        horizontalArrangement = Arrangement.spacedBy(4.dp),
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        DockItem(Icons.Filled.Home, "Home", index == 0) { index = 0; state.refresh(silent = true) }
                        DockItem(Icons.Filled.ChatBubble, "Messages", index == 1) { index = 1; state.refresh(silent = true) }
                        DockItem(Icons.Filled.Tune, "Settings", index == 2) { index = 2; state.refresh(silent = true) }
                        DockItem(Icons.Filled.GridView, "More", index == 3) { index = 3; state.refresh(silent = true) }
                    }
                }
            }
        },
    ) { padding ->
        Box(Modifier.padding(padding).fillMaxSize().background(palette.canvas)) {
            AnimatedContent(
                targetState = index,
                transitionSpec = { fadeIn(tween(160)) togetherWith fadeOut(tween(120)) },
                label = "tab",
            ) { tab ->
            when (tab) {
                0 -> HomeScreen(state, onOpenMessages = { index = 1 }, onOpenService = onOpenService, onOpenMessage = onOpenMessage)
                1 -> MessagesScreen(state, onOpenMessage)
                2 -> SettingsScreen(
                    state = state,
                    onDisconnected = onDisconnected,
                    onOpenService = onOpenService,
                    onOpenSmsConfig = onOpenSmsConfig,
                    onOpenSecurity = onOpenSecurity,
                    onOpenAbout = onOpenAbout,
                    onOpenAccount = onOpenAccount,
                )
                else -> MoreScreen(
                    state = state,
                    onDisconnected = onDisconnected,
                    onOpenSmsConfig = onOpenSmsConfig,
                    onOpenSecurity = onOpenSecurity,
                    onOpenAbout = onOpenAbout,
                    onOpenAccount = onOpenAccount,
                )
            }
            }
        }
    }
}

@Composable
private fun RowScope.NavItem(icon: ImageVector, label: String, selected: Boolean, onClick: () -> Unit) {
    NavigationBarItem(
        selected = selected,
        onClick = onClick,
        icon = { Icon(icon, contentDescription = label, tint = if (selected) palette.ink else palette.inkMute) },
        label = { Text(label, color = if (selected) palette.ink else palette.inkMute) },
        colors = NavigationBarItemDefaults.colors(
            indicatorColor = palette.tint,
            selectedIconColor = palette.ink,
            unselectedIconColor = palette.inkMute,
            selectedTextColor = palette.ink,
            unselectedTextColor = palette.inkMute,
        ),
    )
}


@Composable
private fun RowScope.DockItem(icon: ImageVector, label: String, selected: Boolean, onClick: () -> Unit) {
    val scale by animateFloatAsState(if (selected) 1.08f else 1f, label = "dock-scale")
    Column(
        Modifier
            .weight(1f)
            .clip(RoundedCornerShape(20.dp))
            .background(if (selected) palette.tint.copy(alpha = 0.35f) else Color.Transparent)
            .clickable(onClick = onClick)
            .padding(horizontal = 8.dp, vertical = 8.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Icon(
            icon,
            contentDescription = label,
            tint = if (selected) palette.ink else palette.inkMute,
            modifier = Modifier.scale(scale),
        )
        Spacer(Modifier.height(2.dp))
        Text(
            label,
            color = if (selected) palette.ink else palette.inkMute,
            style = MaterialTheme.typography.labelSmall,
        )
    }
}
