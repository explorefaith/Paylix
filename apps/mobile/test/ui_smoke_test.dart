import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:paylix_mobile/models/device_config.dart';
import 'package:paylix_mobile/screens/app_shell.dart';
import 'package:paylix_mobile/screens/onboarding_screen.dart';
import 'package:paylix_mobile/screens/pairing_screen.dart';
import 'package:paylix_mobile/screens/service_screen.dart';
import 'package:paylix_mobile/services/device_state.dart';
import 'package:paylix_mobile/theme.dart';

const channel = MethodChannel('bd.paylix/device');

const config = DeviceConfig(
  serverUrl: 'https://paylix.example.com',
  deviceId: 'device-1',
  secret: 'secret',
  deviceName: 'Counter phone',
  senderIds: ['bkash:bKash', 'nagad:Nagad'],
);

List<Map<String, Object?>> messages() {
  final now = DateTime.now();
  return [
    {
      'id': '1',
      'provider': 'bkash',
      'sender_id': 'bKash',
      'amount': '1250.00',
      'trx_id': 'TRX123456',
      'reference': 'Order 42',
      'received_at': now.toIso8601String(),
      'status': 'forwarded',
      'attempts': 0,
    },
    {
      'id': '2',
      'provider': 'nagad',
      'sender_id': 'Nagad',
      'amount': '500',
      'trx_id': 'NGD98765',
      'reference': null,
      'received_at': now.subtract(const Duration(hours: 1)).toIso8601String(),
      'status': 'waiting',
      'attempts': 1,
    },
  ];
}

void mockChannel({bool running = true, bool allowed = false, bool withMessages = true}) {
  var state = running;
  TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger.setMockMethodCallHandler(
    channel,
    (call) async {
      switch (call.method) {
        case 'permissions':
          return <String, bool>{'sms': allowed, 'notifications': allowed, 'camera': false};
        case 'status':
          return <String, dynamic>{'running': state, 'queued': 2};
        case 'messages':
          return withMessages ? messages() : <Map<String, Object?>>[];
        case 'pause':
          state = false;
          return null;
        case 'resume':
          state = true;
          return null;
        case 'retryNow':
          return true;
        case 'requestPermissions':
          return true;
        default:
          return null;
      }
    },
  );
}

Widget wrap(Widget child, Size size, double scale) {
  return MaterialApp(
    theme: paylixTheme(),
    home: child,
    builder: (context, content) {
      return MediaQuery(
        data: MediaQuery.of(context).copyWith(
          size: size,
          textScaler: TextScaler.linear(scale),
        ),
        child: content!,
      );
    },
  );
}

void setScreen(WidgetTester tester, Size size) {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
}

Future<void> settle(WidgetTester tester) async {
  await tester.pump();
  await tester.pump(const Duration(milliseconds: 500));
  await tester.pump(const Duration(milliseconds: 500));
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  const sizes = [
    Size(320, 568),
    Size(360, 800),
    Size(412, 915),
    Size(768, 1024),
  ];

  for (final size in sizes) {
    for (final scale in [1.0, 2.0]) {
      testWidgets('onboarding $size scale $scale', (tester) async {
        mockChannel();
        setScreen(tester, size);
        await tester.pumpWidget(wrap(OnboardingScreen(onPaired: (_) {}), size, scale));
        await settle(tester);
        expect(tester.takeException(), isNull);
        expect(find.text('Payments,\nverified at\nthe source.'), findsOneWidget);
        expect(find.text('Not allowed'), findsNWidgets(2));

        await tester.scrollUntilVisible(find.text('Open app settings'), 200, scrollable: find.byType(Scrollable).first);
        await tester.tap(find.text('Open app settings'));
        await tester.pump();

        mockChannel(allowed: true);
        await tester.pumpWidget(const SizedBox());
        await tester.pump();
        await tester.pumpWidget(wrap(OnboardingScreen(onPaired: (_) {}), size, scale));
        await settle(tester);
        expect(tester.takeException(), isNull);
        await tester.scrollUntilVisible(find.text('Pair this phone'), 200, scrollable: find.byType(Scrollable).first);
        await tester.tap(find.text('Pair this phone'));
        await settle(tester);
        expect(tester.takeException(), isNull);
        expect(find.text('Allow camera'), findsOneWidget);
      });

      testWidgets('pairing $size scale $scale', (tester) async {
        mockChannel();
        setScreen(tester, size);
        await tester.pumpWidget(wrap(const PairingScreen(), size, scale));
        await settle(tester);
        expect(tester.takeException(), isNull);
        expect(find.text('Allow camera'), findsOneWidget);

        await tester.scrollUntilVisible(find.text('Pair phone'), 200, scrollable: find.byType(Scrollable).first);
        await tester.tap(find.text('Pair phone'));
        await tester.pump();
        expect(tester.takeException(), isNull);
        expect(find.text('Enter the 8-digit pairing code.'), findsOneWidget);
      });
    }
  }

  testWidgets('home shows real payment activity', (tester) async {
    mockChannel(allowed: true);
    setScreen(tester, const Size(360, 800));
    await tester.pumpWidget(wrap(AppShell(config: config, onDisconnected: () {}), const Size(360, 800), 1));
    await settle(tester);
    expect(tester.takeException(), isNull);
    expect(find.text('Forwarding on'), findsOneWidget);
    expect(find.text('Counter phone'), findsOneWidget);
    expect(find.text('৳1,250.00'), findsOneWidget);
    expect(find.text('Forwarded'), findsWidgets);

    await tester.pumpWidget(const SizedBox());
  });

  testWidgets('messages tab filters and opens detail', (tester) async {
    mockChannel(allowed: true);
    setScreen(tester, const Size(390, 844));
    await tester.pumpWidget(wrap(AppShell(config: config, onDisconnected: () {}), const Size(390, 844), 1));
    await settle(tester);
    expect(tester.takeException(), isNull);

    await tester.tap(find.byIcon(Icons.chat_bubble_outline_rounded));
    await settle(tester);
    expect(tester.takeException(), isNull);
    expect(find.text('Search amount, TrxID or sender'), findsOneWidget);
    expect(find.text('2 payment messages on this phone'), findsOneWidget);

    await tester.tap(find.text('Nagad').first);
    await settle(tester);
    expect(tester.takeException(), isNull);
    expect(find.text('৳500.00'), findsOneWidget);
    expect(find.text('৳1,250.00'), findsNothing);

    await tester.tap(find.text('All').first);
    await settle(tester);
    await tester.tap(find.text('৳1,250.00'));
    await settle(tester);
    expect(tester.takeException(), isNull);
    expect(find.text('bKash message'), findsOneWidget);
    expect(find.text('TRX123456'), findsOneWidget);
    expect(find.text('Order 42'), findsOneWidget);

    await tester.pumpWidget(const SizedBox());
  });

  testWidgets('service screen is reachable from home', (tester) async {
    mockChannel(allowed: true);
    setScreen(tester, const Size(390, 844));
    await tester.pumpWidget(wrap(AppShell(config: config, onDisconnected: () {}), const Size(390, 844), 1));
    await settle(tester);

    await tester.tap(find.text('Manage').first);
    await settle(tester);
    expect(tester.takeException(), isNull);
    expect(find.text('Notifications & service'), findsOneWidget);
    expect(find.text('Retry waiting messages'), findsOneWidget);

    await tester.pumpWidget(const SizedBox());
  });

  testWidgets('message history keeps the state alive without a timer leak', (tester) async {
    mockChannel(allowed: true);
    final state = DeviceState(config);
    await state.refresh();
    setScreen(tester, const Size(390, 844));
    await tester.pumpWidget(wrap(ServiceScreen(state: state), const Size(390, 844), 1));
    await settle(tester);
    expect(tester.takeException(), isNull);
    await tester.pumpWidget(const SizedBox());
    await tester.pump();
    state.dispose();
  });
}
