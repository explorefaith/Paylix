import 'dart:convert';
import 'dart:math';

import 'package:crypto/crypto.dart';
import 'package:http/http.dart' as http;

import '../models/allowed_sender.dart';
import '../models/device_config.dart';

class ApiException implements Exception {
  const ApiException(this.message);
  final String message;

  @override
  String toString() => message;
}

class PairResult {
  const PairResult({required this.deviceId, required this.secret});

  final String deviceId;
  final String secret;
}

class ApiClient {
  ApiClient({required this.baseUrl, http.Client? client}) : _client = client ?? http.Client();

  final String baseUrl;
  final http.Client _client;

  Uri _uri(String path) => Uri.parse('${baseUrl.replaceAll(RegExp(r'/$'), '')}$path');

  Future<PairResult> pair(String code, String deviceName) async {
    final response = await _client
        .post(
          _uri('/v1/pair'),
          headers: {'Content-Type': 'application/json'},
          body: jsonEncode({'code': code, 'device_name': deviceName}),
        )
        .timeout(const Duration(seconds: 15));
    final data = _decode(response);
    if (response.statusCode != 201) {
      throw ApiException(data['error'] as String? ?? 'Pairing failed.');
    }
    final device = data['device'] as Map<String, dynamic>;
    return PairResult(deviceId: device['id'] as String, secret: data['secret'] as String);
  }

  Future<List<AllowedSender>> senders(DeviceConfig config) async {
    final path = '/v1/device/senders';
    final headers = _deviceHeaders(config, 'GET', path, const <int>[]);
    final response = await _client.get(_uri(path), headers: headers).timeout(const Duration(seconds: 15));
    final data = _decode(response);
    if (response.statusCode != 200) {
      throw ApiException(data['error'] as String? ?? 'Could not load allowed senders.');
    }
    return (data['allowed_senders'] as List<dynamic>)
        .map((item) => AllowedSender.fromJson(item as Map<String, dynamic>))
        .toList(growable: false);
  }

  Map<String, String> _deviceHeaders(DeviceConfig config, String method, String path, List<int> body) {
    final timestamp = (DateTime.now().millisecondsSinceEpoch ~/ 1000).toString();
    final random = Random.secure();
    final nonce = base64UrlEncode(List<int>.generate(24, (_) => random.nextInt(256))).replaceAll('=', '');
    final bodyHash = sha256.convert(body).toString();
    final message = '${method.toUpperCase()}\n$path\n$timestamp\n$nonce\n$bodyHash';
    final signature = Hmac(sha256, utf8.encode(config.secret)).convert(utf8.encode(message)).toString();
    return {
      'X-Device-Id': config.deviceId,
      'X-Timestamp': timestamp,
      'X-Nonce': nonce,
      'X-Signature': signature,
      'Accept': 'application/json',
    };
  }

  Map<String, dynamic> _decode(http.Response response) {
    try {
      final value = jsonDecode(response.body);
      if (value is Map<String, dynamic>) return value;
    } on FormatException {
      throw ApiException('The server returned an invalid response.');
    }
    throw ApiException('The server returned an invalid response.');
  }
}
