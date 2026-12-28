import 'api.dart';

// У каждого открытого списка своя страница. Запоздалый ответ другого
// списка не может добавить задачи в текущий.
class TaskList {
  TaskList([this.companyId]);

  final int? companyId;
  final items = <dynamic>[];
  bool _loading = false;
  bool _end = false;

  Future<bool> loadMore(Api api) async {
    if (_loading || _end) return false;
    _loading = true;
    try {
      final page = await api.tasks(
        companyId,
        beforeId: items.lastOrNull?['id'] ?? 0,
      );
      _end = page.isEmpty;
      items.addAll(page);
      return page.isNotEmpty;
    } finally {
      _loading = false;
    }
  }
}
