import 'package:flutter/material.dart';

import 'screens/root_screen.dart';
import 'theme.dart';

void main() {
  WidgetsFlutterBinding.ensureInitialized();
  runApp(const PaylixApp());
}

class PaylixApp extends StatelessWidget {
  const PaylixApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'Paylix',
      debugShowCheckedModeBanner: false,
      theme: paylixTheme(),
      darkTheme: paylixDarkTheme(),
      themeMode: ThemeMode.system,
      home: const RootScreen(),
    );
  }
}
