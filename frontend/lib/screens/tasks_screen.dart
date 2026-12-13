import 'package:material_ui/material_ui.dart';

import '../api.dart';
import '../widgets/avatar.dart';
import 'task_screen.dart';

// TasksScreen — задачи. Сверху выбирается, чьи задачи смотреть: личные или одной из компаний.
class TasksScreen extends StatefulWidget {
  final Api api;
  const TasksScreen({super.key, required this.api});

  @override
  State<TasksScreen> createState() => _TasksScreenState();
}

class _TasksScreenState extends State<TasksScreen> {
  List<dynamic> _companies = [];
  int _selected = 0; // 0 — личные задачи, иначе id компании
  List<dynamic> _tasks = [];
  List<dynamic> _members = []; // участники выбранной компании; у личных — пусто
  Map<int, Map<String, dynamic>> _profiles = {}; // профиль участника по id
  bool _loading = true;
  bool _loadingMore = false; // идёт загрузка следующей порции задач
  bool _tasksEnd = false; // задач больше нет

  bool get _personal => _selected == 0;

  @override
  void initState() {
    super.initState();
    _loadCompanies();
  }

  // загружаем мои компании и сразу показываем личные задачи
  Future<void> _loadCompanies() async {
    await _run(() async {
      final companies = await widget.api.myCompanies();
      setState(() => _companies = companies);
      await _select(0);
    });
    if (mounted) setState(() => _loading = false);
  }

  // загружаем задачи выбранного: личные или компании вместе с её участниками
  Future<void> _select(int selected) async {
    await _run(() async {
      // личные задачи
      if (selected == 0) {
        final tasks = await widget.api.personalTasks();
        setState(() {
          _selected = 0;
          _tasks = tasks;
          _tasksEnd = false;
          _members = [];
          _profiles = {};
        });
        return;
      }

      // задачи компании и её участники
      final tasks = await widget.api.companyTasks(selected);
      final members = await widget.api.members(selected);

      // имена и аватары участников — одним запросом
      final profiles = await widget.api.profiles(
        members.map((m) => m['profile_id'] as int),
      );

      setState(() {
        _selected = selected;
        _tasks = tasks;
        _tasksEnd = false;
        _members = members;
        _profiles = profiles;
      });
    });
  }

  // догружаем следующую порцию задач — старше последней полученной
  Future<void> _loadMore() async {
    if (_loadingMore || _tasksEnd || _tasks.isEmpty) return;
    _loadingMore = true;

    await _run(() async {
      final beforeId = _tasks.last['id'] as int;
      final more = _personal
          ? await widget.api.personalTasks(beforeId: beforeId)
          : await widget.api.companyTasks(_selected, beforeId: beforeId);

      // больше задач нет — больше не спрашиваем
      if (more.isEmpty) {
        _tasksEnd = true;
        return;
      }

      setState(() => _tasks.addAll(more));
    });
    _loadingMore = false;
  }

  // имя участника по id профиля
  String _name(int profileId) =>
      _profiles[profileId]?['display_name'] as String? ?? '—';

  // выполняет действие; ошибку показывает внизу
  Future<void> _run(Future<void> Function() action) async {
    try {
      await action();
    } on ApiException catch (e) {
      _toast(e.message);
    } catch (e) {
      _toast('нет связи с сервером');
    }
  }

  void _toast(String text) {
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));
  }

  // открывает задачу; после возврата список обновляется
  Future<void> _openTask(int taskId) async {
    await Navigator.push(
      context,
      MaterialPageRoute(
        builder: (_) => TaskScreen(
          api: widget.api,
          personal: _personal,
          taskId: taskId,
          members: _members,
          profiles: _profiles,
        ),
      ),
    );
    await _select(_selected);
  }

  // диалог новой задачи; у личной ответственного не выбирают — это сам автор
  Future<void> _newTask() async {
    final title = TextEditingController();
    final description = TextEditingController();
    int? responsibleId;

    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setDialogState) => AlertDialog(
          title: Text(_personal ? 'Новая личная задача' : 'Новая задача'),
          content: SizedBox(
            width: 400,
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                TextField(
                  controller: title,
                  decoration: const InputDecoration(labelText: 'Название'),
                ),
                TextField(
                  controller: description,
                  maxLines: 3,
                  decoration: const InputDecoration(labelText: 'Описание'),
                ),
                if (!_personal) ...[
                  const SizedBox(height: 12),
                  DropdownButtonFormField<int>(
                    initialValue: responsibleId,
                    decoration: const InputDecoration(
                      labelText: 'Ответственный',
                    ),
                    items: [
                      for (final m in _members)
                        DropdownMenuItem(
                          value: m['profile_id'] as int,
                          child: Text(_name(m['profile_id'])),
                        ),
                    ],
                    onChanged: (v) => setDialogState(() => responsibleId = v),
                  ),
                ],
              ],
            ),
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(ctx, false),
              child: const Text('Отмена'),
            ),
            FilledButton(
              onPressed: () => Navigator.pop(ctx, true),
              child: const Text('Создать'),
            ),
          ],
        ),
      ),
    );
    if (ok != true) return;

    await _run(() async {
      // личная задача
      if (_personal) {
        await widget.api.createPersonalTask(
          title.text.trim(),
          description.text,
        );
        await _select(0);
        return;
      }

      // задача компании: ответственный обязателен
      if (responsibleId == null) {
        _toast('выберите ответственного');
        return;
      }
      await widget.api.createTask(
        _selected,
        title.text.trim(),
        description.text,
        responsibleId!,
      );
      await _select(_selected);
    });
  }

  @override
  Widget build(BuildContext context) {
    if (_loading) {
      return Scaffold(
        appBar: AppBar(title: const Text('Задачи')),
        body: const Center(child: CircularProgressIndicator()),
      );
    }

    return Scaffold(
      appBar: AppBar(title: const Text('Задачи')),
      floatingActionButton: FloatingActionButton.extended(
        onPressed: _newTask,
        icon: const Icon(Icons.add),
        label: const Text('Новая задача'),
      ),
      // долистали почти до конца — догружаем следующую порцию задач
      body: NotificationListener<ScrollNotification>(
        onNotification: (n) {
          if (n.metrics.extentAfter < 300) _loadMore();
          return false;
        },
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            Center(
              child: ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 720),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    // чьи задачи смотреть: личные или компании
                    DropdownButtonFormField<int>(
                      initialValue: _selected,
                      decoration: const InputDecoration(labelText: 'Задачи'),
                      items: [
                        const DropdownMenuItem(value: 0, child: Text('Личные')),
                        for (final c in _companies)
                          DropdownMenuItem(
                            value: c['id'] as int,
                            child: Text(c['name']),
                          ),
                      ],
                      onChanged: (v) => _select(v!),
                    ),
                    const SizedBox(height: 16),
                    if (_tasks.isEmpty)
                      const Padding(
                        padding: EdgeInsets.all(24),
                        child: Text(
                          'Задач пока нет',
                          textAlign: TextAlign.center,
                        ),
                      ),
                    for (final t in _tasks)
                      Card(
                        child: ListTile(
                          // у личной задачи людей не показываем — это всегда вы
                          leading: _personal
                              ? null
                              : Avatar(
                                  api: widget.api,
                                  profile: _profiles[t['responsible_id']],
                                ),
                          title: Text(t['title']),
                          subtitle: _personal
                              ? null
                              : Text(
                                  'Поставил: ${_name(t['author_id'])} · Ответственный: ${_name(t['responsible_id'])}',
                                ),
                          trailing: Chip(label: Text(statusName(t['status']))),
                          onTap: () => _openTask(t['id']),
                        ),
                      ),
                    const SizedBox(
                      height: 80,
                    ), // место под кнопку «Новая задача»
                  ],
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

// statusName — подпись статуса задачи для экрана.
String statusName(String status) {
  return switch (status) {
    'new' => 'Новая',
    'in_progress' => 'В работе',
    'done' => 'Готово',
    _ => status,
  };
}
