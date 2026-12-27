import 'dart:async';

import 'package:flutter/foundation.dart';

import 'api.dart';

// Идентификаторы папок и заметок находятся в разных таблицах и могут совпадать.
typedef NoteRef = ({bool folder, int id});
NoteRef noteRef(int id) => (folder: false, id: id);
NoteRef folderRef(int id) => (folder: true, id: id);

// Строка без элемента отвечает за подгрузку очередной страницы своего уровня.
typedef TreeRow = ({NoteRef? ref, int? parent, int depth});

class NotePage {
  int cursor = 0;
  bool more = true;
  bool loading = false;
  String? error;
}

class NoteTree extends ChangeNotifier {
  NoteTree(this.api);

  final Api api;
  final folders = <int, Map<String, dynamic>>{};
  final items = <int, Map<String, dynamic>>{};
  final pages = <int?, NotePage>{};
  final expanded = <int>{};
  final selected = <NoteRef>{};
  final clipboard = <NoteRef>{};
  bool cut = false;
  NoteRef? _anchor;
  Set<NoteRef>? _beforeMarquee;
  bool get selecting => _beforeMarquee != null;
  bool _disposed = false;
  String? folderError;
  int _folderVersion = 0;

  String name(NoteRef ref) =>
      ref.folder ? folders[ref.id]!['name'] : items[ref.id]!['title'];

  String filename(int id) =>
      items[id]?['filename'] ?? items[id]?['title'] ?? '';

  String folderPath(int? id) => [
    'Корень',
    for (final dir in ancestors(id).toList().reversed)
      if (folders.containsKey(dir)) folders[dir]!['name'],
  ].join(' / ');

  void reveal(NoteRef ref) {
    expanded.addAll(ancestors(ref.folder ? ref.id : parent(ref)));
    select(ref);
  }

  int? parent(NoteRef ref) {
    if (ref.folder) return folders[ref.id]?['parent_id'];
    return items[ref.id]?['folder_id'];
  }

  int? get currentFolder {
    if (selected.isEmpty) return null;
    final last = selected.last;
    return last.folder ? last.id : parent(last);
  }

  Iterable<int> ancestors(int? folder) sync* {
    while (folder != null) {
      yield folder;
      folder = folders[folder]?['parent_id'];
    }
  }

  bool containsFolder(Set<NoteRef> refs, int? target) =>
      ancestors(target).any((id) => refs.contains(folderRef(id)));

  Iterable<NoteRef> roots(Set<NoteRef> refs) =>
      refs.where((ref) => !containsFolder(refs, parent(ref)));

  bool canMove(Set<NoteRef> refs, int? target) =>
      !containsFolder(refs, target) &&
      roots(refs).any((ref) => parent(ref) != target);

  bool canPaste(int? target) => cut
      ? canMove(clipboard, target)
      : clipboard.isNotEmpty && !containsFolder(clipboard, target);

  List<TreeRow> rows({bool foldersOnly = false}) {
    final children = <int?, List<NoteRef>>{};
    final dirs = folders.keys.map(folderRef).toList()
      ..sort((a, b) => name(a).toLowerCase().compareTo(name(b).toLowerCase()));
    for (final ref in dirs) {
      (children[parent(ref)] ??= []).add(ref);
    }
    if (!foldersOnly) {
      final ids = items.keys.toList()..sort((a, b) => b.compareTo(a));
      for (final id in ids) {
        final ref = noteRef(id);
        (children[parent(ref)] ??= []).add(ref);
      }
    }

    final result = <TreeRow>[];
    void visit(int? folder, int depth) {
      for (final ref in children[folder] ?? const <NoteRef>[]) {
        result.add((ref: ref, parent: folder, depth: depth));
        if (ref.folder && (foldersOnly || expanded.contains(ref.id))) {
          visit(ref.id, depth + 1);
        }
      }
      if (!foldersOnly && (pages[folder]?.more ?? true)) {
        result.add((ref: null, parent: folder, depth: depth));
      }
    }

    visit(null, 0);
    return result;
  }

  void select(NoteRef? ref, {bool toggle = false, bool range = false}) {
    if (ref != null && range && _anchor != null) {
      final visible = rows().map((r) => r.ref).whereType<NoteRef>().toList();
      final a = visible.indexOf(_anchor!);
      final b = visible.indexOf(ref);
      if (a >= 0 && b >= 0) {
        if (!toggle) selected.clear();
        selected.addAll(
          a < b
              ? visible.sublist(a, b + 1)
              : visible.sublist(b, a + 1).reversed,
        );
        notifyListeners();
        return;
      }
    }
    _anchor = ref;
    if (!toggle || ref == null) selected.clear();
    if (ref != null && !selected.add(ref)) selected.remove(ref);
    notifyListeners();
  }

  void selectAll() {
    selected
      ..clear()
      ..addAll(rows().map((r) => r.ref).whereType<NoteRef>());
    _anchor = selected.firstOrNull;
    notifyListeners();
  }

  void beginMarquee() {
    _beforeMarquee = selected.toSet();
  }

  // Пересчитываем от начального выделения, чтобы при сужении рамки
  // элементы возвращались в исходное состояние.
  void updateMarquee(
    Iterable<NoteRef> hits, {
    required bool add,
    required bool toggle,
  }) {
    final before = _beforeMarquee;
    if (before == null) return;
    final next = <NoteRef>{if (add || toggle) ...before};
    for (final ref in hits) {
      if (toggle && before.contains(ref)) {
        next.remove(ref);
      } else {
        next.add(ref);
      }
    }
    if (setEquals(next, selected) && next.lastOrNull == selected.lastOrNull) {
      return;
    }
    selected
      ..clear()
      ..addAll(next);
    notifyListeners();
  }

  void finishMarquee({bool cancel = false}) {
    final before = _beforeMarquee;
    if (before == null || _disposed) return;
    _beforeMarquee = null;
    if (cancel) {
      selected
        ..clear()
        ..addAll(before);
    } else {
      _anchor = selected.lastOrNull;
    }
    notifyListeners();
  }

  void toggleFolder(int id) {
    if (!expanded.add(id)) {
      expanded.remove(id);
      selected.removeWhere((ref) => ancestors(parent(ref)).contains(id));
    }
    notifyListeners();
  }

  void collapseAll() {
    expanded.clear();
    select(null);
  }

  void putClipboard({required bool cut}) {
    this.cut = cut;
    clipboard
      ..clear()
      ..addAll(roots(selected));
    notifyListeners();
  }

  bool cancelSelection() {
    if (selecting) {
      finishMarquee(cancel: true);
    } else if (cut && clipboard.isNotEmpty) {
      clipboard.clear();
      notifyListeners();
    } else if (selected.length > 1) {
      select(selected.last);
    } else {
      return false;
    }
    return true;
  }

  Future<void> loadFolders() async {
    final version = ++_folderVersion;
    try {
      final list = await api.noteFolders();
      if (_disposed || version != _folderVersion) return;
      folderError = null;
      folders
        ..clear()
        ..addEntries(
          list.map((f) => MapEntry(f['id'] as int, f as Map<String, dynamic>)),
        );
    } catch (e) {
      if (version != _folderVersion) return;
      folderError = e is ApiException
          ? e.message
          : 'Не удалось загрузить папки';
    }
    if (!_disposed) notifyListeners();
  }

  Future<void> loadMore([int? folder]) async {
    if (_disposed) return;
    final page = pages[folder] ??= NotePage();
    if (page.loading || !page.more) return;
    page.loading = true;
    page.error = null;
    notifyListeners();
    try {
      final list = await api.notes(beforeId: page.cursor, folderId: folder);
      if (_disposed || pages[folder] != page) return;
      for (final item in list) {
        items.putIfAbsent(item['id'], () => item);
      }
      if (list.isNotEmpty) page.cursor = list.last['id'];
      page.more = list.isNotEmpty;
    } catch (e) {
      page.error = e is ApiException ? e.message : 'Не удалось загрузить файлы';
    } finally {
      page.loading = false;
      if (!_disposed) notifyListeners();
    }
  }

  Future<NoteRef?> createFolder(String name, int? parentId) async {
    final folder = await api.createNoteFolder(name, parentId);
    if (_disposed) return null;
    folders[folder['id']] = folder;
    expanded.addAll(ancestors(parentId));
    final ref = folderRef(folder['id']);
    select(ref);
    return ref;
  }

  Future<void> rename(NoteRef ref, String name) async {
    if (ref.folder) {
      await api.renameNoteFolder(ref.id, name);
      folders[ref.id]?['name'] = name;
    } else {
      final saved = await api.updateNote(ref.id, title: name);
      items[ref.id]?['updated_at'] = saved['updated_at'];
      items[ref.id]?['title'] = name;
      items[ref.id]?['filename'] = saved['filename'];
    }
    if (!_disposed) notifyListeners();
  }

  void remember(Map<String, dynamic> item, {bool created = false}) {
    final int id = item['id'];
    items[id] = item;
    if (created) {
      expanded.addAll(ancestors(item['folder_id']));
      select(noteRef(id));
    } else {
      notifyListeners();
    }
  }

  void remove(Set<NoteRef> refs) {
    bool removed(NoteRef ref) =>
        refs.contains(ref) || containsFolder(refs, parent(ref));
    final deleted = folders.keys.where((id) => removed(folderRef(id))).toSet();
    _beforeMarquee?.removeWhere(removed);
    selected.removeWhere(removed);
    clipboard.removeWhere(removed);
    items.removeWhere((id, _) => removed(noteRef(id)));
    folders.removeWhere((id, _) => deleted.contains(id));
    expanded.removeAll(deleted);
    // Не возвращаем удалённые записи ответом на более ранний запрос.
    pages.removeWhere((id, page) => deleted.contains(id) || page.loading);
    notifyListeners();
  }

  Future<Set<NoteRef>> apply(
    NoteOperation action,
    Set<NoteRef> refs, [
    int? target,
  ]) async {
    final entries =
        action == NoteOperation.restore || action == NoteOperation.purge
        ? refs
        : roots(refs).toSet();
    final result = await api.changeNotes(
      action,
      noteIds: [
        for (final ref in entries)
          if (!ref.folder) ref.id,
      ],
      folderIds: [
        for (final ref in entries)
          if (ref.folder) ref.id,
      ],
      target: target,
    );
    if (_disposed) return {};
    switch (action) {
      case NoteOperation.delete:
        remove(entries);
      case NoteOperation.move:
        _moved({target: entries});
      case NoteOperation.copy:
        final copies = <NoteRef>{
          for (final id in result?['note_ids'] ?? []) noteRef(id),
          for (final id in result?['folder_ids'] ?? []) folderRef(id),
        };
        if (entries.any((e) => e.folder)) await loadFolders();
        if (_disposed) return {};
        expanded.addAll(ancestors(target));
        if (entries.any((e) => !e.folder)) {
          pages.remove(target);
          await loadMore(target);
        } else {
          notifyListeners();
        }
        return copies;
      case NoteOperation.restore:
        _folderVersion++;
        folderError = null;
        folders.clear();
        for (final folder in result!['folders']) {
          folders[folder['id']] = folder;
        }
        for (final item in result['items']) {
          items[item['id']] = item;
        }
        for (final ref in entries) {
          expanded.addAll(ancestors(parent(ref)));
        }
        notifyListeners();
      case NoteOperation.purge:
        break;
    }
    return entries;
  }

  Future<void> moveBack(Map<int?, Set<NoteRef>> groups) async {
    await api.moveGroups([
      for (final group in groups.entries)
        {
          'folder_id': group.key,
          'note_ids': [
            for (final ref in group.value)
              if (!ref.folder) ref.id,
          ],
          'folder_ids': [
            for (final ref in group.value)
              if (ref.folder) ref.id,
          ],
        },
    ]);
    if (!_disposed) _moved(groups);
  }

  void _moved(Map<int?, Set<NoteRef>> groups) {
    selected.clear();
    for (final group in groups.entries) {
      for (final ref in group.value) {
        if (ref.folder) {
          folders[ref.id]!['parent_id'] = group.key;
        } else {
          if (items.containsKey(ref.id)) {
            items[ref.id]!['folder_id'] = group.key;
          } else {
            pages.remove(group.key);
          }
        }
      }
      if (cut) clipboard.removeAll(group.value);
      selected.addAll(group.value);
      expanded.addAll(ancestors(group.key));
    }
    _anchor = selected.firstOrNull;
    notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    super.dispose();
  }
}
