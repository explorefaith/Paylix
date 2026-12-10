import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

class PaylixPalette extends ThemeExtension<PaylixPalette> {
  const PaylixPalette({
    required this.canvas,
    required this.surface,
    required this.tint,
    required this.ink,
    required this.inkSoft,
    required this.inkMute,
    required this.line,
    required this.field,
    required this.bronze,
    required this.bronzeSoft,
    required this.pine,
    required this.pineSoft,
    required this.clay,
    required this.night,
  });

  final Color canvas;
  final Color surface;
  final Color tint;
  final Color ink;
  final Color inkSoft;
  final Color inkMute;
  final Color line;
  final Color field;
  final Color bronze;
  final Color bronzeSoft;
  final Color pine;
  final Color pineSoft;
  final Color clay;
  final Color night;

  @override
  PaylixPalette copyWith({
    Color? canvas,
    Color? surface,
    Color? tint,
    Color? ink,
    Color? inkSoft,
    Color? inkMute,
    Color? line,
    Color? field,
    Color? bronze,
    Color? bronzeSoft,
    Color? pine,
    Color? pineSoft,
    Color? clay,
    Color? night,
  }) {
    return PaylixPalette(
      canvas: canvas ?? this.canvas,
      surface: surface ?? this.surface,
      tint: tint ?? this.tint,
      ink: ink ?? this.ink,
      inkSoft: inkSoft ?? this.inkSoft,
      inkMute: inkMute ?? this.inkMute,
      line: line ?? this.line,
      field: field ?? this.field,
      bronze: bronze ?? this.bronze,
      bronzeSoft: bronzeSoft ?? this.bronzeSoft,
      pine: pine ?? this.pine,
      pineSoft: pineSoft ?? this.pineSoft,
      clay: clay ?? this.clay,
      night: night ?? this.night,
    );
  }

  @override
  PaylixPalette lerp(ThemeExtension<PaylixPalette>? other, double t) {
    if (other is! PaylixPalette) return this;
    return PaylixPalette(
      canvas: Color.lerp(canvas, other.canvas, t)!,
      surface: Color.lerp(surface, other.surface, t)!,
      tint: Color.lerp(tint, other.tint, t)!,
      ink: Color.lerp(ink, other.ink, t)!,
      inkSoft: Color.lerp(inkSoft, other.inkSoft, t)!,
      inkMute: Color.lerp(inkMute, other.inkMute, t)!,
      line: Color.lerp(line, other.line, t)!,
      field: Color.lerp(field, other.field, t)!,
      bronze: Color.lerp(bronze, other.bronze, t)!,
      bronzeSoft: Color.lerp(bronzeSoft, other.bronzeSoft, t)!,
      pine: Color.lerp(pine, other.pine, t)!,
      pineSoft: Color.lerp(pineSoft, other.pineSoft, t)!,
      clay: Color.lerp(clay, other.clay, t)!,
      night: Color.lerp(night, other.night, t)!,
    );
  }
}

extension PaylixColors on BuildContext {
  PaylixPalette get palette => Theme.of(this).extension<PaylixPalette>()!;
}

const lightPalette = PaylixPalette(
  canvas: Color(0xFFF6F5F0),
  surface: Color(0xFFFBFAF7),
  tint: Color(0xFFEFEEE8),
  ink: Color(0xFF24251F),
  inkSoft: Color(0xFF625F55),
  inkMute: Color(0xFF726F63),
  line: Color(0xFFE4E1D6),
  field: Color(0xFF918C7C),
  bronze: Color(0xFF8A6A42),
  bronzeSoft: Color(0xFFF0E7D8),
  pine: Color(0xFF3C5A46),
  pineSoft: Color(0xFFE5EBE2),
  clay: Color(0xFF94462F),
  night: Color(0xFF23241F),
);

const darkPalette = PaylixPalette(
  canvas: Color(0xFF1B1C18),
  surface: Color(0xFF232420),
  tint: Color(0xFF2A2B25),
  ink: Color(0xFFF3F0E7),
  inkSoft: Color(0xFFC2BEB1),
  inkMute: Color(0xFFA6A295),
  line: Color(0xFF36372F),
  field: Color(0xFF8A8674),
  bronze: Color(0xFFD8B98C),
  bronzeSoft: Color(0xFF3A342A),
  pine: Color(0xFFA8C4AE),
  pineSoft: Color(0xFF2A352D),
  clay: Color(0xFFE3A28B),
  night: Color(0xFF121310),
);

const _display = 'Fraunces';
const _text = 'InstrumentSans';

TextTheme _textTheme(PaylixPalette p) {
  return TextTheme(
    displayLarge: TextStyle(fontFamily: _display, fontSize: 46, height: 1.05, fontWeight: FontWeight.w400, letterSpacing: -0.6, color: p.ink),
    displayMedium: TextStyle(fontFamily: _display, fontSize: 38, height: 1.08, fontWeight: FontWeight.w400, letterSpacing: -0.5, color: p.ink),
    headlineMedium: TextStyle(fontFamily: _display, fontSize: 30, height: 1.15, fontWeight: FontWeight.w400, letterSpacing: -0.4, color: p.ink),
    headlineSmall: TextStyle(fontFamily: _display, fontSize: 24, height: 1.2, fontWeight: FontWeight.w500, letterSpacing: -0.3, color: p.ink),
    titleLarge: TextStyle(fontFamily: _text, fontSize: 20, height: 1.3, fontWeight: FontWeight.w600, color: p.ink),
    titleMedium: TextStyle(fontFamily: _text, fontSize: 17, height: 1.35, fontWeight: FontWeight.w600, color: p.ink),
    titleSmall: TextStyle(fontFamily: _text, fontSize: 15, height: 1.35, fontWeight: FontWeight.w600, color: p.ink),
    bodyLarge: TextStyle(fontFamily: _text, fontSize: 18, height: 1.55, color: p.ink),
    bodyMedium: TextStyle(fontFamily: _text, fontSize: 16, height: 1.55, color: p.ink),
    bodySmall: TextStyle(fontFamily: _text, fontSize: 14, height: 1.5, color: p.inkMute),
    labelLarge: TextStyle(fontFamily: _text, fontSize: 16, height: 1.2, fontWeight: FontWeight.w600, color: p.ink),
    labelMedium: TextStyle(fontFamily: _text, fontSize: 13, height: 1.3, fontWeight: FontWeight.w500, color: p.inkSoft),
    labelSmall: TextStyle(fontFamily: _text, fontSize: 12, height: 1.3, fontWeight: FontWeight.w500, color: p.inkMute),
  );
}

ThemeData _base(PaylixPalette p, Brightness brightness) {
  final scheme = ColorScheme(
    brightness: brightness,
    primary: p.ink,
    onPrimary: p.canvas,
    secondary: p.bronze,
    onSecondary: p.canvas,
    error: p.clay,
    onError: p.canvas,
    surface: p.surface,
    onSurface: p.ink,
    surfaceContainerHighest: p.tint,
    onSurfaceVariant: p.inkSoft,
    outline: p.field,
    outlineVariant: p.line,
    shadow: p.night,
    scrim: p.night,
    inverseSurface: p.ink,
    onInverseSurface: p.canvas,
    inversePrimary: p.bronze,
  );
  final text = _textTheme(p);
  return ThemeData(
    useMaterial3: true,
    brightness: brightness,
    colorScheme: scheme,
    scaffoldBackgroundColor: p.canvas,
    canvasColor: p.canvas,
    fontFamily: _text,
    textTheme: text,
    primaryTextTheme: text,
    extensions: <ThemeExtension<dynamic>>[p],
    splashFactory: InkSparkle.splashFactory,
    appBarTheme: AppBarTheme(
      backgroundColor: p.canvas,
      surfaceTintColor: Colors.transparent,
      foregroundColor: p.ink,
      elevation: 0,
      scrolledUnderElevation: 0,
      centerTitle: false,
      toolbarHeight: 62,
      titleTextStyle: text.titleLarge,
      systemOverlayStyle: brightness == Brightness.dark ? SystemUiOverlayStyle.light : SystemUiOverlayStyle.dark,
    ),
    dividerTheme: DividerThemeData(color: p.line, thickness: 1, space: 1),
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(
        backgroundColor: p.ink,
        foregroundColor: p.canvas,
        disabledBackgroundColor: p.ink.withValues(alpha: 0.3),
        disabledForegroundColor: p.canvas.withValues(alpha: 0.7),
        minimumSize: const Size.fromHeight(54),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(14)),
        textStyle: const TextStyle(fontFamily: _text, fontSize: 16, fontWeight: FontWeight.w600),
      ),
    ),
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: OutlinedButton.styleFrom(
        foregroundColor: p.ink,
        side: BorderSide(color: p.line),
        minimumSize: const Size.fromHeight(52),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(14)),
        textStyle: const TextStyle(fontFamily: _text, fontSize: 16, fontWeight: FontWeight.w600),
      ),
    ),
    textButtonTheme: TextButtonThemeData(
      style: TextButton.styleFrom(
        foregroundColor: p.bronze,
        minimumSize: const Size(48, 48),
        textStyle: const TextStyle(fontFamily: _text, fontSize: 15, fontWeight: FontWeight.w600),
      ),
    ),
    inputDecorationTheme: InputDecorationTheme(
      filled: true,
      fillColor: p.surface,
      contentPadding: const EdgeInsets.symmetric(horizontal: 16, vertical: 16),
      hintStyle: TextStyle(color: p.inkMute, fontFamily: _text, fontSize: 16),
      labelStyle: TextStyle(color: p.inkMute, fontFamily: _text, fontSize: 15),
      floatingLabelStyle: TextStyle(color: p.ink, fontFamily: _text, fontSize: 14, fontWeight: FontWeight.w500),
      enabledBorder: OutlineInputBorder(borderRadius: BorderRadius.circular(14), borderSide: BorderSide(color: p.line)),
      focusedBorder: OutlineInputBorder(borderRadius: BorderRadius.circular(14), borderSide: BorderSide(color: p.bronze, width: 1.6)),
      errorBorder: OutlineInputBorder(borderRadius: BorderRadius.circular(14), borderSide: BorderSide(color: p.clay)),
      focusedErrorBorder: OutlineInputBorder(borderRadius: BorderRadius.circular(14), borderSide: BorderSide(color: p.clay, width: 1.6)),
      errorStyle: TextStyle(color: p.clay, fontFamily: _text, fontSize: 13),
    ),
    checkboxTheme: CheckboxThemeData(
      fillColor: WidgetStateProperty.resolveWith((states) => states.contains(WidgetState.selected) ? p.pine : Colors.transparent),
      checkColor: WidgetStatePropertyAll(p.canvas),
      side: BorderSide(color: p.field, width: 1.4),
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(5)),
    ),
    switchTheme: SwitchThemeData(
      thumbColor: WidgetStateProperty.resolveWith((states) => states.contains(WidgetState.selected) ? p.canvas : p.inkMute),
      trackColor: WidgetStateProperty.resolveWith((states) => states.contains(WidgetState.selected) ? p.pine : p.line),
      trackOutlineColor: const WidgetStatePropertyAll(Colors.transparent),
    ),
    snackBarTheme: SnackBarThemeData(
      backgroundColor: p.ink,
      contentTextStyle: TextStyle(fontFamily: _text, fontSize: 15, color: p.canvas),
      behavior: SnackBarBehavior.floating,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
      insetPadding: const EdgeInsets.all(16),
    ),
    dialogTheme: DialogThemeData(
      backgroundColor: p.surface,
      surfaceTintColor: Colors.transparent,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(20), side: BorderSide(color: p.line)),
      titleTextStyle: text.headlineSmall,
      contentTextStyle: TextStyle(fontFamily: _text, fontSize: 16, height: 1.55, color: p.inkSoft),
    ),
    pageTransitionsTheme: const PageTransitionsTheme(
      builders: {
        TargetPlatform.android: _SoftPageTransition(),
        TargetPlatform.iOS: _SoftPageTransition(),
      },
    ),
  );
}

ThemeData paylixTheme() => _base(lightPalette, Brightness.light);

ThemeData paylixDarkTheme() => _base(darkPalette, Brightness.dark);

class _SoftPageTransition extends PageTransitionsBuilder {
  const _SoftPageTransition();

  @override
  Widget buildTransitions<T>(
    PageRoute<T> route,
    BuildContext context,
    Animation<double> animation,
    Animation<double> secondaryAnimation,
    Widget child,
  ) {
    if (MediaQuery.disableAnimationsOf(context)) return child;
    final curved = CurvedAnimation(parent: animation, curve: Curves.easeOutCubic, reverseCurve: Curves.easeInCubic);
    return FadeTransition(
      opacity: curved,
      child: SlideTransition(
        position: Tween<Offset>(begin: const Offset(0.035, 0), end: Offset.zero).animate(curved),
        child: child,
      ),
    );
  }
}
