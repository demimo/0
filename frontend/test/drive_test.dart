import 'dart:async';
import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:frontend/api.dart';
import 'package:frontend/app.dart';
import 'package:frontend/notes.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:material_ui/material_ui.dart';

http.Response json(Object data) =>
    http.Response.bytes(utf8.encode(jsonEncode(data)), 200);

Map<String, dynamic> file(int id, String name, String content) => {
  'id': id,
  'title': name,
  'filename': '$name.txt',
  'editable': true,
  'file_type': 'text/plain; charset=utf-8',
  'file_size': utf8.encode(content).length,
  'content': content,
  'preview': content,
  'folder_id': id == 1 ? null : 10,
  'updated_at': '2026-01-01T12:00:00Z',
};

void main() {
  test('Конфликт версий сохраняет черновик в отдельный файл', () async {
    final notes = Notes(
      Api(
        MockClient((r) async {
          if (r.method == 'POST') {
            expect(jsonDecode(r.body)['content'], 'мой текст');
            return json(file(2, 'Копия', 'мой текст'));
          }
          if (r.method == 'PUT') {
            expect(jsonDecode(r.body)['if_updated_at'], '2026-01-01T12:00:00Z');
            return http.Response('{"error":"conflict"}', 409);
          }
          return json(file(1, 'План', 'исходный текст'));
        }),
        'http://localhost',
      ),
    );
    addTearDown(notes.dispose);
    await notes.open(1);
    notes.text.text = 'мой текст';
    notes.changed();
    expect(await notes.save(), isFalse);
    expect(notes.conflict, isTrue);
    expect(notes.text.text, 'мой текст');
    await notes.saveCopy();
    expect(notes.tabs, [1, 2]);
    expect(notes.id, 2);
    expect(notes.pending, isFalse);
    expect(notes.conflict, isFalse);
  });

  test('Вкладка ждёт сохранения, ошибка не закрывает редактор', () async {
    final save = Completer<http.Response>();
    final notes = Notes(
      Api(
        MockClient((r) async {
          if (r.method == 'PUT') return save.future;
          final id = int.parse(r.url.pathSegments.last);
          return json(file(id, 'План $id', 'исходный текст'));
        }),
        'http://localhost',
      ),
    );
    addTearDown(notes.dispose);
    await notes.open(1);
    await notes.open(2);
    expect(notes.isFile, isFalse);
    notes.text.text = 'правка';
    notes.changed();
    final closing = notes.closeTab(2);
    await pumpEventQueue();
    expect(notes.id, 2);
    save.complete(http.Response('{"error":"offline"}', 503));
    await closing;
    expect(notes.tabs, [1, 2]);
    expect(notes.text.text, 'правка');
    expect(notes.pending, isTrue);
    expect(notes.saveError, 'offline');
  });

  testWidgets(
    'Ctrl+P открывает текст из свёрнутой папки, Ctrl+Tab возвращает курсор',
    (tester) async {
      await tester.binding.setSurfaceSize(const Size(1050, 700));
      addTearDown(() => tester.binding.setSurfaceSize(null));
      final files = {1: file(1, 'План', 'раз'), 2: file(2, 'Смета', 'два')};
      final api = Api(
        MockClient((r) async {
          switch (r.url.path) {
            case '/me':
              return json({'id': 1});
            case '/me/note-folders':
              return json([
                {'id': 10, 'name': 'Проект'},
              ]);
            case '/me/notes':
              final q = r.url.queryParameters;
              if (q['before_id'] != '0') return json([]);
              if (q.containsKey('q')) {
                expect(q.containsKey('folder_id'), isFalse);
                return json(
                  q['q'] == 'Смета' ? [files[2]] : files.values.toList(),
                );
              }
              return json([files[q['folder_id'] == '0' ? 1 : 2]]);
            case '/me/notes/1':
            case '/me/notes/2':
              final doc = files[int.parse(r.url.pathSegments.last)]!;
              if (r.method == 'PUT') doc.addAll(jsonDecode(r.body));
              return json(doc);
            default:
              throw StateError(r.url.path);
          }
        }),
        'http://localhost',
      );
      Future<void> ctrl(LogicalKeyboardKey key) async {
        await tester.sendKeyDownEvent(LogicalKeyboardKey.controlLeft);
        await tester.sendKeyEvent(key);
        await tester.sendKeyUpEvent(LogicalKeyboardKey.controlLeft);
        await tester.pumpAndSettle();
      }

      await tester.pumpWidget(App(api: api));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Мои файлы'));
      await tester.pumpAndSettle();
      expect(find.text('Смета.txt'), findsNothing);
      await tester.tap(find.text('План.txt'));
      await tester.pumpAndSettle();
      final editor = find.byKey(const ValueKey('note-editor'));
      TextEditingController text() =>
          tester.widget<TextField>(editor).controller!;
      await tester.enterText(editor, 'готово');
      text().selection = const TextSelection.collapsed(offset: 2);
      await ctrl(LogicalKeyboardKey.keyP);
      final search = find.widgetWithText(TextField, 'Найти файл или папку');
      await tester.enterText(search, 'Смета');
      await tester.pump(const Duration(milliseconds: 250));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Смета.txt'));
      await tester.pumpAndSettle();
      expect(text().text, 'два');
      expect(find.text('Корень / Проект'), findsOneWidget);
      expect(find.byTooltip('Скачать текстовый файл'), findsOneWidget);
      await ctrl(LogicalKeyboardKey.tab);
      expect(text().text, 'готово');
      expect(text().selection.extentOffset, 2);
      await tester.tap(find.byTooltip('Закрыть План.txt'));
      await tester.pumpAndSettle();
      expect(text().text, 'два');
      expect(find.byTooltip('Закрыть План.txt'), findsNothing);
      await tester.binding.setSurfaceSize(const Size(360, 640));
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
    },
    variant: TargetPlatformVariant.only(TargetPlatform.windows),
  );
}
