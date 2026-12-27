import 'dart:async';

import 'package:material_ui/material_ui.dart';

import 'api.dart';
import 'note_tree.dart';

class Notes extends ChangeNotifier {
  Notes(this.api) : tree = NoteTree(api);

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
      if (noteId == null) {
        id = null;
        _newFolderId = folderId;
        title = 'Новая заметка';
        text.clear();
        _dirty = true;
        unawaited(save());
      } else {
        final note = await api.note(noteId);
        if (_disposed) return false;
        _remember(note);
        text.text = note['content'];
      }
      return true;
    } catch (e) {
      if (!_disposed &&
          e is ApiException &&
          e.status == 404 &&
          noteId != null) {
        tree.remove({noteRef(noteId)});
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
    final content = note['content'] as String;
    tree.remember({
      'id': id,
      'folder_id': note['folder_id'],
      'title': title,
      'updated_at': note['updated_at'],
      'preview': content.characters.take(100).toString(),
    }, created: created);
  }

  void rename(String name) {
    title = name;
    changed();
    unawaited(save());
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
        final note = id == null
            ? await api.createNote(text.text, folderId: _newFolderId)
            : await api.updateNote(id!, title: title, content: text.text);
        if (_disposed) return false;
        _remember(note, created: id == null);
      }
      return true;
    } catch (e) {
      _dirty = true;
      saveError = _error(e);
      return false;
    }
  }

  // Сначала завершаем автосохранение, чтобы запоздалый ответ не вернул
  // заметку в исходную папку или не восстановил её после удаления.
  Future<void> apply(
    NoteOperation action,
    Set<NoteRef> refs, [
    int? target,
  ]) async {
    if (opening) return;
    opening = true;
    notifyListeners();
    try {
      if (!await save() || _disposed) return;
      await tree.apply(action, refs, target);
      if (!_disposed &&
          action == NoteOperation.delete &&
          id != null &&
          !tree.items.containsKey(id)) {
        _clear();
      }
    } finally {
      opening = false;
      if (!_disposed) notifyListeners();
    }
  }

  void _clear() {
    id = null;
    title = '';
    text.clear();
  }

  Future<void> close({bool delete = false}) async {
    if (opening) return;
    opening = true;
    notifyListeners();
    try {
      if (!await save() || _disposed) return;
      if (delete && id != null) {
        await api.deleteNote(id!);
        if (_disposed) return;
        tree.remove({noteRef(id!)});
      }
      _clear();
    } finally {
      opening = false;
      if (!_disposed) notifyListeners();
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
