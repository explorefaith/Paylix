import 'dart:async';

import 'package:flutter/foundation.dart';

import '../models/device_config.dart';
import '../models/payment_message.dart';
import 'device_channel.dart';

class DeviceState extends ChangeNotifier {
  DeviceState(this.config);

  DeviceConfig config;
  DeviceStatus? status;
  PermissionState? permissions;
  List<PaymentMessage> messages = const [];
  bool loading = true;
  bool busy = false;
  String? error;
  Timer? _timer;

  bool get running => status?.running == true;
  bool get permissionsReady => permissions?.sms == true && permissions?.notifications == true;
  int get queued => status?.queued ?? 0;

  List<PaymentMessage> get today {
    final now = DateTime.now();
    return messages.where((message) {
      final at = message.receivedAt;
      return at != null && at.year == now.year && at.month == now.month && at.day == now.day;
    }).toList(growable: false);
  }

  int get forwardedCount => messages.where((m) => m.state == PaymentState.forwarded).length;
  int get rejectedCount => messages.where((m) => m.state == PaymentState.rejected).length;

  List<PaymentMessage> get recent => messages.take(3).toList(growable: false);

  void start() {
    refresh();
    _timer?.cancel();
    _timer = Timer.periodic(const Duration(seconds: 12), (_) => refresh(silent: true));
  }

  Future<void> refresh({bool silent = false}) async {
    if (!silent) {
      loading = messages.isEmpty;
      notifyListeners();
    }
    try {
      final results = await Future.wait<dynamic>([
        DeviceChannel.status(),
        DeviceChannel.permissions(),
        DeviceChannel.messages(),
      ]);
      status = results[0] as DeviceStatus;
      permissions = results[1] as PermissionState;
      messages = results[2] as List<PaymentMessage>;
      error = null;
    } catch (_) {
      if (!silent) error = 'Could not read the phone state.';
    } finally {
      loading = false;
      notifyListeners();
    }
  }

  Future<void> toggleForwarding() async {
    if (busy) return;
    busy = true;
    notifyListeners();
    try {
      if (running) {
        await DeviceChannel.pause();
      } else {
        await DeviceChannel.resume();
      }
      await refresh(silent: true);
    } catch (_) {
      error = 'Could not change forwarding.';
    } finally {
      busy = false;
      notifyListeners();
    }
  }

  Future<bool> retryNow() async {
    if (busy) return false;
    busy = true;
    notifyListeners();
    try {
      final started = await DeviceChannel.retryNow();
      await refresh(silent: true);
      return started;
    } catch (_) {
      error = 'Could not start a retry.';
      return false;
    } finally {
      busy = false;
      notifyListeners();
    }
  }

  Future<void> clearHistory() async {
    await DeviceChannel.clearMessages();
    await refresh(silent: true);
  }

  void setSenderIds(List<String> ids) {
    config = config.copyWith(senderIds: ids);
    notifyListeners();
  }

  @override
  void dispose() {
    _timer?.cancel();
    super.dispose();
  }
}
