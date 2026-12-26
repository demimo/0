import 'package:material_ui/material_ui.dart';

import '../api.dart';
import '../widgets/avatar.dart';
import '../widgets/new_task_dialog.dart';
import '../widgets/workspace.dart';
import 'task_screen.dart';

class TasksScreen extends StatefulWidget {
  final Api api;
  final OpenPage onOpen;
  const TasksScreen({super.key, required this.api, required this.onOpen});

  @override
  State<TasksScreen> createState() => _TasksScreenState();
}

class _TasksScreenState extends State<TasksScreen> {
  List<dynamic> _companies = [];
  int _selected = 0;
  List<dynamic> _tasks = [];
  List<dynamic> _members = [];
  Map<int, Map<String, dynamic>> _profiles = {};
  bool _loading = true;
  bool _loadingMore = false;
  bool _tasksEnd = false;

  bool get _personal => _selected == 0;

  @override
  void initState() {
    super.initState();
    _loadCompanies();
  }

  Future<void> _loadCompanies() async {
    await _run(() async {
      final companies = await widget.api.myCompanies();
      if (!mounted) return;
      setState(() => _companies = companies);
      await _select(0);
    });
    if (mounted) setState(() => _loading = false);
  }

  Future<void> _select(int selected) async {
    await _run(() async {
      if (selected == 0) {
        final tasks = await widget.api.personalTasks();
        if (!mounted) return;
        setState(() {
          _selected = 0;
          _tasks = tasks;
          _tasksEnd = false;
          _members = [];
          _profiles = {};
        });
        return;
      }

      final tasks = await widget.api.companyTasks(selected);
      final members = await widget.api.members(selected);

      final profiles = await widget.api.profiles(
        members.map((m) => m['profile_id'] as int),
      );

      if (!mounted) return;
      setState(() {
        _selected = selected;
        _tasks = tasks;
        _tasksEnd = false;
        _members = members;
        _profiles = profiles;
      });
    });
  }

  Future<void> _loadMore() async {
    if (_loadingMore || _tasksEnd || _tasks.isEmpty) return;
    _loadingMore = true;

    await _run(() async {
      final beforeId = _tasks.last['id'] as int;
      final more = _personal
          ? await widget.api.personalTasks(beforeId: beforeId)
          : await widget.api.companyTasks(_selected, beforeId: beforeId);

      if (!mounted) return;
      if (more.isEmpty) {
        _tasksEnd = true;
        return;
      }

      setState(() => _tasks.addAll(more));
    });
    _loadingMore = false;
  }

  String _name(int profileId) =>
      _profiles[profileId]?['display_name'] as String? ?? '—';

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

  Future<void> _openTask(int taskId) async {
    await widget.onOpen(
      TaskScreen(
        api: widget.api,
        personal: _personal,
        taskId: taskId,
        members: _members,
        profiles: _profiles,
      ),
    );
    if (mounted) await _select(_selected);
  }

  Future<void> _newTask() async {
    final selected = _selected;
    final draft = await showNewTaskDialog(
      context,
      members: _personal
          ? null
          : {
              for (final m in _members)
                m['profile_id'] as int: _name(m['profile_id']),
            },
    );
    if (draft == null || !mounted) return;

    await _run(() async {
      if (selected == 0) {
        await widget.api.createPersonalTask(draft.title, draft.description);
      } else {
        await widget.api.createTask(
          selected,
          draft.title,
          draft.description,
          draft.responsibleId!,
        );
      }
      if (mounted && _selected == selected) await _select(selected);
    });
  }

  @override
  Widget build(BuildContext context) {
    final colors = Theme.of(context).colorScheme;
    return Scaffold(
      appBar: AppBar(
        title: const Text('Задачи'),
        actions: [
          IconButton(
            tooltip: 'Новая задача',
            onPressed: _loading ? null : _newTask,
            icon: const Icon(Icons.add),
          ),
          const SizedBox(width: 6),
        ],
      ),
      body: _loading
          ? const Center(child: CircularProgressIndicator())
          : NotificationListener<ScrollNotification>(
              onNotification: (n) {
                if (n.metrics.extentAfter < 300) _loadMore();
                return false;
              },
              child: ListView(
                padding: const EdgeInsets.all(10),
                children: [
                  DropdownButtonFormField<int>(
                    initialValue: _selected,
                    isExpanded: true,
                    decoration: const InputDecoration(
                      isDense: true,
                      labelText: 'Список',
                    ),
                    items: [
                      const DropdownMenuItem(value: 0, child: Text('Личные')),
                      for (final c in _companies)
                        DropdownMenuItem(
                          value: c['id'] as int,
                          child: Text(
                            c['name'],
                            overflow: TextOverflow.ellipsis,
                          ),
                        ),
                    ],
                    onChanged: (v) => _select(v!),
                  ),
                  const SizedBox(height: 12),
                  if (_tasks.isEmpty)
                    Padding(
                      padding: const EdgeInsets.all(20),
                      child: Text(
                        'Задач пока нет',
                        textAlign: TextAlign.center,
                        style: TextStyle(color: colors.onSurfaceVariant),
                      ),
                    ),
                  for (final t in _tasks)
                    Card(
                      margin: const EdgeInsets.only(bottom: 6),
                      child: ListTile(
                        horizontalTitleGap: 10,
                        contentPadding: const EdgeInsets.symmetric(
                          horizontal: 12,
                          vertical: 2,
                        ),
                        leading: _personal
                            ? Icon(
                                switch (t['status']) {
                                  'done' => Icons.check_circle_outline,
                                  'in_progress' => Icons.timelapse,
                                  _ => Icons.radio_button_unchecked,
                                },
                                size: 20,
                                color: colors.primary,
                              )
                            : Avatar(
                                api: widget.api,
                                profile: _profiles[t['responsible_id']],
                                radius: 14,
                              ),
                        title: Text(
                          t['title'],
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                        ),
                        subtitle: Text(
                          [
                            statusName(t['status']),
                            if (!_personal)
                              'Поставил: ${_name(t['author_id'])} · Ответственный: ${_name(t['responsible_id'])}',
                          ].join(' · '),
                          maxLines: 3,
                          overflow: TextOverflow.ellipsis,
                        ),
                        onTap: () => _openTask(t['id']),
                      ),
                    ),
                  TextButton.icon(
                    onPressed: _newTask,
                    icon: const Icon(Icons.add, size: 18),
                    label: const Text('Новая задача'),
                  ),
                ],
              ),
            ),
    );
  }
}

String statusName(String status) {
  return switch (status) {
    'new' => 'Новая',
    'in_progress' => 'В работе',
    'done' => 'Готово',
    _ => status,
  };
}
