import 'dart:async';

import 'package:file_picker/file_picker.dart';
import 'package:material_ui/material_ui.dart';

import 'api.dart';
import 'note_tree.dart';

class Notes extends ChangeNotifier {
  Notes(this.api, {this.onMessage}) : tree = NoteTree(api);
  final void Function(String message, bool canUndo)? onMessage;

  final _history = <({Set<NoteRef> refs, Future<void> Function() revert})>[];
  bool get canUndo => _history.isNotEmpty;
  int documentVersion = 0;
  String? get fileType => tree.items[id]?['file_type'];
  bool get isFile => fileType != null && tree.items[id]?['editable'] != true;
  String get filename => id == null ? title : tree.filename(id!);
  final _tabs = <int, TextSelection>{};
  List<int> get tabs => _tabs.keys.toList();
  String? uploading;
  final trash = <NoteRef, Map<String, dynamic>>{};
  String? trashError;
  bool showingTrash = false;
  bool trashLoading = false;
  int _trashVersion = 0;

  void _record(
    String message,
    Set<NoteRef> refs,
    Future<void> Function() revert,
  ) {
    if (_disposed || refs.isEmpty) return;
    if (_history.length >= 30) _history.removeAt(0);
    _history.add((refs: refs, revert: revert));
    onMessage?.call(message, true);
    notifyListeners();
  }

  void _created(String message, Set<NoteRef> refs) {
    _record(message, refs, () => _delete(refs));
  }

  Future<void> undo() async {
    if (!canUndo || opening || _disposed) return;
    await _change(() async {
      final entry = _history.last;
      try {
        await entry.revert();
        if (_disposed) return;
        _history.removeLast();
        onMessage?.call('Действие отменено', false);
      } catch (e) {
        if (_disposed) return;
        if (e is ApiException && e.status == 404) _history.removeLast();
        onMessage?.call('Не удалось отменить действие. ${_error(e)}', false);
      }
    });
  }

  void showFiles() {
    if (!showingTrash) return;
    showingTrash = false;
    _trashVersion++;
    trashLoading = false;
    notifyListeners();
  }

  Future<void> loadTrash() async {
    showingTrash = true;
    final version = ++_trashVersion;
    trashLoading = true;
    trashError = null;
    notifyListeners();
    try {
      final list = await api.trash();
      if (_disposed || version != _trashVersion) return;
      trash.clear();
      for (final item in list) {
        trash[(folder: item['folder'] as bool, id: item['id'] as int)] = item;
      }
    } catch (e) {
      if (version == _trashVersion) trashError = _error(e);
    } finally {
      if (!_disposed && version == _trashVersion) {
        trashLoading = false;
        notifyListeners();
      }
    }
  }

  final Api api;
  final NoteTree tree;
  final text = TextEditingController();
  Iterable<Map<String, dynamic>> get items => tree.items.values;
  int? id;
  int? _newFolderId;
  String title = '';
  bool get isOpen => title.isNotEmpty;
  bool opening = false;
  String? saveError;
  bool conflict = false;

  Timer? _timer;
  Future<bool>? _saving;
  bool _dirty = false;
  bool _disposed = false;
  bool get pending => _dirty || _saving != null;

  String _error(Object e) =>
      e is ApiException ? e.message : 'Нет связи с сервером';

  Future<bool> open([int? noteId, int? folderId]) async {
    if (opening) return false;
    if (noteId != null && id == noteId) return true;
    opening = true;
    notifyListeners();
    try {
      if ((pending && !await save()) || _disposed) return false;
      if (id != null) _tabs[id!] = text.selection;
      if (noteId == null) {
        documentVersion++;
        id = null;
        _newFolderId = folderId;
        title = 'Новая заметка';
        text.clear();
        _dirty = true;
        unawaited(save());
      } else {
        final note = await api.note(noteId);
        if (_disposed) return false;
        documentVersion++;
        _remember(note);
        final selection = _tabs[noteId]!;
        final String content = note['content'];
        text.value = TextEditingValue(
          text: content,
          selection: selection.isValid && selection.end <= content.length
              ? selection
              : const TextSelection.collapsed(offset: 0),
        );
      }
      return true;
    } catch (e) {
      if (!_disposed &&
          e is ApiException &&
          e.status == 404 &&
          noteId != null) {
        tree.remove({noteRef(noteId)});
        _tabs.remove(noteId);
      }
      rethrow;
    } finally {
      opening = false;
      if (!_disposed) notifyListeners();
    }
  }

  void _remember(Map<String, dynamic> note, {bool created = false}) {
    if (!_dirty || id == null) title = note['title'];
    id = note['id'];
    _tabs.putIfAbsent(id!, () => const TextSelection.collapsed(offset: 0));
    final content = note['content'] as String;
    tree.remember({
      'id': id,
      'folder_id': note['folder_id'],
      'title': note['title'],
      'updated_at': note['updated_at'],
      'preview': content.characters.take(100).toString(),
      'editable': ?note['editable'],
      'filename': ?note['filename'],
      'file_type': ?note['file_type'],
      'file_size': ?note['file_size'],
    }, created: created);
    if (created) _created('Заметка создана', {noteRef(id!)});
  }

  Future<void> switchTab(int tab) async {
    try {
      if (await open(tab) && !_disposed) tree.reveal(noteRef(tab));
    } catch (e) {
      if (!_disposed) onMessage?.call(_error(e), false);
    }
  }

  Future<void> closeTab(int tab) async {
    if (opening || !_tabs.containsKey(tab)) return;
    if (tab == id) {
      final remaining = tabs;
      final index = remaining.indexOf(tab);
      remaining.removeAt(index);
      if (remaining.isEmpty) {
        await _change(() async => _clear());
      } else {
        await switchTab(remaining[index.clamp(0, remaining.length - 1)]);
      }
      if (id == tab || _disposed) return;
    }
    _tabs.remove(tab);
    notifyListeners();
  }

  Future<void> rename(String name) async {
    if (id == null || opening || name == title) return;
    final ref = noteRef(id!);
    final old = title;
    title = name;
    changed();
    if (await save() && !_disposed) _renamed(ref, old);
  }

  void _renamed(NoteRef ref, String old) {
    _record('Название изменено', {ref}, () async {
      await tree.rename(ref, old);
      if (!ref.folder && id == ref.id) title = old;
    });
  }

  Future<void> renameEntry(NoteRef ref, String name) async {
    if (!ref.folder && id == ref.id) return rename(name);
    await _change(() async {
      final old = tree.name(ref);
      await tree.rename(ref, name);
      _renamed(ref, old);
    });
  }

  Future<void> createFolder(String name, int? parent) => _change(() async {
    final ref = await tree.createFolder(name, parent);
    if (ref != null) _created('Папка создана', {ref});
  });

  Future<void> upload(List<PlatformFile> files, int? folder) async {
    if (files.isEmpty) return;
    await _change(() async {
      final added = <NoteRef>{};
      String? error;
      for (final file in files) {
        if (_disposed) return;
        uploading = file.name;
        notifyListeners();
        try {
          final bytes = await file.readAsBytes();
          if (_disposed) return;
          final item = await api.uploadFile(file.name, bytes, folder);
          if (_disposed) return;
          final content = item.remove('content') as String?;
          if (content != null) {
            item['preview'] = content.characters.take(100).toString();
          }
          tree.remember(item, created: true);
          added.add(noteRef(item['id']));
        } catch (e) {
          error = '${file.name} — ${_error(e)}';
        }
      }
      uploading = null;
      if (added.isNotEmpty) {
        _created(
          error == null
              ? (added.length == 1
                    ? 'Файл загружен'
                    : 'Загружено файлов: ${added.length}')
              : 'Загружено ${added.length} из ${files.length}. $error',
          added,
        );
      } else {
        onMessage?.call('Не удалось загрузить файлы. $error', false);
      }
    });
  }

  void changed() {
    final wasPending = pending;
    _dirty = true;
    _timer?.cancel();
    _timer = Timer(const Duration(milliseconds: 500), save);
    if (!wasPending) notifyListeners();
  }

  Future<bool> save() {
    _timer?.cancel();
    if (_saving != null) return _saving!;
    if (conflict) return Future.value(false);
    if (!_dirty) return Future.value(true);
    saveError = null;
    _saving = _write().whenComplete(() {
      _saving = null;
      if (!_disposed) notifyListeners();
    });
    notifyListeners();
    return _saving!;
  }

  // Пока запрос выполняется, пользователь продолжает писать. Следующий запрос
  // отправляем только после ответа, чтобы старый текст не затёр новый.
  Future<bool> _write() async {
    try {
      while (_dirty && !_disposed) {
        _dirty = false;
        final current = tree.items[id];
        final editable = current != null && current['editable'] == true;
        final note = id == null
            ? await api.createNote(text.text, folderId: _newFolderId)
            : await api.updateNote(
                id!,
                title: editable && current['title'] == title ? null : title,
                content: isFile ? null : text.text,
                ifUpdatedAt: editable ? current['updated_at'] : null,
              );
        if (_disposed) return false;
        _remember(note, created: id == null);
      }
      return true;
    } catch (e) {
      _dirty = true;
      conflict = e is ApiException && e.status == 409 && !isFile;
      saveError = _error(e);
      return false;
    }
  }

  Future<void> saveCopy() async {
    if (!conflict || opening || _disposed) return;
    opening = true;
    _timer?.cancel();
    notifyListeners();
    try {
      final copy = await api.createNote(
        text.text,
        folderId: tree.items[id]?['folder_id'],
      );
      if (_disposed) return;
      conflict = _dirty = false;
      saveError = null;
      _remember(copy, created: true);
    } catch (e) {
      saveError = _error(e);
    } finally {
      opening = false;
      if (!_disposed) notifyListeners();
    }
  }

  // Сначала завершаем автосохранение, чтобы запоздалый ответ не вернул
  // заметку в исходную папку или не восстановил её после удаления.
  Future<void> _change(Future<void> Function() action) async {
    if (opening || _disposed) return;
    opening = true;
    notifyListeners();
    try {
      if (!await save() || _disposed) return;
      await action();
    } finally {
      opening = false;
      if (!_disposed) notifyListeners();
    }
  }

  Future<void> _delete(Set<NoteRef> refs) async {
    await tree.apply(NoteOperation.delete, refs);
    if (_disposed) return;
    _tabs.removeWhere((tab, _) => !tree.items.containsKey(tab));
    if (id != null && !tree.items.containsKey(id)) _clear();
    if (showingTrash) await loadTrash();
  }

  Future<void> _restore(Set<NoteRef> refs) async {
    await tree.apply(NoteOperation.restore, refs);
    trash.removeWhere((ref, _) => refs.contains(ref));
  }

  Future<void> apply(NoteOperation action, Set<NoteRef> refs, [int? target]) =>
      _change(() async {
        if (refs.isEmpty) return;
        switch (action) {
          case NoteOperation.move:
            final groups = <int?, Set<NoteRef>>{};
            for (final ref in tree.roots(refs)) {
              (groups[tree.parent(ref)] ??= {}).add(ref);
            }
            final moved = await tree.apply(action, refs, target);
            _record(
              'Перемещено: ${moved.length}',
              moved,
              () => tree.moveBack(groups),
            );
          case NoteOperation.copy:
            final copies = await tree.apply(action, refs, target);
            _created('Создано копий: ${copies.length}', copies);
          case NoteOperation.delete:
            final roots = tree.roots(refs).toSet();
            await _delete(roots);
            _record(
              'Перемещено в корзину: ${roots.length}',
              roots,
              () => _restore(roots),
            );
          case NoteOperation.restore:
            await _restore(refs);
            _created('Восстановлено: ${refs.length}', refs);
          case NoteOperation.purge:
            await tree.apply(action, refs);
            if (_disposed) return;
            trash.removeWhere((ref, _) => refs.contains(ref));
            _history.removeWhere((entry) => entry.refs.any(refs.contains));
            onMessage?.call('Удалено навсегда: ${refs.length}', false);
        }
      });

  void _clear() {
    id = null;
    title = '';
    text.clear();
  }

  Future<void> close({bool delete = false}) async {
    if (delete && id != null) {
      await apply(NoteOperation.delete, {noteRef(id!)});
    } else if (id != null) {
      await closeTab(id!);
    } else {
      await _change(() async {
        _tabs.remove(id);
        _clear();
      });
    }
  }

  @override
  void dispose() {
    _disposed = true;
    _timer?.cancel();
    tree.dispose();
    text.dispose();
    super.dispose();
  }
}
