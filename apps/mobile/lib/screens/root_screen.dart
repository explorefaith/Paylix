import 'package:flutter/material.dart';

import '../models/device_config.dart';
import '../services/secure_config.dart';
import '../theme.dart';
import '../widgets/ui.dart';
import 'app_shell.dart';
import 'onboarding_screen.dart';

class RootScreen extends StatefulWidget {
  const RootScreen({super.key});

  @override
  State<RootScreen> createState() => _RootScreenState();
}

class _RootScreenState extends State<RootScreen> {
  DeviceConfig? _config;
  bool _loading = true;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final config = await SecureConfig.load();
      if (!mounted) return;
      setState(() {
        _config = config;
        _loading = false;
      });
    } catch (_) {
      if (!mounted) return;
      setState(() {
        _loading = false;
        _error = 'Could not open the saved device configuration.';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    Widget body;
    if (_loading) {
      body = const _Splash();
    } else if (_error != null) {
      body = Center(
        child: Padding(
          padding: const EdgeInsets.all(24),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Text(_error!, textAlign: TextAlign.center, style: Theme.of(context).textTheme.bodyLarge),
              const SizedBox(height: 20),
              FilledButton(onPressed: _load, child: const Text('Try again')),
            ],
          ),
        ),
      );
    } else if (_config == null) {
      body = OnboardingScreen(onPaired: (config) => setState(() => _config = config));
    } else {
      body = AppShell(
        key: ValueKey(_config!.deviceId),
        config: _config!,
        onDisconnected: () => setState(() => _config = null),
      );
    }
    return Scaffold(
      backgroundColor: palette.canvas,
      body: AnimatedSwitcher(
        duration: const Duration(milliseconds: 320),
        switchInCurve: Curves.easeOutCubic,
        switchOutCurve: Curves.easeInCubic,
        child: body,
      ),
    );
  }
}

class _Splash extends StatelessWidget {
  const _Splash();

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    return Center(
      child: FadeSlideIn(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            PaylixMark(size: 58, color: palette.ink),
            const SizedBox(height: 16),
            Text('Paylix', style: Theme.of(context).textTheme.displayMedium),
            const SizedBox(height: 10),
            Text(
              'Payment verification, quietly done.',
              style: Theme.of(context).textTheme.bodySmall,
            ),
            const SizedBox(height: 28),
            SizedBox(
              width: 22,
              height: 22,
              child: CircularProgressIndicator(strokeWidth: 2, color: palette.bronze),
            ),
          ],
        ),
      ),
    );
  }
}
