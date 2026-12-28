import 'package:material_ui/material_ui.dart';

import '../api.dart';

mixin ScreenActions<T extends StatefulWidget> on State<T> {
  VoidCallback? get onUnauthorized => null;

  void toast(String text) {
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));
  }

  Future<void> runAction(Future<void> Function() action, {String? done}) async {
    if (!mounted) return;
    try {
      await action();
      if (done != null) toast(done);
    } on ApiException catch (e) {
      if (!mounted) return;
      if (e.status == 401 && onUnauthorized != null) {
        onUnauthorized!();
      } else {
        toast(e.message);
      }
    } catch (_) {
      toast('нет связи с сервером');
    }
  }
}

Future<bool> confirmAction(
  BuildContext context,
  String title,
  String text, {
  String confirm = 'Да',
  bool destructive = false,
}) async {
  return await showDialog<bool>(
        context: context,
        builder: (ctx) => AlertDialog(
          title: Text(title),
          content: Text(text),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(ctx, false),
              child: const Text('Отмена'),
            ),
            FilledButton(
              style: destructive
                  ? FilledButton.styleFrom(
                      backgroundColor: Theme.of(ctx).colorScheme.error,
                    )
                  : null,
              onPressed: () => Navigator.pop(ctx, true),
              child: Text(confirm),
            ),
          ],
        ),
      ) ??
      false;
}

class SectionCard extends StatelessWidget {
  const SectionCard(this.title, this.children, {super.key, this.bottom = 16});
  final String title;
  final List<Widget> children;
  final double bottom;

  @override
  Widget build(BuildContext context) => Card(
    margin: EdgeInsets.only(bottom: bottom),
    child: Padding(
      padding: const EdgeInsets.all(16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(title, style: Theme.of(context).textTheme.titleMedium),
          const SizedBox(height: 8),
          ...children,
        ],
      ),
    ),
  );
}

Widget sectionButton(String label, VoidCallback onPressed) => Padding(
  padding: const EdgeInsets.only(top: 12),
  child: Align(
    alignment: Alignment.centerLeft,
    child: FilledButton.tonal(onPressed: onPressed, child: Text(label)),
  ),
);
