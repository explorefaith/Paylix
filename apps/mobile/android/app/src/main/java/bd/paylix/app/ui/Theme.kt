package bd.paylix.app.ui

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Shapes
import androidx.compose.material3.Typography
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.Font
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import bd.paylix.app.R

/**
 * Shared SwipPay design tokens. The field names follow the old palette names so
 * existing screens keep working, but the values are the fintech tokens shared
 * with the website: blue primary, neutral canvas, green only for verified.
 */
data class SwipPayPalette(
    val canvas: Color,
    val surface: Color,
    val tint: Color,
    val ink: Color,
    val inkSoft: Color,
    val inkMute: Color,
    val line: Color,
    val field: Color,
    val bronze: Color,
    val bronzeSoft: Color,
    val pine: Color,
    val pineSoft: Color,
    val clay: Color,
    val night: Color,
    val pending: Color = Color(0xFFB7791F),
    val pendingSoft: Color = Color(0xFFFFF7E6),
    val failedSoft: Color = Color(0xFFFEF0F0),
    val suspicious: Color = Color(0xFFB54747),
    val suspiciousSoft: Color = Color(0xFFFFF0EF),
    val progress: Color = Color(0xFF2563EB),
    val progressSoft: Color = Color(0xFFEFF4FF),
    val offline: Color = Color(0xFF667085),
    val offlineSoft: Color = Color(0xFFF2F4F7),
)

val LightPalette = SwipPayPalette(
    canvas = Color(0xFFF4F6F8),
    surface = Color(0xFFFFFFFF),
    tint = Color(0xFFF8FAFC),
    ink = Color(0xFF172033),
    inkSoft = Color(0xFF667085),
    inkMute = Color(0xFF98A2B3),
    line = Color(0xFFE7EBF0),
    field = Color(0xFFD9E0E8),
    bronze = Color(0xFF2563EB),
    bronzeSoft = Color(0xFFEFF4FF),
    pine = Color(0xFF16845B),
    pineSoft = Color(0xFFE9F7F0),
    clay = Color(0xFFD14343),
    night = Color(0xFF2563EB),
)

val DarkPalette = SwipPayPalette(
    canvas = Color(0xFF10141C),
    surface = Color(0xFF171D28),
    tint = Color(0xFF1E2633),
    ink = Color(0xFFF2F4F7),
    inkSoft = Color(0xFFA1AAB8),
    inkMute = Color(0xFF7F8A9C),
    line = Color(0xFF2B3544),
    field = Color(0xFF3A4658),
    bronze = Color(0xFF6D9EFF),
    bronzeSoft = Color(0xFF1C2A43),
    pine = Color(0xFF38B783),
    pineSoft = Color(0xFF142C24),
    clay = Color(0xFFF07A7A),
    night = Color(0xFF6D9EFF),
    pending = Color(0xFFE3AC4B),
    pendingSoft = Color(0xFF33280F),
    failedSoft = Color(0xFF3A1B1B),
    suspicious = Color(0xFFF07A7A),
    suspiciousSoft = Color(0xFF3A1B1B),
    progress = Color(0xFF6D9EFF),
    progressSoft = Color(0xFF1C2A43),
    offline = Color(0xFFA1AAB8),
    offlineSoft = Color(0xFF1E2633),
)

val LocalPalette = staticCompositionLocalOf { LightPalette }

val DisplayFont = FontFamily(
    Font(R.font.dmsans, FontWeight.Normal),
    Font(R.font.dmsans, FontWeight.Medium),
    Font(R.font.dmsans, FontWeight.SemiBold),
    Font(R.font.dmsans, FontWeight.Bold),
)

val TextFont = DisplayFont

val MonoFont = FontFamily(
    Font(R.font.jetbrains_mono, FontWeight.Normal),
    Font(R.font.jetbrains_mono, FontWeight.Medium),
    Font(R.font.jetbrains_mono, FontWeight.SemiBold),
)

@Composable
fun SwipPayTheme(content: @Composable () -> Unit) {
    val dark = isSystemInDarkTheme()
    val palette = if (dark) DarkPalette else LightPalette
    val scheme = if (dark) {
        darkColorScheme(
            primary = palette.bronze,
            onPrimary = Color(0xFF10141C),
            background = palette.canvas,
            surface = palette.surface,
            onBackground = palette.ink,
            onSurface = palette.ink,
            surfaceVariant = palette.tint,
            onSurfaceVariant = palette.inkSoft,
            outline = palette.line,
            error = palette.clay,
            onError = Color.White,
        )
    } else {
        lightColorScheme(
            primary = palette.bronze,
            onPrimary = Color.White,
            background = palette.canvas,
            surface = palette.surface,
            onBackground = palette.ink,
            onSurface = palette.ink,
            surfaceVariant = palette.tint,
            onSurfaceVariant = palette.inkSoft,
            outline = palette.line,
            error = palette.clay,
            onError = Color.White,
        )
    }
    val display = DisplayFont
    val text = TextFont
    val typography = Typography(
        displayLarge = TextStyle(fontFamily = display, fontSize = 30.sp, lineHeight = 36.sp, fontWeight = FontWeight.Bold),
        displayMedium = TextStyle(fontFamily = display, fontSize = 26.sp, lineHeight = 32.sp, fontWeight = FontWeight.Bold),
        headlineLarge = TextStyle(fontFamily = display, fontSize = 24.sp, lineHeight = 30.sp, fontWeight = FontWeight.Bold),
        headlineMedium = TextStyle(fontFamily = display, fontSize = 24.sp, lineHeight = 30.sp, fontWeight = FontWeight.Bold),
        headlineSmall = TextStyle(fontFamily = display, fontSize = 18.sp, lineHeight = 24.sp, fontWeight = FontWeight.SemiBold),
        titleLarge = TextStyle(fontFamily = text, fontSize = 18.sp, lineHeight = 24.sp, fontWeight = FontWeight.SemiBold),
        titleMedium = TextStyle(fontFamily = text, fontSize = 15.sp, lineHeight = 20.sp, fontWeight = FontWeight.SemiBold),
        titleSmall = TextStyle(fontFamily = text, fontSize = 15.sp, lineHeight = 20.sp, fontWeight = FontWeight.SemiBold),
        bodyLarge = TextStyle(fontFamily = text, fontSize = 14.sp, lineHeight = 21.sp, fontWeight = FontWeight.Normal),
        bodyMedium = TextStyle(fontFamily = text, fontSize = 14.sp, lineHeight = 20.sp, fontWeight = FontWeight.Normal),
        bodySmall = TextStyle(fontFamily = text, fontSize = 12.sp, lineHeight = 17.sp, fontWeight = FontWeight.Normal),
        labelLarge = TextStyle(fontFamily = text, fontSize = 14.sp, lineHeight = 18.sp, fontWeight = FontWeight.SemiBold),
        labelMedium = TextStyle(fontFamily = text, fontSize = 12.sp, lineHeight = 16.sp, fontWeight = FontWeight.Medium),
        labelSmall = TextStyle(fontFamily = text, fontSize = 11.sp, lineHeight = 14.sp, fontWeight = FontWeight.Medium),
    )
    val shapes = Shapes(
        extraSmall = RoundedCornerShape(8.dp),
        small = RoundedCornerShape(8.dp),
        medium = RoundedCornerShape(10.dp),
        large = RoundedCornerShape(14.dp),
        extraLarge = RoundedCornerShape(24.dp),
    )
    val adaptive = calculateAdaptive()
    val scaledTypography = if (adaptive.typeScale == 1f) typography else Typography(
        displayLarge = typography.displayLarge.copy(fontSize = typography.displayLarge.fontSize * adaptive.typeScale, lineHeight = typography.displayLarge.lineHeight * adaptive.typeScale),
        displayMedium = typography.displayMedium.copy(fontSize = typography.displayMedium.fontSize * adaptive.typeScale, lineHeight = typography.displayMedium.lineHeight * adaptive.typeScale),
        headlineLarge = typography.headlineLarge.copy(fontSize = typography.headlineLarge.fontSize * adaptive.typeScale, lineHeight = typography.headlineLarge.lineHeight * adaptive.typeScale),
        headlineMedium = typography.headlineMedium.copy(fontSize = typography.headlineMedium.fontSize * adaptive.typeScale, lineHeight = typography.headlineMedium.lineHeight * adaptive.typeScale),
        headlineSmall = typography.headlineSmall.copy(fontSize = typography.headlineSmall.fontSize * adaptive.typeScale, lineHeight = typography.headlineSmall.lineHeight * adaptive.typeScale),
        titleLarge = typography.titleLarge.copy(fontSize = typography.titleLarge.fontSize * adaptive.typeScale, lineHeight = typography.titleLarge.lineHeight * adaptive.typeScale),
        titleMedium = typography.titleMedium.copy(fontSize = typography.titleMedium.fontSize * adaptive.typeScale, lineHeight = typography.titleMedium.lineHeight * adaptive.typeScale),
        bodyLarge = typography.bodyLarge.copy(fontSize = typography.bodyLarge.fontSize * adaptive.typeScale, lineHeight = typography.bodyLarge.lineHeight * adaptive.typeScale),
        bodyMedium = typography.bodyMedium.copy(fontSize = typography.bodyMedium.fontSize * adaptive.typeScale, lineHeight = typography.bodyMedium.lineHeight * adaptive.typeScale),
        bodySmall = typography.bodySmall.copy(fontSize = typography.bodySmall.fontSize * adaptive.typeScale, lineHeight = typography.bodySmall.lineHeight * adaptive.typeScale),
    )
    CompositionLocalProvider(
        LocalPalette provides palette,
        LocalAdaptive provides adaptive,
    ) {
        MaterialTheme(colorScheme = scheme, typography = scaledTypography, shapes = shapes, content = content)
    }
}

val palette: SwipPayPalette
    @Composable
    @ReadOnlyComposable
    get() = LocalPalette.current
