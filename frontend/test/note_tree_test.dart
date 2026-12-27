import 'dart:async';
import 'dart:convert';

import 'package:flutter/gestures.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:frontend/api.dart';
import 'package:frontend/note_tree.dart';
import 'package:frontend/notes.dart';
import 'package:frontend/screens/notes_list.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:material_ui/material_ui.dart';

http.Response jsonResponse(Object value) =>
    http.Response.bytes(utf8.encode(jsonEncode(value)), 200);

Map<String, dynamic> note(int id, [int? folder]) => {
  'id': id,
  'title': 'Заметка $id',
  'preview': '',
  'content': '',
  'folder_id': folder,
};

void main() {
  test('Страницы папок независимы, ответ до удаления игнорируется', () async {
    final next = Completer<http.Response>();
    final tree = NoteTree(
      Api(
        MockClient((r) async {
          final query = r.url.queryParameters;
          if (query['folder_id'] == '0') return jsonResponse([note(6)]);
          expect(query['folder_id'], '1');
          if (query['before_id'] == '0') return jsonResponse([note(8, 1)]);
          expect(query['before_id'], '8');
          return next.future;
        }),
        'http://localhost',
      ),
    );
    addTearDown(tree.dispose);
    tree.folders[1] = {'id': 1, 'name': 'Папка'};
    await tree.loadMore();
    await tree.loadMore(1);
    tree.remember(note(2, 1));
    final pending = tree.loadMore(1);
    tree.remove({folderRef(1)});
    next.complete(jsonResponse([note(5, 1)]));
    await pending;
    expect(tree.items.keys, [6]);
  });

  test(
    'Перед переносом сохраняется текст, удаление родителя закрывает редактор',
    () async {
      final update = Completer<http.Response>();
      final operations = <String>[];
      final notes = Notes(
        Api(
          MockClient((r) async {
            operations.add('${r.method} ${r.url.path}');
            if (r.method == 'GET') return jsonResponse(note(1));
            if (r.method == 'PUT') return update.future;
            return http.Response('', 204);
          }),
          'http://localhost',
        ),
      );
      addTearDown(notes.dispose);
      final tree = notes.tree;
      tree.folders[1] = {'id': 1, 'name': 'A'};
      tree.folders[2] = {'id': 2, 'name': 'B', 'parent_id': 1};
      expect(tree.canMove({folderRef(1)}, 2), isFalse);
      await notes.open(1);
      notes.text.text = 'Правки';
      notes.changed();
      final move = notes.apply(NoteOperation.move, {noteRef(1)}, 2);
      await pumpEventQueue();
      expect(operations.last, 'PUT /me/notes/1');
      update.complete(jsonResponse(note(1)..['content'] = 'Правки'));
      await move;
      expect(operations.last, 'POST /me/notes/move');
      expect(tree.parent(noteRef(1)), 2);
      expect(notes.text.text, 'Правки');
      await notes.apply(NoteOperation.delete, {folderRef(1)});
      expect(tree.items, isEmpty);
      expect(tree.folders, isEmpty);
      expect(notes.isOpen, isFalse);
    },
  );

  late Notes notes;
  final writes = <(String, Map<String, dynamic>)>[];
  Future<void> start(WidgetTester tester) async {
    writes.clear();
    notes = Notes(
      Api(
        MockClient((r) async {
          if (r.method == 'GET') {
            if (r.url.path == '/me/note-folders') {
              return jsonResponse([
                {'id': 1, 'name': 'Работа'},
              ]);
            }
            if (r.url.path != '/me/notes') {
              return jsonResponse(note(int.parse(r.url.pathSegments.last)));
            }
            final q = r.url.queryParameters;
            if (q['before_id'] == '0' && q['folder_id'] == '0') {
              return jsonResponse([for (int i = 4; i > 0; --i) note(i)]);
            }
            return jsonResponse([]);
          }
          final body = jsonDecode(r.body) as Map<String, dynamic>;
          writes.add((r.url.path, body));
          if (r.url.path == '/me/note-folders') {
            return jsonResponse({'id': 2, ...body});
          }
          if (r.url.path == '/me/notes') {
            return jsonResponse(note(5, body['folder_id']));
          }
          return http.Response('', 204);
        }),
        'http://localhost',
      ),
    );
    addTearDown(notes.dispose);
    await notes.tree.loadFolders();
    await tester.pumpWidget(
      MaterialApp(
        home: Center(
          child: SizedBox(
            width: 264,
            child: NotesList(notes: notes, onOpen: notes.open),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
  }

  Future<void> click(
    WidgetTester tester,
    String label, {
    LogicalKeyboardKey? modifier,
    bool right = false,
  }) async {
    if (modifier != null) await tester.sendKeyDownEvent(modifier);
    await tester.tap(
      find.text(label),
      kind: PointerDeviceKind.mouse,
      buttons: right ? kSecondaryButton : kPrimaryButton,
    );
    if (modifier != null) await tester.sendKeyUpEvent(modifier);
    await tester.pumpAndSettle();
  }

  testWidgets('Shift, Ctrl, меню группы, отмена и смена выделения', (
    tester,
  ) async {
    await start(tester);
    await click(tester, 'Заметка 4');
    await click(tester, 'Заметка 2', modifier: LogicalKeyboardKey.shiftLeft);
    expect(notes.tree.selected, {noteRef(4), noteRef(3), noteRef(2)});
    await click(tester, 'Заметка 3', modifier: LogicalKeyboardKey.controlLeft);
    expect(notes.tree.selected, {noteRef(4), noteRef(2)});
    expect(notes.id, 4);
    await click(tester, 'Заметка 2', right: true);
    expect(find.text('Переименовать'), findsNothing);
    expect(find.text('Выбрано: 2'), findsOneWidget);
    await click(tester, 'Удалить');
    await click(tester, 'Отмена');
    expect(writes, isEmpty);
    await click(tester, 'Заметка 1', right: true);
    expect(notes.tree.selected, {noteRef(1)});
    expect(find.text('Переименовать'), findsOneWidget);
    await click(tester, 'Удалить');
    await click(tester, 'Удалить');
    expect(writes.single.$1, '/me/notes/delete');
    expect(writes.single.$2['note_ids'], [1]);
    expect(notes.id, 4);
  });

  testWidgets('Переместить в… переносит выделение без перетаскивания', (
    tester,
  ) async {
    await start(tester);
    await click(tester, 'Заметка 4');
    await click(tester, 'Заметка 1', modifier: LogicalKeyboardKey.controlLeft);
    await click(tester, 'Заметка 4', right: true);
    await click(tester, 'Переместить в…');
    await tester.tap(
      find.descendant(
        of: find.byType(AlertDialog),
        matching: find.text('Работа'),
      ),
    );
    await tester.pumpAndSettle();
    expect(writes.single.$2['note_ids'], [4, 1]);
    expect(writes.single.$2['folder_id'], 1);
    expect(notes.tree.parent(noteRef(3)), isNull);
    expect(notes.id, 4);
  });

  testWidgets('Перетаскивание группы в папку и возврат в корень', (
    tester,
  ) async {
    await start(tester);
    await click(tester, 'Заметка 1');
    await click(tester, 'Заметка 2', modifier: LogicalKeyboardKey.controlLeft);
    Future<void> drag(String target) async {
      final mouse = await tester.startGesture(
        tester.getCenter(find.text('Заметка 1')),
        kind: PointerDeviceKind.mouse,
      );
      await mouse.moveBy(const Offset(25, 0));
      await tester.pump();
      await mouse.moveTo(tester.getCenter(find.text(target)));
      await tester.pump();
      await mouse.up();
      await tester.pumpAndSettle();
    }

    await drag('Работа');
    expect(writes.single.$1, '/me/notes/move');
    expect(writes.single.$2['note_ids'], [1, 2]);
    expect(writes.single.$2['folder_id'], 1);
    expect(notes.tree.expanded, contains(1));
    await drag('Корень');
    expect(writes.last.$2['folder_id'], isNull);
    expect(notes.tree.parent(noteRef(2)), isNull);
  }, variant: TargetPlatformVariant.only(TargetPlatform.windows));

  final box = find.byKey(const ValueKey('note-selection-box'));
  Offset freeSpace(WidgetTester tester, String label) {
    final list = tester.getRect(find.byType(CustomScrollView));
    return Offset(list.right - 20, tester.getCenter(find.text(label)).dy);
  }

  testWidgets('За свободную часть выделенной строки переносится вся группа', (
    tester,
  ) async {
    await start(tester);
    final select = await tester.startGesture(
      freeSpace(tester, 'Заметка 3'),
      kind: PointerDeviceKind.mouse,
    );
    await select.moveTo(tester.getCenter(find.text('Заметка 2')));
    await select.up();
    await tester.pumpAndSettle();
    final selected = {noteRef(3), noteRef(2)};
    expect(notes.tree.selected, selected);

    Future<void> drag(String source, String target) async {
      final mouse = await tester.startGesture(
        freeSpace(tester, source),
        kind: PointerDeviceKind.mouse,
      );
      await mouse.moveBy(const Offset(-12, 0));
      await tester.pump();
      expect(box, findsNothing);
      expect(notes.tree.selected, selected);
      await mouse.moveTo(tester.getCenter(find.text(target)));
      await mouse.up();
      await tester.pumpAndSettle();
      expect(notes.tree.selected, selected);
      expect(notes.isOpen, isFalse);
    }

    await drag('Заметка 2', 'Заметка 4');
    expect(writes, isEmpty);
    await drag('Заметка 3', 'Работа');
    expect(writes.single.$2['folder_id'], 1);
    await drag('Заметка 2', 'Корень');
    expect(writes, hasLength(2));
    expect(writes.last.$2['folder_id'], isNull);
    for (final (path, body) in writes) {
      expect(path, '/me/notes/move');
      expect(body['note_ids'], [3, 2]);
    }
  }, variant: TargetPlatformVariant.only(TargetPlatform.windows));

  testWidgets('Рамка снизу выделяет папку и заметки для общего действия', (
    tester,
  ) async {
    await start(tester);
    final mouse = await tester.startGesture(
      freeSpace(tester, 'Заметка 1') + const Offset(0, 80),
      kind: PointerDeviceKind.mouse,
    );
    await tester.pump(const Duration(milliseconds: 650));
    await mouse.moveTo(tester.getCenter(find.text('Работа')));
    await tester.pump();
    expect(box, findsOneWidget);
    expect(notes.tree.selected, {
      folderRef(1),
      for (int i = 1; i <= 4; i++) noteRef(i),
    });
    expect(notes.tree.expanded, isEmpty);
    expect(notes.isOpen, isFalse);
    await mouse.moveTo(tester.getCenter(find.text('Заметка 2')));
    await tester.pump();
    expect(notes.tree.selected, {noteRef(1), noteRef(2)});
    await mouse.moveTo(tester.getCenter(find.text('Работа')));
    await mouse.up();
    await tester.pumpAndSettle();
    expect(box, findsNothing);
    expect(find.text('Выбрано: 5'), findsOneWidget);
    expect(writes, isEmpty);
    await click(tester, 'Заметка 3', right: true);
    await click(tester, 'Удалить');
    await click(tester, 'Удалить');
    expect(writes.single.$1, '/me/notes/delete');
    expect(writes.single.$2['folder_ids'], [1]);
    expect(writes.single.$2['note_ids'], unorderedEquals([1, 2, 3, 4]));
  }, variant: TargetPlatformVariant.only(TargetPlatform.windows));

  testWidgets(
    'Перенос рамкой выделенной группы учитывает только видимые строки',
    (tester) async {
      await start(tester);
      final tree = notes.tree;
      tree.folders[2] = {'id': 2, 'name': 'Проекты'};
      tree.folders[3] = {'id': 3, 'name': 'Архив'};
      tree.remember(note(5, 1));
      await tester.pumpAndSettle();
      final select = await tester.startGesture(
        freeSpace(tester, 'Проекты'),
        kind: PointerDeviceKind.mouse,
      );
      await select.moveTo(tester.getCenter(find.text('Заметка 4')));
      await select.up();
      await tester.pumpAndSettle();
      expect(tree.selected, {folderRef(2), folderRef(1), noteRef(4)});
      final move = await tester.startGesture(
        freeSpace(tester, 'Работа'),
        kind: PointerDeviceKind.mouse,
      );
      await move.moveBy(const Offset(15, 0));
      await tester.pump();
      await move.moveTo(tester.getCenter(find.text('Архив')));
      await move.up();
      await tester.pumpAndSettle();
      expect(writes.single.$1, '/me/notes/move');
      expect(writes.single.$2['folder_id'], 3);
      expect(writes.single.$2['folder_ids'], unorderedEquals([1, 2]));
      expect(writes.single.$2['note_ids'], [4]);
      expect(tree.parent(noteRef(5)), 1);
    },
    variant: TargetPlatformVariant.only(TargetPlatform.windows),
  );

  testWidgets('Рамка справа от строки, Ctrl, Shift и отмена по Esc', (
    tester,
  ) async {
    await start(tester);
    await click(tester, 'Заметка 1');
    await tester.sendKeyDownEvent(LogicalKeyboardKey.shiftLeft);
    final add = await tester.startGesture(
      freeSpace(tester, 'Работа'),
      kind: PointerDeviceKind.mouse,
    );
    await add.moveTo(tester.getCenter(find.text('Заметка 4')));
    await add.up();
    await tester.sendKeyUpEvent(LogicalKeyboardKey.shiftLeft);
    await tester.pumpAndSettle();
    final initial = {noteRef(1), folderRef(1), noteRef(4)};
    expect(notes.tree.selected, initial);
    expect(notes.id, 1);

    await tester.sendKeyDownEvent(LogicalKeyboardKey.controlLeft);
    final toggle = await tester.startGesture(
      freeSpace(tester, 'Заметка 4'),
      kind: PointerDeviceKind.mouse,
    );
    await toggle.moveTo(tester.getCenter(find.text('Заметка 3')));
    await tester.pump();
    expect(notes.tree.selected, {noteRef(1), folderRef(1), noteRef(3)});
    await tester.sendKeyUpEvent(LogicalKeyboardKey.controlLeft);
    await tester.sendKeyEvent(LogicalKeyboardKey.escape);
    await tester.pump();
    expect(box, findsNothing);
    await toggle.moveTo(tester.getCenter(find.text('Заметка 2')));
    await toggle.up();
    await tester.pumpAndSettle();
    expect(notes.tree.selected, initial);
    expect(writes, isEmpty);
  }, variant: TargetPlatformVariant.only(TargetPlatform.windows));

  testWidgets('При прокрутке рамка сохраняет строки за пределами экрана', (
    tester,
  ) async {
    await start(tester);
    for (int id = 5; id <= 60; id++) {
      notes.tree.remember(note(id));
    }
    await tester.pumpAndSettle();
    final mouse = await tester.startGesture(
      freeSpace(tester, 'Заметка 60'),
      kind: PointerDeviceKind.mouse,
    );
    await mouse.moveTo(
      tester.getBottomLeft(find.byType(CustomScrollView)) +
          const Offset(65, -2),
    );
    await tester.pump();
    final count = notes.tree.selected.length;
    expect(count, greaterThan(2));
    for (int i = 0; i < 35; i++) {
      await tester.pump(const Duration(milliseconds: 65));
    }
    await mouse.up();
    await tester.pumpAndSettle();
    expect(notes.tree.selected.length, greaterThan(count));
    expect(notes.tree.selected.first, noteRef(60));
    expect(notes.tree.selected, isNot(contains(folderRef(1))));
    expect(writes, isEmpty);
  }, variant: TargetPlatformVariant.only(TargetPlatform.windows));

  testWidgets('Группу можно дотянуть до папки выше видимой части списка', (
    tester,
  ) async {
    await start(tester);
    for (int id = 5; id <= 35; id++) {
      notes.tree.remember(note(id));
    }
    await tester.pumpAndSettle();
    final list = find.byType(CustomScrollView);
    Scrollable.of(tester.element(find.text('Работа'))).position.jumpTo(950);
    await tester.pumpAndSettle();
    expect(find.text('Работа').hitTestable(), findsNothing);
    final center = tester.getCenter(list);
    final startPoint = Offset(tester.getRect(list).right - 20, center.dy);
    final select = await tester.startGesture(
      startPoint,
      kind: PointerDeviceKind.mouse,
    );
    await select.moveTo(center + const Offset(0, 90));
    await select.up();
    await tester.pumpAndSettle();
    final ids = notes.tree.selected.map((r) => r.id).toList();
    expect(ids.length, greaterThan(1));
    final move = await tester.startGesture(
      startPoint,
      kind: PointerDeviceKind.mouse,
    );
    await move.moveBy(const Offset(-15, 0));
    await tester.pump();
    await move.moveTo(tester.getRect(list).topCenter + const Offset(0, 2));
    for (
      int i = 0;
      i < 100 && find.text('Работа').hitTestable().evaluate().isEmpty;
      i++
    ) {
      await tester.pump(const Duration(milliseconds: 65));
    }
    await tester.pumpAndSettle();
    await move.moveTo(tester.getCenter(find.text('Работа')));
    await move.up();
    await tester.pumpAndSettle();
    expect(writes.single.$2['note_ids'], ids);
    expect(writes.single.$2['folder_id'], 1);
  }, variant: TargetPlatformVariant.only(TargetPlatform.windows));

  testWidgets('Создание подпапки и заметки по месту выделения', (tester) async {
    await start(tester);
    await click(tester, 'Работа', right: true);
    await click(tester, 'Новая папка');
    await tester.enterText(find.byType(TextFormField), 'Май');
    await click(tester, 'Создать');
    expect(writes.single.$2, {'parent_id': 1, 'name': 'Май'});
    await tester.tap(find.byTooltip('Новая заметка (Alt+N)'));
    await tester.pumpAndSettle();
    expect(writes.last.$2['folder_id'], 2);
    expect(find.text('Заметка 5'), findsOneWidget);
    await click(tester, 'Работа');
    expect(find.text('Заметка 5'), findsNothing);
  });

  testWidgets('Стрелки с Shift, вырезание, вставка и F2 в дереве', (
    tester,
  ) async {
    await start(tester);
    Future<void> key(
      LogicalKeyboardKey key, [
      LogicalKeyboardKey? modifier,
    ]) async {
      if (modifier != null) await tester.sendKeyDownEvent(modifier);
      await tester.sendKeyEvent(key);
      if (modifier != null) await tester.sendKeyUpEvent(modifier);
      await tester.pumpAndSettle();
    }

    await click(tester, 'Заметка 4');
    await key(LogicalKeyboardKey.arrowDown, LogicalKeyboardKey.shiftLeft);
    expect(notes.tree.selected, {noteRef(4), noteRef(3)});
    await key(LogicalKeyboardKey.keyX, LogicalKeyboardKey.controlLeft);
    await click(tester, 'Работа');
    await key(LogicalKeyboardKey.keyV, LogicalKeyboardKey.controlLeft);
    expect(writes.single.$1, '/me/notes/move');
    expect(writes.single.$2['note_ids'], [4, 3]);
    expect(notes.tree.clipboard, isEmpty);
    await key(LogicalKeyboardKey.arrowLeft);
    expect(notes.tree.selected, {folderRef(1)});
    await key(LogicalKeyboardKey.f2);
    await tester.enterText(find.byType(TextFormField), 'Планы');
    await click(tester, 'Сохранить');
    expect(find.text('Планы'), findsOneWidget);
    expect(writes.last.$1, '/me/note-folders/1');
  });
}
