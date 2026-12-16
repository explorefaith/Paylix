package bd.swippay.app.ui

import androidx.compose.runtime.Composable
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp


data class Adaptive(
    val smallestWidthDp: Int,
    val fontScale: Float,
    val isCompact: Boolean,
    val isExpanded: Boolean,
    val stackButtons: Boolean,
    val screenPad: Dp,
    val cardPad: Dp,
    val gap: Dp,
    val tightGap: Dp,
) {
    
    val typeScale: Float get() = when {
        isCompact -> 0.92f
        isExpanded -> 1.08f
        else -> 1f
    }
}

val LocalAdaptive = staticCompositionLocalOf {
    Adaptive(
        smallestWidthDp = 360, fontScale = 1f, isCompact = false, isExpanded = false,
        stackButtons = false, screenPad = 20.dp, cardPad = 16.dp, gap = 12.dp, tightGap = 8.dp,
    )
}

@ReadOnlyComposable
@Composable
fun calculateAdaptive(): Adaptive {
    val config = LocalConfiguration.current
    val density = LocalDensity.current
    val smallest = minOf(config.screenWidthDp, config.screenHeightDp)
        .coerceAtLeast(240)
    val effective = smallest

    val fontScale = density.fontScale
    val isCompact = effective < 360
    val isExpanded = effective >= 600
    val largeFont = fontScale > 1.15f

    return Adaptive(
        smallestWidthDp = effective,
        fontScale = fontScale,
        isCompact = isCompact,
        isExpanded = isExpanded,
        
        
        stackButtons = isCompact || largeFont || effective < 400,
        screenPad = when {
            isCompact -> 16.dp
            isExpanded -> 28.dp
            largeFont -> 16.dp
            else -> 20.dp
        },
        cardPad = when {
            isCompact || largeFont -> 12.dp
            isExpanded -> 20.dp
            else -> 16.dp
        },
        gap = when {
            isCompact || largeFont -> 8.dp
            isExpanded -> 16.dp
            else -> 12.dp
        },
        tightGap = when {
            isCompact || largeFont -> 6.dp
            else -> 8.dp
        },
    )
}
