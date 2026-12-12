package bd.paylix.app.ui

import android.content.res.Configuration
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Typography
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.sp
import androidx.compose.ui.text.font.Font
import bd.paylix.app.R

data class PaylixPalette(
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
)

val LightPalette = PaylixPalette(
    canvas = Color(0xFFF6F5F0),
    surface = Color(0xFFFBFAF7),
    tint = Color(0xFFEFEEE8),
    ink = Color(0xFF24251F),
    inkSoft = Color(0xFF625F55),
    inkMute = Color(0xFF726F63),
    line = Color(0xFFE4E1D6),
    field = Color(0xFF918C7C),
    bronze = Color(0xFF8A6A42),
    bronzeSoft = Color(0xFFF0E7D8),
    pine = Color(0xFF3C5A46),
    pineSoft = Color(0xFFE5EBE2),
    clay = Color(0xFF94462F),
    night = Color(0xFF23241F),
)

val DarkPalette = PaylixPalette(
    canvas = Color(0xFF1B1C18),
    surface = Color(0xFF232420),
    tint = Color(0xFF2A2B25),
    ink = Color(0xFFF3F0E7),
    inkSoft = Color(0xFFC2BEB1),
    inkMute = Color(0xFFA6A295),
    line = Color(0xFF36372F),
    field = Color(0xFF8A8674),
    bronze = Color(0xFFD8B98C),
    bronzeSoft = Color(0xFF3A342A),
    pine = Color(0xFFA8C4AE),
    pineSoft = Color(0xFF2A352D),
    clay = Color(0xFFE3A28B),
    night = Color(0xFF121310),
)

val LocalPalette = staticCompositionLocalOf { LightPalette }

val DisplayFont = FontFamily(
    Font(R.font.fraunces_400, FontWeight.Normal),
    Font(R.font.fraunces_500, FontWeight.Medium),
    Font(R.font.fraunces_600, FontWeight.SemiBold),
)

val TextFont = FontFamily(
    Font(R.font.instrument_sans_400, FontWeight.Normal),
    Font(R.font.instrument_sans_500, FontWeight.Medium),
    Font(R.font.instrument_sans_600, FontWeight.SemiBold),
)

@Composable
fun PaylixTheme(content: @Composable () -> Unit) {
    val dark = isSystemInDarkTheme()
    val palette = if (dark) DarkPalette else LightPalette
    val scheme = if (dark) {
        darkColorScheme(
            primary = palette.bronze,
            onPrimary = palette.canvas,
            background = palette.canvas,
            surface = palette.surface,
            onBackground = palette.ink,
            onSurface = palette.ink,
        )
    } else {
        lightColorScheme(
            primary = palette.bronze,
            onPrimary = Color.White,
            background = palette.canvas,
            surface = palette.surface,
            onBackground = palette.ink,
            onSurface = palette.ink,
        )
    }
    val display = DisplayFont
    val text = TextFont
    val typography = Typography(
        displayLarge = TextStyle(fontFamily = display, fontSize = 46.sp, lineHeight = 48.sp, fontWeight = FontWeight.Normal),
        displayMedium = TextStyle(fontFamily = display, fontSize = 38.sp, lineHeight = 41.sp, fontWeight = FontWeight.Normal),
        headlineLarge = TextStyle(fontFamily = display, fontSize = 32.sp, lineHeight = 36.sp, fontWeight = FontWeight.Normal),
        headlineMedium = TextStyle(fontFamily = display, fontSize = 28.sp, lineHeight = 32.sp, fontWeight = FontWeight.Normal),
        headlineSmall = TextStyle(fontFamily = display, fontSize = 24.sp, lineHeight = 28.sp, fontWeight = FontWeight.Normal),
        titleLarge = TextStyle(fontFamily = text, fontSize = 20.sp, lineHeight = 24.sp, fontWeight = FontWeight.SemiBold),
        titleMedium = TextStyle(fontFamily = text, fontSize = 16.sp, lineHeight = 20.sp, fontWeight = FontWeight.SemiBold),
        titleSmall = TextStyle(fontFamily = text, fontSize = 14.sp, lineHeight = 18.sp, fontWeight = FontWeight.SemiBold),
        bodyLarge = TextStyle(fontFamily = text, fontSize = 16.sp, lineHeight = 24.sp),
        bodyMedium = TextStyle(fontFamily = text, fontSize = 15.sp, lineHeight = 22.sp),
        bodySmall = TextStyle(fontFamily = text, fontSize = 13.sp, lineHeight = 18.sp),
        labelLarge = TextStyle(fontFamily = text, fontSize = 14.sp, lineHeight = 18.sp, fontWeight = FontWeight.SemiBold),
        labelMedium = TextStyle(fontFamily = text, fontSize = 13.sp, lineHeight = 16.sp, fontWeight = FontWeight.SemiBold),
        labelSmall = TextStyle(fontFamily = text, fontSize = 11.sp, lineHeight = 14.sp, fontWeight = FontWeight.SemiBold),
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
    )
    CompositionLocalProvider(
        LocalPalette provides palette,
        LocalAdaptive provides adaptive,
    ) {
        MaterialTheme(colorScheme = scheme, typography = scaledTypography, content = content)
    }
}

val palette: PaylixPalette
    @Composable
    @ReadOnlyComposable
    get() = LocalPalette.current
