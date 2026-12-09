import 'dart:convert';

import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import '../models/device_config.dart';

class SecureConfig {
  static const _key = 'paylix.device';
  static const _storage = FlutterSecureStorage(
    aOptions: AndroidOptions(encryptedSharedPreferences: true),
  );

  static Future<DeviceConfig?> load() async {
    final value = await _storage.read(key: _key);
    if (value == null) return null;
    return DeviceConfig.fromJson(jsonDecode(value) as Map<String, dynamic>);
  }

  static Future<void> save(DeviceConfig config) async {
    await _storage.write(key: _key, value: jsonEncode(config.toJson()));
  }

  static Future<void> clear() async {
    await _storage.delete(key: _key);
  }
}
