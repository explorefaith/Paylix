package bd.paylix.app.ui

import android.os.Build
import androidx.biometric.BiometricManager
import androidx.biometric.BiometricPrompt
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.automirrored.filled.Backspace
import androidx.compose.material.icons.filled.Fingerprint
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.core.content.ContextCompat
import bd.paylix.app.PinStore
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/** BIOMETRIC_SUCCESS (0) when the phone has an enrolled fingerprint or face. */
fun biometricStatus(context: android.content.Context): Int =
    BiometricManager.from(context).canAuthenticate(BiometricManager.Authenticators.BIOMETRIC_WEAK)

fun biometricAvailable(context: android.content.Context): Boolean =
    biometricStatus(context) == BiometricManager.BIOMETRIC_SUCCESS

/**
 * What the app asks the phone for. Android 11+ also accepts the phone's own
 * screen lock, so a failed scan is never a dead end; older releases get the
 * biometric alone and fall back to the app PIN.
 */
internal fun gateAuthenticators(): Int =
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
        BiometricManager.Authenticators.BIOMETRIC_WEAK or BiometricManager.Authenticators.DEVICE_CREDENTIAL
    } else {
        BiometricManager.Authenticators.BIOMETRIC_WEAK
    }

/** True when the phone's screen lock can stand in for a failed scan. */
internal val gateUsesDeviceCredential: Boolean get() = Build.VERSION.SDK_INT >= Build.VERSION_CODES.R

/**
 * Returns a lambda that shows the phone's own biometric prompt. [onSuccess]
 * runs when the phone accepts the user; [onDismissed] runs when the user
 * cancels, asks for the PIN or the sensor is locked out.
 */
@Composable
fun rememberBiometricPrompt(
    onSuccess: () -> Unit,
    onDismissed: () -> Unit = {},
): () -> Unit {
    val context = LocalContext.current
    val activity = context.findMainActivity()
    val latestSuccess by rememberUpdatedState(onSuccess)
    val latestDismissed by rememberUpdatedState(onDismissed)
    val callback = remember {
        object : BiometricPrompt.AuthenticationCallback() {
            override fun onAuthenticationSucceeded(result: BiometricPrompt.AuthenticationResult) {
                latestSuccess()
            }

            override fun onAuthenticationError(errorCode: Int, errString: CharSequence) {
                latestDismissed()
            }
        }
    }
    return remember(activity, callback) {
        {
            val host = activity
            if (host == null) {
                latestDismissed()
            } else {
                val prompt = BiometricPrompt(host, ContextCompat.getMainExecutor(host), callback)
                val builder = BiometricPrompt.PromptInfo.Builder()
                    .setTitle("Unlock Paylix")
                    .setSubtitle("Use your fingerprint or face")
                    .setAllowedAuthenticators(gateAuthenticators())
                if (!gateUsesDeviceCredential) {
                    builder.setNegativeButtonText("Use PIN")
                }
                prompt.authenticate(builder.build())
            }
        }
    }
}

@Composable
private fun PinDots(filled: Int, length: Int = 4) {
    Row(horizontalArrangement = Arrangement.spacedBy(14.dp)) {
        repeat(length) { index ->
            val isFilled = index < filled
            Box(
                Modifier
                    .size(16.dp)
                    .clip(CircleShape)
                    .background(if (isFilled) palette.night else palette.surface)
                    .border(1.5.dp, if (isFilled) palette.night else palette.field, CircleShape),
            )
        }
    }
}

@Composable
private fun PinPad(enabled: Boolean, onDigit: (Int) -> Unit, onBackspace: () -> Unit) {
    val keys = listOf(
        listOf(1, 2, 3),
        listOf(4, 5, 6),
        listOf(7, 8, 9),
    )
    Column(horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(12.dp)) {
        keys.forEach { row ->
            Row(horizontalArrangement = Arrangement.spacedBy(20.dp)) {
                row.forEach { digit ->
                    PinKeyButton(digit.toString(), enabled) { onDigit(digit) }
                }
            }
        }
        Row(horizontalArrangement = Arrangement.spacedBy(20.dp)) {
            Spacer(Modifier.size(68.dp))
            PinKeyButton("0", enabled) { onDigit(0) }
            Box(
                Modifier
                    .size(68.dp)
                    .clip(CircleShape)
                    .then(if (enabled) Modifier.clickable { onBackspace() } else Modifier),
                contentAlignment = Alignment.Center,
            ) {
                Icon(
                    Icons.AutoMirrored.Filled.Backspace,
                    contentDescription = "Delete",
                    tint = if (enabled) palette.inkSoft else palette.field,
                    modifier = Modifier.size(26.dp),
                )
            }
        }
    }
}

@Composable
private fun PinKeyButton(label: String, enabled: Boolean, onTap: () -> Unit) {
    Box(
        Modifier
            .size(68.dp)
            .clip(CircleShape)
            .background(palette.surface)
            .border(1.dp, palette.line, CircleShape)
            .then(if (enabled) Modifier.clickable { onTap() } else Modifier),
        contentAlignment = Alignment.Center,
    ) {
        Text(
            label,
            style = MaterialTheme.typography.titleLarge,
            color = if (enabled) palette.ink else palette.field,
        )
    }
}

/**
 * Full-screen lock gate. The phone's biometric is the lock; the app PIN is the
 * fallback when the user set one. When neither factor can work (biometrics
 * removed from the phone and no PIN saved) the gate cannot be enforced, so the
 * app opens rather than trapping the user.
 */
@Composable
fun LockScreen(hasPin: Boolean, biometricEnabled: Boolean, onUnlocked: () -> Unit) {
    val context = LocalContext.current
    val biometricReady = remember { biometricEnabled && biometricAvailable(context) }

    if (!hasPin && !biometricReady) {
        LaunchedEffect(Unit) { onUnlocked() }
        return
    }

    var usePin by remember { mutableStateOf(!biometricReady) }
    if (usePin) {
        PinGate(
            hasPin = hasPin,
            onUnlocked = onUnlocked,
            onUseBiometric = if (biometricReady) ({ usePin = false }) else null,
        )
    } else {
        BiometricGate(
            hasPin = hasPin,
            onUnlocked = onUnlocked,
            onUsePin = { usePin = true },
        )
    }
}

/** The phone's fingerprint/face, asked for as soon as the gate appears. */
@Composable
private fun BiometricGate(hasPin: Boolean, onUnlocked: () -> Unit, onUsePin: () -> Unit) {
    var message by remember { mutableStateOf<String?>(null) }
    val launch = rememberBiometricPrompt(
        onSuccess = { onUnlocked() },
        onDismissed = { message = "Not recognised. Try again." },
    )
    LaunchedEffect(Unit) {
        delay(250)
        launch()
    }

    Column(
        Modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(horizontal = 24.dp, vertical = 32.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Spacer(Modifier.height(24.dp))
        PaylixMark(56, palette.ink)
        Spacer(Modifier.height(20.dp))
        Text(
            "Paylix is locked",
            style = MaterialTheme.typography.headlineMedium,
            color = palette.ink,
            textAlign = TextAlign.Center,
        )
        Spacer(Modifier.height(8.dp))
        Text(
            "Unlock with your fingerprint or face.",
            style = MaterialTheme.typography.bodyMedium,
            color = palette.inkSoft,
            textAlign = TextAlign.Center,
        )
        Spacer(Modifier.height(24.dp))
        Icon(
            Icons.Filled.Fingerprint,
            contentDescription = null,
            tint = palette.bronze,
            modifier = Modifier.size(56.dp),
        )
        Box(
            Modifier.fillMaxWidth().padding(top = 14.dp).defaultMinSize(minHeight = 44.dp),
            contentAlignment = Alignment.Center,
        ) {
            if (message != null) {
                Text(
                    message!!,
                    style = MaterialTheme.typography.bodyMedium,
                    color = palette.clay,
                    textAlign = TextAlign.Center,
                )
            }
        }
        Spacer(Modifier.height(10.dp))
        Button(
            onClick = {
                message = null
                launch()
            },
            modifier = Modifier.fillMaxWidth(),
            shape = RoundedCornerShape(14.dp),
        ) {
            Icon(Icons.Filled.Fingerprint, contentDescription = null, modifier = Modifier.size(20.dp))
            Spacer(Modifier.width(8.dp))
            Text("Unlock")
        }
        if (hasPin) {
            Spacer(Modifier.height(10.dp))
            TextButton(onClick = onUsePin) {
                Text("Use PIN instead", color = palette.inkSoft)
            }
        }
        Spacer(Modifier.height(16.dp))
        Text(
            if (hasPin) {
                "Your phone checks the fingerprint or face. The app PIN still works if it is not recognised."
            } else if (gateUsesDeviceCredential) {
                "Your phone checks the fingerprint or face. Its screen lock works as the fallback."
            } else {
                "Your phone checks the fingerprint or face."
            },
            style = MaterialTheme.typography.bodySmall,
            color = palette.inkSoft,
            textAlign = TextAlign.Center,
        )
    }
}

/** The 4-digit fallback, with the biometric offered again when it is enabled. */
@Composable
private fun PinGate(hasPin: Boolean, onUnlocked: () -> Unit, onUseBiometric: (() -> Unit)?) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var pin by remember { mutableStateOf("") }
    var error by remember { mutableStateOf<String?>(null) }
    var busy by remember { mutableStateOf(false) }
    var now by remember { mutableStateOf(System.currentTimeMillis()) }
    var lockUntil by remember { mutableStateOf(PinStore.lockedUntil(context)) }

    LaunchedEffect(Unit) {
        while (true) {
            delay(1000)
            now = System.currentTimeMillis()
        }
    }

    val locked = lockUntil > now
    val secondsLeft = ((lockUntil - now + 999) / 1000).coerceAtLeast(0)

    fun submit(candidate: String) {
        if (busy) return
        scope.launch {
            busy = true
            error = null
            try {
                val ok = withContext(Dispatchers.IO) { PinStore.verify(context, candidate) }
                if (ok) {
                    onUnlocked()
                    return@launch
                }
                val until = withContext(Dispatchers.IO) { PinStore.recordFailedAttempt(context) }
                lockUntil = until
                pin = ""
                error = if (until > System.currentTimeMillis()) {
                    "Too many wrong tries. Wait a moment, then try again."
                } else {
                    "Wrong PIN. Try again."
                }
            } catch (cause: Exception) {
                // Never leave the keypad disabled: a storage or keystore
                // failure must stay recoverable instead of freezing the gate.
                android.util.Log.e("PinStore", "PIN check failed", cause)
                pin = ""
                error = "Could not check the PIN. Try again."
            } finally {
                busy = false
            }
        }
    }

    Column(
        Modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(horizontal = 24.dp, vertical = 32.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Spacer(Modifier.height(24.dp))
        PaylixMark(56, palette.ink)
        Spacer(Modifier.height(20.dp))
        Text(
            "Paylix is locked",
            style = MaterialTheme.typography.headlineMedium,
            color = palette.ink,
            textAlign = TextAlign.Center,
        )
        Spacer(Modifier.height(8.dp))
        Text(
            if (hasPin) "Enter your 4-digit PIN to open the app." else "Set up a PIN in Settings to lock the app.",
            style = MaterialTheme.typography.bodyMedium,
            color = palette.inkSoft,
            textAlign = TextAlign.Center,
        )
        Spacer(Modifier.height(28.dp))
        PinDots(pin.length)
        // Reserve a stable slot for the message: otherwise the keypad jumps
        // down as soon as an error or a lockout line appears.
        Box(
            Modifier.fillMaxWidth().padding(top = 14.dp).defaultMinSize(minHeight = 44.dp),
            contentAlignment = Alignment.Center,
        ) {
            val message = when {
                locked -> "Locked for ${secondsLeft.secondsLeftText}. Please wait."
                else -> error
            }
            if (message != null) {
                Text(
                    message,
                    style = MaterialTheme.typography.bodyMedium,
                    color = palette.clay,
                    textAlign = TextAlign.Center,
                )
            }
        }
        Spacer(Modifier.height(18.dp))
        PinPad(
            enabled = !locked && !busy && hasPin,
            onDigit = { digit ->
                if (pin.length < 4) {
                    pin += digit.toString()
                    if (pin.length == 4) submit(pin)
                }
            },
            onBackspace = { if (pin.isNotEmpty()) pin = pin.dropLast(1) },
        )
        if (onUseBiometric != null) {
            Spacer(Modifier.height(24.dp))
            OutlinedButton(
                onClick = onUseBiometric,
                enabled = !locked,
                shape = RoundedCornerShape(14.dp),
            ) {
                Icon(Icons.Filled.Fingerprint, contentDescription = null, tint = palette.ink, modifier = Modifier.size(20.dp))
                Spacer(Modifier.width(8.dp))
                Text("Use fingerprint or face", color = palette.ink)
            }
        }
        Spacer(Modifier.height(16.dp))
    }
}

private val Long.secondsLeftText: String get() = if (this == 1L) "1 second" else "$this seconds"

/**
 * First-launch lock setup when the phone has a fingerprint or face enrolled:
 * the phone's biometric becomes the app lock, with the phone's own screen lock
 * as the fallback. A PIN stays available for anyone who prefers it.
 */
@Composable
fun BiometricSetupScreen(
    heading: String = "Unlock Paylix with your fingerprint or face",
    allowSkip: Boolean = true,
    onUsePin: (() -> Unit)? = null,
    onFinished: (enabled: Boolean) -> Unit,
) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var message by remember { mutableStateOf<String?>(null) }
    var busy by remember { mutableStateOf(false) }
    val launch = rememberBiometricPrompt(
        onSuccess = {
            scope.launch {
                busy = true
                withContext(Dispatchers.IO) {
                    PinStore.setBiometricEnabled(context, true)
                    PinStore.markSetupAnswered(context)
                }
                busy = false
                onFinished(true)
            }
        },
        onDismissed = { message = "Not enabled. Tap the button to try again." },
    )

    Column(
        Modifier
            .fillMaxSize()
            .background(palette.canvas)
            .verticalScroll(rememberScrollState())
            .padding(horizontal = 24.dp, vertical = 24.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Spacer(Modifier.height(16.dp))
        PaylixMark(52, palette.ink)
        Spacer(Modifier.height(20.dp))
        Text(
            heading,
            style = MaterialTheme.typography.headlineMedium,
            color = palette.ink,
            textAlign = TextAlign.Center,
        )
        Spacer(Modifier.height(10.dp))
        Text(
            "The phone does the checking with the fingerprint or face you already use, so there is nothing new to remember.",
            style = MaterialTheme.typography.bodyMedium,
            color = palette.inkSoft,
            textAlign = TextAlign.Center,
        )
        Spacer(Modifier.height(24.dp))
        Icon(
            Icons.Filled.Fingerprint,
            contentDescription = null,
            tint = palette.bronze,
            modifier = Modifier.size(56.dp),
        )
        Box(
            Modifier.fillMaxWidth().padding(top = 12.dp).defaultMinSize(minHeight = 44.dp),
            contentAlignment = Alignment.Center,
        ) {
            if (message != null) {
                Text(
                    message!!,
                    style = MaterialTheme.typography.bodyMedium,
                    color = palette.clay,
                    textAlign = TextAlign.Center,
                )
            }
        }
        Button(
            onClick = {
                message = null
                launch()
            },
            enabled = !busy,
            modifier = Modifier.fillMaxWidth(),
            shape = RoundedCornerShape(14.dp),
        ) {
            Icon(Icons.Filled.Fingerprint, contentDescription = null, modifier = Modifier.size(20.dp))
            Spacer(Modifier.width(8.dp))
            Text(if (busy) "Enabling…" else "Enable fingerprint or face")
        }
        if (onUsePin != null) {
            Spacer(Modifier.height(10.dp))
            TextButton(onClick = onUsePin, enabled = !busy) {
                Text("Use a 4-digit PIN instead", color = palette.inkSoft)
            }
        }
        if (allowSkip) {
            TextButton(onClick = { onFinished(false) }, enabled = !busy) {
                Text("Skip for now", color = palette.inkSoft)
            }
        }
        Spacer(Modifier.height(12.dp))
        Text(
            if (gateUsesDeviceCredential) {
                "Payment SMS still arrive in the background while the app is locked. If the phone does not recognise you, its screen lock takes over."
            } else {
                "Payment SMS still arrive in the background while the app is locked."
            },
            style = MaterialTheme.typography.bodySmall,
            color = palette.inkSoft,
            textAlign = TextAlign.Center,
        )
    }
}

/**
 * Set / change PIN flow: enter a new 4-digit PIN, then re-enter it to
 * confirm. [allowSkip] shows a "Skip for now" action (first-time setup).
 */
@Composable
fun PinSetupScreen(
    heading: String,
    allowSkip: Boolean = false,
    onCancel: (() -> Unit)? = null,
    onFinished: (saved: Boolean) -> Unit,
) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var stage by remember { mutableStateOf(0) } // 0 = new PIN, 1 = confirm
    var firstPin by remember { mutableStateOf("") }
    var pin by remember { mutableStateOf("") }
    var error by remember { mutableStateOf<String?>(null) }
    var busy by remember { mutableStateOf(false) }

    fun submit(candidate: String) {
        if (stage == 0) {
            firstPin = candidate
            pin = ""
            error = null
            stage = 1
        } else if (candidate == firstPin) {
            scope.launch {
                busy = true
                val saved = withContext(Dispatchers.IO) { PinStore.setPin(context, candidate) }
                busy = false
                if (saved) onFinished(true) else error = "Could not save the PIN. Try again."
            }
        } else {
            error = "The two PINs do not match. Start again."
            pin = ""
            firstPin = ""
            stage = 0
        }
    }

    Column(Modifier.fillMaxSize().background(palette.canvas)) {
        if (onCancel != null) {
            Row(Modifier.fillMaxWidth().padding(horizontal = 8.dp, vertical = 6.dp), verticalAlignment = Alignment.CenterVertically) {
                IconButton(onClick = onCancel) {
                    Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = "Back", tint = palette.ink)
                }
                Text(heading, style = MaterialTheme.typography.titleLarge, color = palette.ink)
            }
        }
        Column(
            Modifier
                .fillMaxSize()
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 24.dp, vertical = 24.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            Spacer(Modifier.height(16.dp))
            PaylixMark(52, palette.ink)
            Spacer(Modifier.height(20.dp))
            Text(heading, style = MaterialTheme.typography.headlineMedium, color = palette.ink, textAlign = TextAlign.Center)
            Spacer(Modifier.height(8.dp))
            Text(
                if (stage == 0) "Choose a 4-digit PIN to lock the app." else "Enter the same PIN again to confirm.",
                style = MaterialTheme.typography.bodyMedium,
                color = palette.inkSoft,
                textAlign = TextAlign.Center,
            )
            Spacer(Modifier.height(28.dp))
            PinDots(pin.length)
            // Same stable slot as the lock gate, so the keypad stays put.
            Box(
                Modifier.fillMaxWidth().padding(top = 14.dp).defaultMinSize(minHeight = 44.dp),
                contentAlignment = Alignment.Center,
            ) {
                if (error != null) {
                    Text(
                        error!!,
                        style = MaterialTheme.typography.bodyMedium,
                        color = palette.clay,
                        textAlign = TextAlign.Center,
                    )
                }
            }
            Spacer(Modifier.height(18.dp))
            PinPad(
                enabled = !busy,
                onDigit = { digit ->
                    if (pin.length < 4) {
                        pin += digit.toString()
                        if (pin.length == 4) submit(pin)
                    }
                },
                onBackspace = { if (pin.isNotEmpty()) pin = pin.dropLast(1) },
            )
            if (allowSkip) {
                Spacer(Modifier.height(24.dp))
                TextButton(onClick = { onFinished(false) }) {
                    Text("Skip for now", color = palette.inkSoft)
                }
            }
            Spacer(Modifier.height(12.dp))
            Text(
                "The PIN unlocks the app on this phone only. Payment SMS still arrive in the background while the app is locked.",
                style = MaterialTheme.typography.bodySmall,
                color = palette.inkSoft,
                textAlign = TextAlign.Center,
            )
        }
    }
}