import 'package:flutter/material.dart';
import 'package:mobile_scanner/mobile_scanner.dart';

import '../config.dart';
import '../models/device_config.dart';
import '../services/api_client.dart';
import '../services/device_channel.dart';
import '../services/secure_config.dart';
import '../theme.dart';

class PairingScreen extends StatefulWidget {
  const PairingScreen({super.key});

  @override
  State<PairingScreen> createState() => _PairingScreenState();
}

class _PairingScreenState extends State<PairingScreen> {
  final _code = TextEditingController();
  final _name = TextEditingController(text: 'My phone');
  final _scanner = MobileScannerController();
  bool? _cameraAllowed;
  bool _busy = false;
  String? _error;
  String? _notice;

  @override
  void initState() {
    super.initState();
    _checkCamera();
  }

  @override
  void dispose() {
    _code.dispose();
    _name.dispose();
    _scanner.dispose();
    super.dispose();
  }

  Future<void> _checkCamera() async {
    try {
      final permissions = await DeviceChannel.permissions();
      if (!mounted) return;
      setState(() => _cameraAllowed = permissions.camera);
    } catch (_) {
      if (!mounted) return;
      setState(() {
        _cameraAllowed = false;
        _error = 'Could not read the camera permission.';
      });
    }
  }

  Future<void> _requestCamera() async {
    try {
      await DeviceChannel.requestPermissions(camera: true);
    } catch (_) {
      if (mounted) setState(() => _error = 'The camera permission request did not complete.');
      return;
    }
    await _checkCamera();
  }

  void _detected(BarcodeCapture capture) {
    if (_busy || capture.barcodes.isEmpty) return;
    final raw = capture.barcodes.first.rawValue;
    if (raw == null) return;
    final match = RegExp(r'\d{8}').firstMatch(raw);
    if (match == null) return;
    setState(() {
      _code.text = match.group(0)!;
      _notice = 'Code scanned. Check the phone name, then pair.';
    });
    _scanner.stop();
  }

  bool _serverAllowed(String value) {
    final uri = Uri.tryParse(value);
    if (uri == null || !uri.hasAuthority) return false;
    if (uri.scheme == 'https') return true;
    return uri.scheme == 'http' && (uri.host == '10.0.2.2' || uri.host == 'localhost' || uri.host == '127.0.0.1');
  }

  Future<void> _pair() async {
    final code = _code.text.trim();
    final name = _name.text.trim();
    if (!RegExp(r'^\d{8}$').hasMatch(code)) {
      setState(() => _error = 'Enter the 8-digit pairing code.');
      return;
    }
    if (name.isEmpty || name.length > 60) {
      setState(() => _error = 'Use a phone name between 1 and 60 characters.');
      return;
    }
    if (!_serverAllowed(apiBaseUrl)) {
      setState(() => _error = 'The configured Paylix server must use HTTPS.');
      return;
    }
    setState(() {
      _busy = true;
      _error = null;
      _notice = null;
    });
    try {
      final client = ApiClient(baseUrl: apiBaseUrl);
      final result = await client.pair(code, name);
      final preview = DeviceConfig(
        serverUrl: apiBaseUrl,
        deviceId: result.deviceId,
        secret: result.secret,
        deviceName: name,
        senderIds: const [],
      );
      List<String> senderIds = const [];
      String? senderWarning;
      try {
        final senders = await client.senders(preview);
        senderIds = senders.map((sender) => sender.key).toList(growable: false);
      } on ApiException {
        senderWarning = 'The phone paired, but the sender allowlist could not load. Open Manage allowed senders to try again.';
      }
      final config = preview.copyWith(senderIds: senderIds);
      await SecureConfig.save(config);
      await DeviceChannel.configure(config);
      if (!mounted) return;
      if (senderWarning != null) {
        await showDialog<void>(
          context: context,
          builder: (context) => AlertDialog(
            title: const Text('Paired with a warning'),
            content: Text(senderWarning!),
            actions: [
              TextButton(onPressed: () => Navigator.pop(context), child: const Text('Continue')),
            ],
          ),
        );
        if (!mounted) return;
      }
      Navigator.of(context).pop(config);
    } catch (error) {
      if (!mounted) return;
      setState(() => _error = error is ApiException ? error.message : 'Could not pair this phone. Check the server connection.');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    return Scaffold(
      appBar: AppBar(title: const Text('Pair this phone')),
      body: SafeArea(
        child: SingleChildScrollView(
          padding: const EdgeInsets.fromLTRB(22, 4, 22, 32),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                'Connect this phone\nto your store.',
                style: MediaQuery.sizeOf(context).width < 360
                    ? Theme.of(context).textTheme.headlineMedium
                    : Theme.of(context).textTheme.displayMedium,
              ),
              const SizedBox(height: 12),
              Text(
                'Scan or type the one-time code from your Paylix dashboard. It expires after five minutes.',
                style: Theme.of(context).textTheme.bodyMedium?.copyWith(color: palette.inkSoft),
              ),
              const SizedBox(height: 22),
              ClipRRect(
                borderRadius: BorderRadius.circular(18),
                child: Container(
                  constraints: const BoxConstraints(minHeight: 220),
                  decoration: BoxDecoration(
                    color: palette.tint,
                    border: Border.all(color: palette.line),
                    borderRadius: BorderRadius.circular(18),
                  ),
                  child: _cameraAllowed == null
                      ? const SizedBox(height: 220, child: Center(child: CircularProgressIndicator()))
                      : _cameraAllowed!
                          ? SizedBox(
                              height: 240,
                              child: Stack(
                                fit: StackFit.expand,
                                children: [
                                  MobileScanner(controller: _scanner, onDetect: _detected),
                                  IgnorePointer(
                                    child: Center(
                                      child: Container(
                                        width: 150,
                                        height: 150,
                                        decoration: BoxDecoration(
                                          border: Border.all(color: Colors.white.withValues(alpha: 0.85), width: 2),
                                          borderRadius: BorderRadius.circular(20),
                                        ),
                                      ),
                                    ),
                                  ),
                                ],
                              ),
                            )
                          : Padding(
                              padding: const EdgeInsets.all(24),
                              child: Column(
                                mainAxisSize: MainAxisSize.min,
                                mainAxisAlignment: MainAxisAlignment.center,
                                children: [
                                  Icon(Icons.no_photography_outlined, color: palette.inkMute, size: 26),
                                  const SizedBox(height: 12),
                                  Text(
                                    'Camera access is off. You can allow it, or type the code below.',
                                    textAlign: TextAlign.center,
                                    style: Theme.of(context).textTheme.bodyMedium?.copyWith(color: palette.inkSoft),
                                  ),
                                  const SizedBox(height: 14),
                                  OutlinedButton(
                                    onPressed: _requestCamera,
                                    style: OutlinedButton.styleFrom(minimumSize: const Size(180, 46)),
                                    child: const Text('Allow camera'),
                                  ),
                                ],
                              ),
                            ),
                ),
              ),
              const SizedBox(height: 24),
              TextField(
                controller: _name,
                maxLength: 60,
                textCapitalization: TextCapitalization.words,
                decoration: const InputDecoration(labelText: 'Phone name', counterText: ''),
              ),
              const SizedBox(height: 12),
              TextField(
                controller: _code,
                keyboardType: TextInputType.number,
                maxLength: 8,
                style: Theme.of(context).textTheme.titleLarge?.copyWith(letterSpacing: 3),
                decoration: const InputDecoration(labelText: 'Pairing code', counterText: '', hintText: '12345678'),
              ),
              if (_notice != null)
                Padding(
                  padding: const EdgeInsets.only(top: 10),
                  child: Text(_notice!, style: TextStyle(color: palette.pine)),
                ),
              if (_error != null)
                Padding(
                  padding: const EdgeInsets.only(top: 10),
                  child: Text(_error!, style: TextStyle(color: palette.clay)),
                ),
              const SizedBox(height: 22),
              FilledButton(
                onPressed: _busy ? null : _pair,
                child: Text(_busy ? 'Pairing…' : 'Pair phone'),
              ),
              const SizedBox(height: 16),
              Text(
                'Pairing gives this phone a device secret. The app signs every upload with it. You can revoke this phone from the dashboard.',
                style: Theme.of(context).textTheme.bodySmall,
              ),
            ],
          ),
        ),
      ),
    );
  }
}
