import 'package:flutter/material.dart';

import '../models/device_config.dart';
import '../services/secure_config.dart';
import 'onboarding_screen.dart';
import 'status_screen.dart';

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
    if (_loading) {
      return const Scaffold(body: Center(child: CircularProgressIndicator()));
    }
    if (_error != null) {
      return Scaffold(body: Center(child: Padding(padding: const EdgeInsets.all(24), child: Text(_error!))));
    }
    if (_config == null) {
      return OnboardingScreen(
        onPaired: (config) {
          setState(() => _config = config);
        },
      );
    }
    return StatusScreen(
      config: _config!,
      onDisconnected: () {
        setState(() => _config = null);
      },
    );
  }
}
