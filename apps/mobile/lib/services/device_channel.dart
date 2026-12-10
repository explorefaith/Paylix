import 'package:flutter/services.dart';

import '../models/device_config.dart';
import '../models/payment_message.dart';

class DeviceStatus {
  const DeviceStatus({required this.running, required this.queued});

  final bool running;
  final int queued;

  factory DeviceStatus.fromMap(Map<dynamic, dynamic> map) {
    return DeviceStatus(
      running: map['running'] as bool? ?? false,
      queued: map['queued'] as int? ?? 0,
    );
  }
}

class PermissionState {
  const PermissionState({required this.sms, required this.notifications, required this.camera});

  final bool sms;
  final bool notifications;
  final bool camera;

  factory PermissionState.fromMap(Map<dynamic, dynamic> map) {
    return PermissionState(
      sms: map['sms'] as bool? ?? false,
      notifications: map['notifications'] as bool? ?? false,
      camera: map['camera'] as bool? ?? false,
    );
  }
}

class DeviceChannel {
  static const _channel = MethodChannel('bd.paylix/device');

  static Future<void> configure(DeviceConfig config) async {
    await _channel.invokeMethod<void>('configure', {
      'server_url': config.serverUrl,
      'device_id': config.deviceId,
      'secret': config.secret,
      'senders': config.senderIds,
    });
  }

  static Future<void> setSenders(List<String> senders) async {
    await _channel.invokeMethod<void>('setSenders', {'senders': senders});
  }

  static Future<DeviceStatus> status() async {
    final value = await _channel.invokeMapMethod<dynamic, dynamic>('status');
    return DeviceStatus.fromMap(value ?? <dynamic, dynamic>{});
  }

  static Future<void> pause() async {
    await _channel.invokeMethod<void>('pause');
  }

  static Future<void> resume() async {
    await _channel.invokeMethod<void>('resume');
  }

  static Future<void> disconnect() async {
    await _channel.invokeMethod<void>('disconnect');
  }

  static Future<PermissionState> permissions() async {
    final value = await _channel.invokeMapMethod<dynamic, dynamic>('permissions');
    return PermissionState.fromMap(value ?? <dynamic, dynamic>{});
  }

  static Future<bool> requestPermissions({bool camera = false}) async {
    final granted = await _channel.invokeMethod<bool>('requestPermissions', {'camera': camera});
    return granted ?? false;
  }

  static Future<void> openSettings() async {
    await _channel.invokeMethod<void>('openSettings');
  }

  static Future<List<PaymentMessage>> messages() async {
    final value = await _channel.invokeListMethod<dynamic>('messages') ?? const [];
    return value
        .whereType<Map<dynamic, dynamic>>()
        .map(PaymentMessage.fromMap)
        .toList(growable: false);
  }

  static Future<void> clearMessages() async {
    await _channel.invokeMethod<void>('clearMessages');
  }

  static Future<bool> retryNow() async {
    final value = await _channel.invokeMethod<bool>('retryNow');
    return value ?? false;
  }
}
