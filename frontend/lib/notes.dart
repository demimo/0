import 'dart:async';

import 'package:material_ui/material_ui.dart';

import 'api.dart';

class Notes extends ChangeNotifier {
  Notes(this.api);

  final Api api;
  final text = TextEditingController();
  final items = <Map<String, dynamic>>[];
  int? id;
  String title = '';
  bool get isOpen => title.isNotEmpty;
  bool loading = false;
  bool more = true;
  bool opening = false;
  String? listError;
  String? saveError;

  Timer? _timer;
  Future<bool>? _saving;
  bool _dirty = false;
  bool _disposed = false;
  bool get pending => _dirty || _saving != null;

  String _error(Object e) =>
      e is ApiException ? e.message : 'Нет связи с сервером';

  Future<void> loadMore() async {
    if (loading || !more || _disposed) return;
    loading = true;
    listError = null;
    notifyListeners();
    try {
      final page = await api.notes(
        beforeId: items.isEmpty ? 0 : items.last['id'],
      );
      if (_disposed) return;
      final known = items.map((n) => n['id']).toSet();
      items.addAll(
        page.cast<Map<String, dynamic>>().where(
          (n) => !known.contains(n['id']),
        ),
      );
      more = page.isNotEmpty;
    } catch (e) {
      listError = _error(e);
    } finally {
      loading = false;
      if (!_disposed) notifyListeners();
    }
  }

  Future<bool> open([int? noteId]) async {
    if (opening) return false;
    if (noteId != null && id == noteId) return true;
    opening = true;
    try {
      if ((pending && !await save()) || _disposed) return false;
      if (noteId == null) {
        id = null;
        title = 'Новая заметка';
        text.clear();
        _dirty = true;
        unawaited(save());
      } else {
        notifyListeners();
        final note = await api.note(noteId);
        if (_disposed) return false;
        _remember(note);
        text.text = note['content'];
      }
      return true;
    } catch (e) {
      if (e is ApiException && e.status == 404) {
        items.removeWhere((n) => n['id'] == noteId);
      }
      rethrow;
    } finally {
      opening = false;
      if (!_disposed) notifyListeners();
    }
  }

  void _remember(Map<String, dynamic> note) {
    if (!_dirty || id == null) title = note['title'];
    id = note['id'];
    final content = note['content'] as String;
    final index = items.indexWhere((n) => n['id'] == id);
    final entry = {
      'id': id,
      'title': title,
      'updated_at': note['updated_at'],
      'preview': content.characters.take(100).toString(),
    };
    if (index < 0) {
      items.insert(0, entry);
    } else {
      items[index] = entry;
    }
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
            ? await api.createNote(text.text)
            : await api.updateNote(id!, title: title, content: text.text);
        if (_disposed) return false;
        _remember(note);
      }
      return true;
    } catch (e) {
      _dirty = true;
      saveError = _error(e);
      return false;
    }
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
        items.removeWhere((n) => n['id'] == id);
      }
      id = null;
      title = '';
      text.clear();
    } finally {
      opening = false;
      if (!_disposed) notifyListeners();
    }
  }

  @override
  void dispose() {
    _disposed = true;
    _timer?.cancel();
    text.dispose();
    super.dispose();
  }
}
