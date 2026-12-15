package bd.paylix.app.ui

import androidx.compose.runtime.Composable
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp

/**
 * Adaptive layout engine.
 *
 * Every phone reports a different size. What actually matters for layout is
 * not the raw pixels but the *smallest width* in dp (screenWidthDp on
 * portrait, screenHeightDp on landscape) and the font scale the user picked
 * in Android settings. This object derives a size class from those two
 * numbers at composition time, so the whole app re-flows itself:
 *
 *  - Compact  (< 360dp smallest width): tight padding, stacked buttons,
 *    smaller display type. Nothing can overflow because the layout budget
 *    assumes the worst case.
 *  - Regular  (360..599dp): the normal phone layout.
 *  - Expanded (>= 600dp: tablets / foldables unfolded): roomy padding and
 *    larger type, content capped so lines stay readable.
 *
 * Large font scale (> 1.15) independently tightens spacing one notch and
 * stacks button rows, because bigger glyphs need more horizontal room.
 *
 * Usage: inside any composable, `val a = LocalAdaptive.current` then use
 * `a.screenPad`, `a.cardPad`, `a.gap`, `a.isCompact`, `a.stackButtons`, ...
 * Provided once at the app root by [SwipPayTheme] via [calculateAdaptive].
 */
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
    /** Display type multiplier the theme should apply (kept near 1.0). */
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
        // Stack the action buttons whenever glyphs are enlarged or the
        // screen is narrow: two full-width rows never clip.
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
