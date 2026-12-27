import 'dart:convert';

import 'package:file_picker/file_picker.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:frontend/api.dart';
import 'package:frontend/app.dart';
import 'package:frontend/note_tree.dart';
import 'package:frontend/notes.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:material_ui/material_ui.dart';

http.Response json(Object data) =>
    http.Response.bytes(utf8.encode(jsonEncode(data)), 200);

Map<String, dynamic> item(int id, {int? folder}) => {
  'id': id,
  'title': 'План $id',
  'content': 'Текст',
  'preview': 'Текст',
  'folder_id': folder,
  'updated_at': '2026-01-01T12:00:00Z',
};

final class _File extends PlatformFile {
  _File(this.name);
  @override
  final String name;

  @override
  Future<Uint8List> readAsBytes() async => Uint8List.fromList([1, 2, 3]);

  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

Future<void> undoKey(WidgetTester tester) async {
  await tester.sendKeyDownEvent(LogicalKeyboardKey.controlLeft);
  await tester.sendKeyEvent(LogicalKeyboardKey.keyZ);
  await tester.sendKeyUpEvent(LogicalKeyboardKey.controlLeft);
  await tester.pumpAndSettle();
}

void main() {
  test(
    'Групповой перенос отменяется одним запросом в исходные папки',
    () async {
      final writes = <Map<String, dynamic>>[];
      final notes = Notes(
        Api(
          MockClient((r) async {
            expect(r.url.path, '/me/notes/move');
            writes.add(jsonDecode(r.body));
            return http.Response('', 204);
          }),
          'http://localhost',
        ),
      );
      addTearDown(notes.dispose);
      final tree = notes.tree;
      tree.folders[10] = {'id': 10, 'name': 'Начало'};
      tree.folders[20] = {'id': 20, 'name': 'Архив'};
      tree.remember(item(1, folder: 10));
      tree.remember(item(2));
      await notes.apply(NoteOperation.move, {noteRef(1), noteRef(2)}, 20);
      expect(tree.parent(noteRef(1)), 20);
      await notes.undo();
      expect(tree.parent(noteRef(1)), 10);
      expect(tree.parent(noteRef(2)), isNull);
      expect(writes.last['groups'], [
        {
          'folder_id': 10,
          'note_ids': [1],
          'folder_ids': [],
        },
        {
          'folder_id': null,
          'note_ids': [2],
          'folder_ids': [],
        },
      ]);
      expect(notes.canUndo, isFalse);
    },
  );

  test('Отмена копирования удаляет только созданные сервером копии', () async {
    final removed = <int>[];
    final notes = Notes(
      Api(
        MockClient((r) async {
          switch (r.url.path) {
            case '/me/notes/copy':
              expect(r.url.queryParameters['return_ids'], '1');
              return json({
                'note_ids': [2],
                'folder_ids': null,
              });
            case '/me/notes/delete':
              removed.addAll(
                (jsonDecode(r.body)['note_ids'] as List).cast<int>(),
              );
              return http.Response('', 204);
            default:
              return json([item(2)]);
          }
        }),
        'http://localhost',
      ),
    );
    addTearDown(notes.dispose);
    notes.tree.remember(item(1));
    await notes.apply(NoteOperation.copy, {noteRef(1)});
    expect(notes.items, hasLength(2));
    await notes.undo();
    expect(removed, [2]);
    expect(notes.tree.items.keys, [1]);
  });

  test(
    'Загрузка нескольких файлов, переименование без записи текста и отмена',
    () async {
      final file = {
        ...item(12, folder: 7),
        'file_type': 'application/pdf',
        'file_size': 3,
        'title': 'file.pdf',
        'content': '',
      };
      var uploads = 0;
      final messages = <String>[];
      final notes = Notes(
        Api(
          MockClient((r) async {
            if (r.url.path == '/me/notes/upload') {
              expect(
                r.headers['content-type'],
                contains('multipart/form-data'),
              );
              final body = utf8.decode(r.bodyBytes);
              expect(body, contains('name="folder_id"\r\n\r\n7'));
              expect(body, contains('name="file"'));
              uploads++;
              if (uploads == 2) return http.Response('{"error":"quota"}', 413);
              return json(file);
            }
            if (r.url.path == '/me/notes/delete') {
              expect(jsonDecode(r.body)['note_ids'], [12]);
              return http.Response('', 204);
            }
            expect(r.url.path, '/me/notes/12');
            if (r.method == 'PUT') {
              final fields = jsonDecode(r.body) as Map<String, dynamic>;
              expect(fields.keys, ['title']);
              file.addAll(fields);
            }
            return json(file);
          }),
          'http://localhost',
        ),
        onMessage: (message, _) => messages.add(message),
      );
      addTearDown(notes.dispose);
      notes.tree.folders[7] = {'id': 7, 'name': 'Папка'};
      await notes.upload([_File('file.pdf'), _File('second.pdf')], 7);
      expect(uploads, 2);
      expect(messages.single, contains('quota'));
      expect(notes.tree.expanded, contains(7));
      await notes.open(12);
      expect(notes.isFile, isTrue);
      await notes.rename('Документ.pdf');
      expect(file['title'], 'Документ.pdf');
      await notes.undo();
      expect(notes.title, 'file.pdf');
      await notes.undo();
      expect(notes.isOpen, isFalse);
      expect(notes.tree.items, isEmpty);
    },
  );

  testWidgets(
    'Файл в корзине, отмена из уведомления, Ctrl+Z и окончательное удаление',
    (tester) async {
      var trashed = false;
      var purged = false;
      final file = {
        ...item(1),
        'file_type': 'application/pdf',
        'file_size': 1024,
        'title': 'Счёт.pdf',
        'content': '',
      };
      final api = Api(
        MockClient((r) async {
          switch (r.url.path) {
            case '/me':
              return json({'id': 1});
            case '/me/note-folders':
              return json([]);
            case '/me/notes':
              return json(
                r.url.queryParameters['before_id'] == '0' && !trashed
                    ? [file]
                    : [],
              );
            case '/me/notes/1':
              return json(file);
            case '/me/notes/delete':
              trashed = true;
              return http.Response('', 204);
            case '/me/notes/restore':
              trashed = false;
              return json({
                'folders': [],
                'items': [file],
              });
            case '/me/notes/trash':
              return json(
                trashed
                    ? [
                        {
                          'id': 1,
                          'name': file['title'],
                          'folder': false,
                          'file_type': file['file_type'],
                          'deleted_at': file['updated_at'],
                        },
                      ]
                    : [],
              );
            case '/me/notes/purge':
              purged = true;
              return http.Response('', 204);
            default:
              throw StateError(r.url.path);
          }
        }),
        'http://localhost',
      );
      await tester.pumpWidget(App(api: api));
      await tester.pumpAndSettle();
      Future<void> tap(Finder finder) async {
        await tester.tap(finder);
        await tester.pumpAndSettle();
      }

      await tap(find.text('Мои файлы'));
      Future<void> remove() async {
        await tap(find.text('Счёт.pdf'));
        expect(find.byKey(const ValueKey('note-editor')), findsNothing);
        expect(find.text('Скачать'), findsOneWidget);
        await tap(find.byTooltip('Переместить в корзину'));
        await tap(find.text('Удалить'));
        expect(trashed, isTrue);
        expect(find.text('Счёт.pdf'), findsNothing);
      }

      await remove();
      await tap(find.text('Отменить'));
      expect(trashed, isFalse);
      await remove();
      await tester.pump(const Duration(seconds: 7));
      await tester.pumpAndSettle();
      expect(find.text('Отменить'), findsNothing);
      await undoKey(tester);
      expect(trashed, isFalse);
      await remove();
      await tester.pump(const Duration(seconds: 7));
      await tester.pumpAndSettle();
      await tap(find.text('Корзина'));
      await tap(find.text('Счёт.pdf'));
      await tap(find.text('Восстановить'));
      expect(trashed, isFalse);
      expect(find.text('Корзина пуста'), findsOneWidget);
      await undoKey(tester);
      expect(trashed, isTrue);
      await tester.pump(const Duration(seconds: 7));
      await tester.pumpAndSettle();
      await tap(find.text('Очистить корзину'));
      expect(purged, isFalse);
      await tap(find.text('Удалить навсегда'));
      expect(purged, isTrue);
      expect(find.text('Корзина пуста'), findsOneWidget);
      expect(find.text('Отменить'), findsNothing);
    },
  );

  testWidgets(
    'Ctrl+Z в редакторе отменяет ввод, история не переходит в другую заметку',
    (tester) async {
      var created = 0;
      final api = Api(
        MockClient((r) async {
          if (r.url.path == '/me') return json({'id': 1});
          if (r.method == 'GET') return json([]);
          if (r.method == 'POST') {
            return json({...item(++created), 'content': ''});
          }
          return json({...item(created), ...jsonDecode(r.body)});
        }),
        'http://localhost',
      );
      await tester.pumpWidget(App(api: api));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Новая заметка'));
      await tester.pumpAndSettle();
      final editor = find.byKey(const ValueKey('note-editor'));
      await tester.pump(const Duration(milliseconds: 650));
      await tester.enterText(editor, 'Один');
      await tester.pump(const Duration(milliseconds: 650));
      await tester.pumpAndSettle();
      await undoKey(tester);
      expect(tester.widget<TextField>(editor).controller!.text, isEmpty);
      await tester.enterText(editor, 'Два');
      await tester.pump(const Duration(milliseconds: 650));
      await tester.pumpAndSettle();
      await tester.tap(find.byTooltip('Отменить ввод (Ctrl+Z)'));
      await tester.pumpAndSettle();
      expect(tester.widget<TextField>(editor).controller!.text, isEmpty);
      await tester.enterText(editor, 'Три');
      await tester.pump(const Duration(milliseconds: 650));
      await tester.sendKeyDownEvent(LogicalKeyboardKey.altLeft);
      await tester.sendKeyEvent(LogicalKeyboardKey.keyN);
      await tester.sendKeyUpEvent(LogicalKeyboardKey.altLeft);
      await tester.pumpAndSettle();
      await undoKey(tester);
      expect(created, 2);
      expect(tester.widget<TextField>(editor).controller!.text, isEmpty);
    },
    variant: TargetPlatformVariant.only(TargetPlatform.windows),
  );
}
