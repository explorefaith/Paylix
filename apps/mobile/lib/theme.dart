import 'package:flutter/material.dart';

const paper = Color(0xFFFBFCFE);
const ink = Color(0xFF15213B);
const pen = Color(0xFF1D3AA8);
const ruled = Color(0xFFCFDAEC);
const margin = Color(0xFFC4475B);
const verified = Color(0xFF17704C);
const muted = Color(0xFF5D6A83);
const soft = Color(0xFFF4F7FC);
const field = Color(0xFF7C8AA3);

ThemeData paylixTheme() {
  const scheme = ColorScheme.light(
    primary: pen,
    onPrimary: paper,
    secondary: verified,
    onSecondary: paper,
    surface: paper,
    onSurface: ink,
    error: margin,
    onError: paper,
    outline: ruled,
  );
  return ThemeData(
    useMaterial3: true,
    colorScheme: scheme,
    scaffoldBackgroundColor: paper,
    fontFamily: 'EBGaramond',
    textTheme: const TextTheme(
      displaySmall: TextStyle(fontFamily: 'EBGaramond', fontSize: 42, height: 1.05, fontWeight: FontWeight.w500, color: ink),
      headlineMedium: TextStyle(fontFamily: 'EBGaramond', fontSize: 32, height: 1.15, fontWeight: FontWeight.w500, color: ink),
      titleLarge: TextStyle(fontFamily: 'EBGaramond', fontSize: 24, height: 1.25, fontWeight: FontWeight.w500, color: ink),
      titleMedium: TextStyle(fontFamily: 'EBGaramond', fontSize: 20, height: 1.3, fontWeight: FontWeight.w500, color: ink),
      bodyLarge: TextStyle(fontFamily: 'EBGaramond', fontSize: 19, height: 1.55, color: ink),
      bodyMedium: TextStyle(fontFamily: 'EBGaramond', fontSize: 17, height: 1.5, color: ink),
      bodySmall: TextStyle(fontFamily: 'EBGaramond', fontSize: 16, height: 1.5, color: muted),
      labelLarge: TextStyle(fontFamily: 'EBGaramond', fontSize: 17, fontWeight: FontWeight.w500, color: paper),
    ),
    appBarTheme: const AppBarTheme(
      backgroundColor: paper,
      foregroundColor: ink,
      elevation: 0,
      scrolledUnderElevation: 0,
      centerTitle: false,
      toolbarHeight: 72,
    ),
    inputDecorationTheme: const InputDecorationTheme(
      filled: true,
      fillColor: paper,
      contentPadding: EdgeInsets.symmetric(horizontal: 12, vertical: 14),
      enabledBorder: OutlineInputBorder(borderSide: BorderSide(color: field), borderRadius: BorderRadius.all(Radius.circular(2))),
      focusedBorder: OutlineInputBorder(borderSide: BorderSide(color: pen, width: 2), borderRadius: BorderRadius.all(Radius.circular(2))),
      errorBorder: OutlineInputBorder(borderSide: BorderSide(color: margin), borderRadius: BorderRadius.all(Radius.circular(2))),
      labelStyle: TextStyle(color: muted),
      hintStyle: TextStyle(color: muted),
    ),
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(
        backgroundColor: pen,
        foregroundColor: paper,
        minimumSize: const Size.fromHeight(54),
        shape: const RoundedRectangleBorder(borderRadius: BorderRadius.all(Radius.circular(2))),
        textStyle: const TextStyle(fontFamily: 'EBGaramond', fontSize: 18),
      ),
    ),
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: OutlinedButton.styleFrom(
        foregroundColor: ink,
        side: const BorderSide(color: field),
        minimumSize: const Size.fromHeight(52),
        shape: const RoundedRectangleBorder(borderRadius: BorderRadius.all(Radius.circular(2))),
        textStyle: const TextStyle(fontFamily: 'EBGaramond', fontSize: 17),
      ),
    ),
    dividerTheme: const DividerThemeData(color: ruled, thickness: 1, space: 1),
    checkboxTheme: CheckboxThemeData(
      fillColor: WidgetStateProperty.resolveWith((states) => states.contains(WidgetState.selected) ? pen : Colors.transparent),
      side: const BorderSide(color: muted),
    ),
  );
}
