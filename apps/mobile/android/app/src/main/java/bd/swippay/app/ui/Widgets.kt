package bd.swippay.app.ui

import android.graphics.Typeface
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Check
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.Error
import androidx.compose.material.icons.filled.Schedule
import androidx.compose.material.icons.filled.Shield
import androidx.compose.material.icons.filled.Sync
import androidx.compose.ui.draw.shadow
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import bd.swippay.app.PaymentRecord
import bd.swippay.app.PaymentState
import java.text.SimpleDateFormat
import java.util.Calendar
import java.util.Date
import java.util.Locale

data class PaymentMessage(
    val id: String = "",
    val provider: String = "bkash",
    val senderId: String = "",
    val amount: String? = null,
    val trxId: String? = null,
    val reference: String? = null,
    val receivedAt: Date? = null,
    val state: PaymentState = PaymentState.WAITING,
    val attempts: Int = 0,
) {
    val providerName: String
        get() = if (provider == "nagad") "Nagad" else "bKash"

    val amountLabel: String
        get() {
            val value = amount?.toDoubleOrNull() ?: return "—"
            val formatted = String.format(Locale.US, "%,.2f", value)
            return "৳$formatted"
        }

    val stateLabel: String
        get() = when (state) {
            PaymentState.FORWARDED -> "Forwarded"
            PaymentState.REJECTED -> "Rejected"
            PaymentState.WAITING -> if (attempts > 0) "Retrying" else "Waiting"
        }
}

fun PaymentMessage(record: PaymentRecord): PaymentMessage {
    val state = when (record.status) {
        "forwarded" -> PaymentState.FORWARDED
        "rejected" -> PaymentState.REJECTED
        else -> PaymentState.WAITING
    }
    val date = try {
        val pattern = SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss.SSS'Z'", Locale.US)
        pattern.timeZone = java.util.TimeZone.getTimeZone("UTC")
        pattern.parse(record.receivedAt)
    } catch (_: Exception) {
        null
    }
    return PaymentMessage(
        id = record.id,
        provider = record.provider,
        senderId = record.senderId,
        amount = record.amount,
        trxId = record.trxId,
        reference = record.reference,
        receivedAt = date,
        state = state,
        attempts = record.attempts,
    )
}

@Composable
fun SwipPayMark(size: Int = 26) {
    val brand = Color(0xFF1414E6)
    Canvas(Modifier.size(size.dp)) {
        val w = this.size.width
        val h = this.size.height
        val scale = minOf(w / 724f, h / 480f)
        val ox = (w - 724f * scale) / 2f
        val oy = (h - 480f * scale) / 2f
        fun px(v: Float) = ox + (v - 56f) * scale
        fun py(v: Float) = oy + (v - 60f) * scale
        val stroke = Stroke(
            width = 44f * scale,
            cap = androidx.compose.ui.graphics.StrokeCap.Round,
            join = androidx.compose.ui.graphics.StrokeJoin.Round,
        )
        drawPath(
            Path().apply {
                moveTo(px(412f), py(167f))
                lineTo(px(343f), py(102f))
                quadraticTo(px(307f), py(74f), px(271f), py(102f))
                lineTo(px(107f), py(263f))
                quadraticTo(px(76f), py(298f), px(107f), py(333f))
                lineTo(px(271f), py(494f))
                quadraticTo(px(307f), py(522f), px(343f), py(494f))
                lineTo(px(566f), py(273f))
            },
            color = brand,
            style = stroke,
        )
        drawPath(
            Path().apply {
                moveTo(px(297f), py(299f))
                lineTo(px(497f), py(103f))
                quadraticTo(px(534f), py(74f), px(571f), py(103f))
                lineTo(px(734f), py(263f))
                quadraticTo(px(764f), py(298f), px(734f), py(333f))
                lineTo(px(571f), py(494f))
                quadraticTo(px(534f), py(522f), px(497f), py(494f))
                lineTo(px(429f), py(429f))
            },
            color = brand,
            style = stroke,
        )
        drawPath(
            Path().apply {
                moveTo(px(470f), py(260f))
                lineTo(px(545f), py(262f))
                quadraticTo(px(574f), py(264f), px(575f), py(292f))
                lineTo(px(580f), py(371f))
            },
            color = brand,
            style = stroke,
        )
    }
}

@Composable
fun SwipPayCard(
    modifier: Modifier = Modifier,
    color: Color = palette.surface,
    onTap: (() -> Unit)? = null,
    content: @Composable ColumnScope.() -> Unit,
) {
    val shape = RoundedCornerShape(14.dp)
    val m = modifier
        .shadow(1.dp, shape, clip = false)
        .clip(shape)
        .background(color)
        .border(1.dp, palette.line, shape)
        .then(if (onTap != null) Modifier.clickable(interactionSource = remember { MutableInteractionSource() }, indication = null) { onTap() } else Modifier)
    Column(m.padding(LocalAdaptive.current.cardPad), content = content)
}

@Composable
fun SettingGroup(content: @Composable ColumnScope.() -> Unit) {
    SwipPayCard(modifier = Modifier.fillMaxWidth(), content = content)
}

@Composable
fun SettingTile(
    icon: ImageVector,
    title: String,
    subtitle: String,
    trailing: (@Composable () -> Unit)? = null,
    onTap: (() -> Unit)? = null,
) {
    Row(
        Modifier
            .fillMaxWidth()
            .then(if (onTap != null) Modifier.clickable(interactionSource = remember { MutableInteractionSource() }, indication = null) { onTap() } else Modifier)
            .padding(horizontal = 4.dp, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(
            Modifier.size(38.dp).clip(RoundedCornerShape(12.dp)).background(palette.bronzeSoft),
            contentAlignment = Alignment.Center,
        ) {
            Icon(icon, contentDescription = null, tint = palette.bronze, modifier = Modifier.size(20.dp))
        }
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(title, style = MaterialTheme.typography.titleSmall, color = palette.ink)
            if (subtitle.isNotEmpty()) Text(subtitle, style = MaterialTheme.typography.bodySmall, color = palette.inkSoft)
        }
        if (trailing != null) trailing()
    }
}

@Composable
fun StatusPill(label: String, tone: String = "neutral", compact: Boolean = false) {
    val (bg, fg, icon) = when (tone) {
        "success" -> Triple(palette.pineSoft, palette.pine, Icons.Filled.CheckCircle)
        "warn" -> Triple(palette.pendingSoft, palette.pending, Icons.Filled.Schedule)
        "error" -> Triple(palette.failedSoft, palette.clay, Icons.Filled.Error)
        "suspicious" -> Triple(palette.suspiciousSoft, palette.suspicious, Icons.Filled.Shield)
        "progress" -> Triple(palette.progressSoft, palette.progress, Icons.Filled.Sync)
        else -> Triple(palette.offlineSoft, palette.offline, Icons.Filled.Schedule)
    }
    Row(
        Modifier.clip(RoundedCornerShape(50)).background(bg).padding(horizontal = if (compact) 8.dp else 10.dp, vertical = if (compact) 4.dp else 5.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Icon(icon, contentDescription = null, tint = fg, modifier = Modifier.size(if (compact) 12.dp else 14.dp))
        Spacer(Modifier.width(4.dp))
        Text(label, fontSize = if (compact) 11.sp else 12.sp, fontWeight = FontWeight.SemiBold, color = fg, maxLines = 1)
    }
}

@Composable
fun StatusDot(color: Color) {
    Box(Modifier.size(10.dp).clip(CircleShape).background(color))
}

@Composable
fun ProviderBadge(provider: String, size: Int = 40) {
    val bg = if (provider == "nagad") Color(0xFFFDF0E5) else Color(0xFFFCE8F0)
    val fg = if (provider == "nagad") Color(0xFFE87722) else Color(0xFFD81B60)
    val letter = if (provider == "nagad") "N" else "b"
    Box(
        Modifier.size(size.dp).clip(RoundedCornerShape((size * 0.35).dp)).background(bg),
        contentAlignment = Alignment.Center,
    ) {
        Text(letter, color = fg, fontWeight = FontWeight.Bold, fontSize = (size * 0.55).sp)
    }
}

@Composable
fun EmptyState(icon: ImageVector, title: String, body: String) {
    Column(
        Modifier.fillMaxWidth().padding(vertical = 32.dp, horizontal = 16.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Icon(icon, contentDescription = null, tint = palette.inkMute, modifier = Modifier.size(36.dp))
        Spacer(Modifier.height(12.dp))
        Text(title, style = MaterialTheme.typography.titleMedium, color = palette.ink, textAlign = TextAlign.Center)
        Spacer(Modifier.height(4.dp))
        Text(body, style = MaterialTheme.typography.bodySmall, color = palette.inkSoft, textAlign = TextAlign.Center)
    }
}

@Composable
fun SectionHeading(title: String, action: String? = null, onAction: (() -> Unit)? = null) {
    Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
        Text(title, style = MaterialTheme.typography.titleMedium, color = palette.ink, modifier = Modifier.weight(1f))
        if (action != null && onAction != null) {
            TextButton(onClick = onAction) { Text(action, color = palette.bronze) }
        }
    }
}

@Composable
fun MessageTile(message: PaymentMessage, onTap: (() -> Unit)? = null) {
    val tone = when (message.state) {
        PaymentState.FORWARDED -> "success"
        PaymentState.REJECTED -> "error"
        PaymentState.WAITING -> "warn"
    }
    Row(
        Modifier
            .fillMaxWidth()
            .then(if (onTap != null) Modifier.clickable(interactionSource = remember { MutableInteractionSource() }, indication = null) { onTap() } else Modifier)
            .padding(horizontal = 16.dp, vertical = 14.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        ProviderBadge(message.provider, 40)
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(
                if (message.amount != null) message.amountLabel else "Unreadable payment",
                style = MaterialTheme.typography.titleMedium.copy(fontFamily = DisplayFont, fontWeight = FontWeight.Medium, fontSize = 18.sp),
                color = palette.ink,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Text(
                "${message.providerName} · ${formatTime(message.receivedAt)}",
                style = MaterialTheme.typography.bodySmall,
                color = palette.inkSoft,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
        }
        Spacer(Modifier.width(8.dp))
        StatusPill(message.stateLabel, tone, compact = true)
    }
}

fun formatTime(at: Date?): String {
    if (at == null) return "Time unknown"
    val now = Calendar.getInstance()
    val then = Calendar.getInstance().apply { setTime(at) }
    val sameDay = now.get(Calendar.YEAR) == then.get(Calendar.YEAR) && now.get(Calendar.DAY_OF_YEAR) == then.get(Calendar.DAY_OF_YEAR)
    var hour12 = then.get(Calendar.HOUR)
    if (hour12 == 0) hour12 = 12
    val mm = then.get(Calendar.MINUTE).toString().padStart(2, '0')
    val suffix = if (then.get(Calendar.HOUR_OF_DAY) < 12) "AM" else "PM"
    val time = "$hour12:$mm $suffix"
    if (sameDay) {
        val diffMin = (now.timeInMillis - at.time) / 60000
        if (diffMin < 1) return "Just now"
        if (diffMin < 60) return "$diffMin min ago"
        return time
    }
    val yesterday = Calendar.getInstance().apply { add(Calendar.DAY_OF_YEAR, -1) }
    if (then.get(Calendar.YEAR) == yesterday.get(Calendar.YEAR) && then.get(Calendar.DAY_OF_YEAR) == yesterday.get(Calendar.DAY_OF_YEAR)) {
        return "Yesterday, $time"
    }
    val cal = Calendar.getInstance().apply { setTime(at) }
    val day = cal.get(Calendar.DAY_OF_MONTH)
    val month = arrayOf("Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec")[cal.get(Calendar.MONTH)]
    return "$day $month, $time"
}

fun greeting(): String {
    val hour = Calendar.getInstance().get(Calendar.HOUR_OF_DAY)
    return when {
        hour < 12 -> "Good morning"
        hour < 17 -> "Good afternoon"
        else -> "Good evening"
    }
}

fun providerLabel(provider: String): String = if (provider == "bkash") "bKash" else "Nagad"
