import 'package:flutter/material.dart';

import '../theme.dart';
import '../widgets/ui.dart';

class AboutScreen extends StatelessWidget {
  const AboutScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    return Scaffold(
      appBar: AppBar(title: const Text('About Paylix')),
      body: SafeArea(
        child: ListView(
          padding: const EdgeInsets.fromLTRB(20, 4, 20, 32),
          children: [
            Center(
              child: Column(
                children: [
                  PaylixMark(size: 64, color: palette.ink),
                  const SizedBox(height: 14),
                  Text('Paylix', style: Theme.of(context).textTheme.displayMedium),
                  const SizedBox(height: 4),
                  Text('Version 0.1.0 · Early development', style: Theme.of(context).textTheme.bodySmall),
                ],
              ),
            ),
            const SizedBox(height: 28),
            Text(
              'Payment verification for sellers in Bangladesh. Paylix reads payment SMS from senders you choose, so your store can confirm an order without you checking your phone.',
              style: Theme.of(context).textTheme.bodyLarge?.copyWith(color: palette.inkSoft),
            ),
            const SizedBox(height: 24),
            Text('What this phone does', style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(height: 10),
            const _Point(text: 'Listens only to bKash and Nagad senders you allowed.'),
            const _Point(text: 'Drops OTP and PIN messages before any upload.'),
            const _Point(text: 'Keeps a signed, encrypted queue when the network drops.'),
            const _Point(text: 'Shows the forwarding result for every payment message.'),
            const SizedBox(height: 24),
            PaylixCard(
              color: palette.tint,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text('Independence', style: Theme.of(context).textTheme.titleSmall),
                  const SizedBox(height: 6),
                  Text(
                    'Paylix is independent and not affiliated with bKash or Nagad. It never holds or moves money, and a forwarded SMS is not proof of settlement by itself.',
                    style: Theme.of(context).textTheme.bodySmall,
                  ),
                ],
              ),
            ),
            const SizedBox(height: 20),
            Text(
              'Support and account details are on your Paylix dashboard. Revoking this phone there stops its uploads immediately.',
              style: Theme.of(context).textTheme.bodySmall,
            ),
            const SizedBox(height: 28),
            Divider(color: palette.line),
            const SizedBox(height: 14),
            Text(
              'Made for small shops that would rather serve the next customer.',
              style: Theme.of(context).textTheme.bodySmall,
              textAlign: TextAlign.center,
            ),
          ],
        ),
      ),
    );
  }
}

class _Point extends StatelessWidget {
  const _Point({required this.text});

  final String text;

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    return Padding(
      padding: const EdgeInsets.only(bottom: 10),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Padding(
            padding: const EdgeInsets.only(top: 3),
            child: Icon(Icons.check_rounded, size: 16, color: palette.pine),
          ),
          const SizedBox(width: 10),
          Expanded(child: Text(text, style: Theme.of(context).textTheme.bodyMedium)),
        ],
      ),
    );
  }
}
