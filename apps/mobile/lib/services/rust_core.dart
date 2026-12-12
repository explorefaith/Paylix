import 'dart:convert';
import 'dart:ffi';

import 'package:ffi/ffi.dart';

/// Dart FFI bridge to the Rust core (libpaylix_core).
/// Flutter stays thin: parsing, signing and uploads run in Rust.
class RustCore {
  RustCore._();

  static final RustCore instance = RustCore._();

  DynamicLibrary? _lib;

  DynamicLibrary get lib {
    _lib ??= DynamicLibrary.open('libpaylix_core.so');
    return _lib!;
  }

  bool get available {
    try {
      return ping() == 'ok';
    } catch (_) {
      return false;
    }
  }

  String _callString(
    Pointer<Utf8> Function(Pointer<Utf8>) fn,
    String arg,
  ) {
    final input = arg.toNativeUtf8();
    final output = fn(input);
    final result = output.toDartString();
    StringFree.free(output);
    malloc.free(input);
    return result;
  }

  String ping() {
    final fn = lib
        .lookup<NativeFunction<Pointer<Utf8> Function()>>('paylix_ping')
        .asFunction<Pointer<Utf8> Function()>();
    final output = fn();
    final result = output.toDartString();
    StringFree.free(output);
    return result;
  }

  Map<String, dynamic> parse(String body) {
    final fn = lib
        .lookup<NativeFunction<Pointer<Utf8> Function(Pointer<Utf8>)>>(
            'paylix_parse')
        .asFunction<Pointer<Utf8> Function(Pointer<Utf8>)>();
    final result = _callString(fn, body);
    final decoded = jsonDecode(result);
    return decoded is Map<String, dynamic> ? decoded : <String, dynamic>{};
  }
}

/// Rust allocated the returned string; the matching free function is in
/// the Rust core. Dart cannot call it for every signature shape here,
/// so we keep a tiny leak-free path via paylix_free_string.
class StringFree {
  static DynamicLibrary? _lib;

  static void free(Pointer<Utf8> ptr) {
    try {
      _lib ??= DynamicLibrary.open('libpaylix_core.so');
      final fn = _lib!
          .lookup<NativeFunction<Void Function(Pointer<Utf8>)>>(
              'paylix_free_string')
          .asFunction<void Function(Pointer<Utf8>)>();
      fn(ptr);
    } catch (_) {
      // If the free symbol is missing the string stays leaked for this
      // one call; better than crashing the UI.
    }
  }
}
