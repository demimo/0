import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:frontend/api.dart';
import 'package:frontend/app.dart';
import 'package:frontend/widgets/new_task_dialog.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:material_ui/material_ui.dart';

void main() {
  Future<void> start(
    WidgetTester tester, {
    ValueChanged<ThemeMode>? theme,
    List<Map<String, dynamic>> companies = const [],
  }) async {
    final notes = <Map<String, dynamic>>[];
    final api = Api(
      MockClient((r) async {
        final path = r.url.path;
        Object result = [];
        if (path == '/me' || path == '/me/profile') {
          result = {'id': 1};
        } else if (path == '/companies') {
          result = companies;
        } else if (path == '/me/notes' && r.method == 'POST') {
          notes.add({
            'id': notes.length + 1,
            'title': 'Untitled-${notes.length + 1}',
            'content': '',
            'updated_at': '2026-01-01T12:00:00Z',
          });
          result = notes.last;
        } else if (path.startsWith('/me/notes/')) {
          final note = notes[int.parse(r.url.pathSegments.last) - 1];
          if (r.method == 'PUT') note.addAll(jsonDecode(r.body));
          result = note;
        }
        return http.Response.bytes(utf8.encode(jsonEncode(result)), 200);
      }),
      'http://localhost',
    );
    await tester.pumpWidget(App(api: api, onThemeChanged: theme));
    await tester.pumpAndSettle();
  }

  Future<void> alt(WidgetTester tester, LogicalKeyboardKey key) async {
    await tester.sendKeyDownEvent(LogicalKeyboardKey.altLeft);
    await tester.sendKeyEvent(key);
    await tester.sendKeyUpEvent(LogicalKeyboardKey.altLeft);
    await tester.pumpAndSettle();
  }

  testWidgets(
    'Двойной щелчок, автофокус, автосохранение и повторное открытие',
    (tester) async {
      await start(tester);
      const point = Offset(230, 90);
      await tester.tapAt(point);
      await tester.pump(const Duration(milliseconds: 90));
      await tester.tapAt(point);
      await tester.pumpAndSettle();
      final editor = find.byKey(const ValueKey('note-editor'));
      expect(tester.widget<TextField>(editor).focusNode!.hasFocus, isTrue);
      expect(find.text('Untitled-1'), findsWidgets);
      await tester.enterText(editor, 'Текст 📝');
      await tester.pump(const Duration(milliseconds: 600));
      await tester.pumpAndSettle();
      expect(find.text('Сохранено'), findsOneWidget);
      await alt(tester, LogicalKeyboardKey.keyN);
      expect(find.text('Untitled-2'), findsWidgets);
      await tester.tap(find.text('Untitled-1'));
      await tester.pumpAndSettle();
      expect(tester.widget<TextField>(editor).controller!.text, 'Текст 📝');
      await tester.sendKeyEvent(LogicalKeyboardKey.escape);
      await tester.pumpAndSettle();
      expect(find.byKey(const ValueKey('resize')), findsNothing);
      expect(tester.widget<TextField>(editor).controller!.text, 'Текст 📝');
    },
  );

  testWidgets('Горячие клавиши, изменение ширины и смена темы', (tester) async {
    ThemeMode? mode;
    await start(tester, theme: (value) => mode = value);
    expect(find.text('Задачи'), findsNothing);
    expect(find.byTooltip('Задачи (Alt+2)'), findsOneWidget);
    await alt(tester, LogicalKeyboardKey.digit2);
    expect(find.text('Задачи'), findsOneWidget);
    final divider = find.byKey(const ValueKey('resize'));
    final startX = tester.getCenter(divider).dx;
    await tester.drag(divider, const Offset(-70, 0));
    await tester.pumpAndSettle();
    expect(tester.getCenter(divider).dx, lessThan(startX));
    await alt(tester, LogicalKeyboardKey.keyT);
    await tester.tap(find.text('Тёмная'));
    await tester.pumpAndSettle();
    expect(mode, ThemeMode.dark);
    expect(Theme.of(tester.element(divider)).brightness, Brightness.dark);
    await tester.binding.setSurfaceSize(const Size(390, 660));
    addTearDown(() => tester.binding.setSurfaceSize(null));
    await tester.pumpAndSettle();
    expect(divider, findsNothing);
    expect(find.text('Задачи'), findsOneWidget);
    await alt(tester, LogicalKeyboardKey.keyN);
    expect(find.byKey(const ValueKey('note-editor')), findsOneWidget);
  });

  testWidgets('Esc одновременно закрывает диалог и вложенный список', (
    tester,
  ) async {
    await start(tester);
    final context = tester.element(find.text('Рабочий стол'));
    final result = showNewTaskDialog(context, members: {1: 'Анна'});
    await tester.pumpAndSettle();
    await tester.tap(find.byType(DropdownButtonFormField<int>));
    await tester.pumpAndSettle();
    expect(find.text('Анна'), findsWidgets);
    await tester.sendKeyEvent(LogicalKeyboardKey.escape);
    await tester.pumpAndSettle();
    expect(find.byType(AlertDialog), findsNothing);
    expect(find.text('Анна'), findsNothing);
    expect(await result, isNull);
    expect(find.text('Рабочий стол'), findsOneWidget);
  });

  testWidgets('Выбор списка задач с клавиатуры в узкой панели', (tester) async {
    const name = 'Лаборатория цифровых технологий и разработки';
    await start(
      tester,
      companies: [
        {'id': 7, 'name': name},
      ],
    );
    await alt(tester, LogicalKeyboardKey.digit2);
    await tester.drag(
      find.byKey(const ValueKey('resize')),
      const Offset(-200, 0),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.text('Личные'));
    await tester.pumpAndSettle();
    await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
    await tester.pumpAndSettle();
    await tester.sendKeyEvent(LogicalKeyboardKey.enter);
    await tester.pumpAndSettle();
    expect(find.text(name), findsOneWidget);
    expect(find.text('Личные'), findsNothing);
    await tester.tap(find.text(name));
    await tester.pumpAndSettle();
    expect(
      find.descendant(
        of: find.widgetWithText(DropdownMenuItem<int>, name),
        matching: find.byIcon(Icons.check_rounded),
      ),
      findsOneWidget,
    );
    await tester.sendKeyEvent(LogicalKeyboardKey.escape);
    await tester.pumpAndSettle();
    expect(find.text(name), findsOneWidget);
    expect(find.byKey(const ValueKey('resize')), findsOneWidget);
  });

  testWidgets('Фильтры переписок доступны при минимальной ширине списка', (
    tester,
  ) async {
    await start(tester);
    await alt(tester, LogicalKeyboardKey.digit3);
    await tester.drag(
      find.byKey(const ValueKey('resize')),
      const Offset(-200, 0),
    );
    await tester.pumpAndSettle();
    for (final label in ['Все', 'Личные', 'Задачи', 'Компании']) {
      final chip = find.text(label);
      expect(chip.hitTestable(), findsOneWidget);
      await tester.tap(chip);
      await tester.pumpAndSettle();
    }
    await tester.pumpWidget(const SizedBox.shrink());
  });
}
