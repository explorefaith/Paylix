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
      _notice = 'Code scanned. Check your phone name, then pair.';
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
    return Scaffold(
      appBar: AppBar(
        title: const Text('Pair this phone', maxLines: 1, overflow: TextOverflow.ellipsis),
      ),
      body: SafeArea(
        child: SingleChildScrollView(
          padding: const EdgeInsets.fromLTRB(24, 8, 24, 40),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              const Text('Scan the one-time code from your Paylix dashboard. It expires after five minutes.'),
              const SizedBox(height: 24),
              Container(
                decoration: BoxDecoration(border: Border.all(color: ruled), color: soft),
                clipBehavior: Clip.antiAlias,
                child: _cameraAllowed == null
                    ? const SizedBox(height: 260, child: Center(child: CircularProgressIndicator()))
                    : _cameraAllowed!
                        ? SizedBox(
                            height: 260,
                            child: MobileScanner(controller: _scanner, onDetect: _detected),
                          )
                        : Center(
                            child: Padding(
                              padding: const EdgeInsets.all(24),
                              child: Column(
                                mainAxisSize: MainAxisSize.min,
                                children: [
                                  const Text('Camera access is off. You can allow it, or type the code below.'),
                                  const SizedBox(height: 16),
                                  OutlinedButton(onPressed: _requestCamera, child: const Text('Allow camera')),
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
              const SizedBox(height: 16),
              TextField(
                controller: _code,
                keyboardType: TextInputType.number,
                maxLength: 8,
                decoration: const InputDecoration(labelText: 'Pairing code', counterText: '', hintText: '12345678'),
              ),
              if (_notice != null) ...[
                const SizedBox(height: 8),
                Text(_notice!, style: const TextStyle(color: verified)),
              ],
              if (_error != null) ...[
                const SizedBox(height: 8),
                Text(_error!, style: const TextStyle(color: margin)),
              ],
              const SizedBox(height: 24),
              FilledButton(
                onPressed: _busy ? null : _pair,
                child: Text(_busy ? 'Pairing...' : 'Pair phone'),
              ),
              const SizedBox(height: 16),
              Text(
                'Pairing returns a device secret. The app uses it to sign every message upload. You can revoke this phone from the dashboard.',
                style: Theme.of(context).textTheme.bodySmall,
              ),
            ],
          ),
        ),
      ),
    );
  }
}
