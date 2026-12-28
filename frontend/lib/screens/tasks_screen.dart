import 'package:material_ui/material_ui.dart';

import '../api.dart';
import '../task_list.dart';
import '../widgets/screen_actions.dart';
import '../widgets/app_dropdown.dart';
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

class _TasksScreenState extends State<TasksScreen>
    with ScreenActions<TasksScreen> {
  List<dynamic> _companies = [];
  int _selected = 0;
  TaskList _tasks = TaskList();
  CompanyMembers _members = const CompanyMembers();
  bool _loading = true;
  int _selectionVersion = 0;

  bool get _personal => _selected == 0;

  @override
  void initState() {
    super.initState();
    _loadCompanies();
  }

  Future<void> _loadCompanies() async {
    await runAction(() async {
      final companies = await widget.api.myCompanies();
      if (!mounted) return;
      setState(() => _companies = companies);
      await _select(0);
    });
    if (mounted) setState(() => _loading = false);
  }

  Future<void> _select(int selected) => runAction(() async {
    final version = ++_selectionVersion;
    final tasks = TaskList(selected == 0 ? null : selected);
    await tasks.loadMore(widget.api);
    final members = selected == 0
        ? const CompanyMembers()
        : await widget.api.members(selected);
    if (!mounted || version != _selectionVersion) return;
    setState(() {
      _selected = selected;
      _tasks = tasks;
      _members = members;
    });
  });

  Future<void> _loadMore() => runAction(() async {
    if (await _tasks.loadMore(widget.api) && mounted) setState(() {});
  });

  Future<void> _openTask(int taskId) async {
    await widget.onOpen(
      TaskScreen(
        api: widget.api,
        personal: _personal,
        taskId: taskId,
        members: _members,
      ),
    );
    if (mounted) await _select(_selected);
  }

  Future<void> _newTask() async {
    final selected = _selected;
    final draft = await showNewTaskDialog(
      context,
      members: _personal ? null : _members.names,
    );
    if (draft == null || !mounted) return;

    await runAction(() async {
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
                  AppDropdown<int>(
                    label: 'Список',
                    value: _selected,
                    options: {
                      0: 'Личные',
                      for (final c in _companies)
                        c['id'] as int: c['name'] as String,
                    },
                    leading: (id) => Icon(
                      id == 0 ? Icons.person_outline : Icons.business_outlined,
                    ),
                    onChanged: _select,
                  ),
                  const SizedBox(height: 12),
                  if (_tasks.items.isEmpty)
                    Padding(
                      padding: const EdgeInsets.all(20),
                      child: Text(
                        'Задач пока нет',
                        textAlign: TextAlign.center,
                        style: TextStyle(color: colors.onSurfaceVariant),
                      ),
                    ),
                  for (final t in _tasks.items)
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
                                profile: _members.profiles[t['responsible_id']],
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
                            if (!_personal) _members.taskPeople(t),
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
