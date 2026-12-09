import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:paylix_mobile/models/device_config.dart';
import 'package:paylix_mobile/screens/onboarding_screen.dart';
import 'package:paylix_mobile/screens/pairing_screen.dart';
import 'package:paylix_mobile/screens/status_screen.dart';
import 'package:paylix_mobile/theme.dart';

const channel = MethodChannel('bd.paylix/device');

const config = DeviceConfig(
  serverUrl: 'https://paylix.example.com',
  deviceId: 'device-1',
  secret: 'secret',
  deviceName: 'Counter phone',
  senderIds: ['bkash:bKash'],
);

void mockChannel({bool running = true, bool allowed = false}) {
  var state = running;
  TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger.setMockMethodCallHandler(
    channel,
    (call) async {
      switch (call.method) {
        case 'permissions':
          return <String, bool>{'sms': allowed, 'notifications': allowed, 'camera': false};
        case 'status':
          return <String, dynamic>{'running': state, 'queued': 2};
        case 'pause':
          state = false;
          return null;
        case 'resume':
          state = true;
          return null;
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
        await tester.pump();
        await tester.pump(const Duration(milliseconds: 100));
        expect(tester.takeException(), isNull);
        expect(find.text('Read payments,\nnot people.'), findsOneWidget);

        expect(find.text('Not allowed'), findsNWidgets(2));
        await tester.scrollUntilVisible(find.text('Open app settings'), 200, scrollable: find.byType(Scrollable).first);
        await tester.tap(find.text('Open app settings'));
        await tester.pump();
        expect(tester.takeException(), isNull);

        mockChannel(allowed: true);
        await tester.pumpWidget(const SizedBox());
        await tester.pump();
        await tester.pumpWidget(wrap(OnboardingScreen(onPaired: (_) {}), size, scale));
        await tester.pump();
        await tester.pump(const Duration(milliseconds: 100));
        await tester.scrollUntilVisible(find.text('Pair this phone'), 200, scrollable: find.byType(Scrollable).first);
        await tester.tap(find.text('Pair this phone'));
        await tester.pump();
        await tester.pump(const Duration(milliseconds: 300));
        expect(tester.takeException(), isNull);
        expect(find.text('Scan the one-time code from your Paylix dashboard. It expires after five minutes.'), findsOneWidget);
      });

      testWidgets('pairing $size scale $scale', (tester) async {
        mockChannel();
        setScreen(tester, size);
        await tester.pumpWidget(wrap(const PairingScreen(), size, scale));
        await tester.pump();
        await tester.pump(const Duration(milliseconds: 100));
        expect(tester.takeException(), isNull);
        expect(find.text('Allow camera'), findsOneWidget);

        await tester.scrollUntilVisible(find.text('Pair phone'), 200, scrollable: find.byType(Scrollable).first);
        await tester.tap(find.text('Pair phone'));
        await tester.pump();
        expect(tester.takeException(), isNull);
        expect(find.text('Enter the 8-digit pairing code.'), findsOneWidget);
      });

      testWidgets('status $size scale $scale', (tester) async {
        mockChannel(allowed: true);
        setScreen(tester, size);
        await tester.pumpWidget(wrap(StatusScreen(config: config, onDisconnected: () {}), size, scale));
        await tester.pump();
        await tester.pump(const Duration(milliseconds: 100));
        expect(tester.takeException(), isNull);
        expect(find.text('Forwarding is on.'), findsOneWidget);
        expect(find.text('Counter phone'), findsOneWidget);

        await tester.scrollUntilVisible(find.text('Pause forwarding'), 200, scrollable: find.byType(Scrollable).first);
        await tester.tap(find.text('Pause forwarding'));
        await tester.pump();
        await tester.pump(const Duration(milliseconds: 100));
        expect(tester.takeException(), isNull);
        expect(find.text('Resume forwarding'), findsOneWidget);

        await tester.pumpWidget(const SizedBox());
        await tester.pump(const Duration(seconds: 6));
      });
    }
  }
}
