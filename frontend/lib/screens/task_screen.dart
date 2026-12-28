import 'package:material_ui/material_ui.dart';

import '../api.dart';
import '../widgets/screen_actions.dart';
import '../widgets/app_dropdown.dart';
import '../widgets/avatar.dart';
import '../widgets/chat_view.dart';
import 'company_screen.dart';
import 'tasks_screen.dart';

class TaskScreen extends StatefulWidget {
  final Api api;
  final bool personal;
  final int taskId;
  final CompanyMembers members;
  final Map<String, dynamic>? initialTask;
  const TaskScreen({
    super.key,
    required this.api,
    required this.personal,
    required this.taskId,
    required this.members,
    this.initialTask,
  });

  @override
  State<TaskScreen> createState() => _TaskScreenState();
}

class _TaskScreenState extends State<TaskScreen>
    with ScreenActions<TaskScreen> {
  Map<String, dynamic>? _task;
  String? _companyName;
  int? _myProfileId;

  final _title = TextEditingController();
  final _description = TextEditingController();

  @override
  void initState() {
    super.initState();
    _load(widget.initialTask);
  }

  @override
  void dispose() {
    _title.dispose();
    _description.dispose();
    super.dispose();
  }

  bool get _personal => widget.personal;
  bool get _admin =>
      const {'owner', 'admin'}.contains(widget.members.role(_myProfileId));
  bool get _canEdit =>
      _task!['author_id'] == _myProfileId ||
      _task!['responsible_id'] == _myProfileId ||
      _admin;

  Widget _person(int profileId, String role) {
    return ListTile(
      contentPadding: EdgeInsets.zero,
      leading: Avatar(
        api: widget.api,
        profile: widget.members.profiles[profileId],
      ),
      title: Text(widget.members.name(profileId)),
      subtitle: Text(role),
    );
  }

  bool get _canDelete => _personal || _admin;

  Future<void> _load([Map<String, dynamic>? initial]) async {
    await runAction(() async {
      final me = await widget.api.myProfile();
      final task = initial ?? await widget.api.task(_personal, widget.taskId);
      final company = _personal
          ? null
          : await widget.api.company(task['company_id']);
      if (!mounted) return;
      setState(() {
        _myProfileId = me['id'];
        _task = task;
        _companyName = company?['name'];
        _title.text = task['title'];
        _description.text = task['description'] ?? '';
      });
    });
  }

  void _openCompany() {
    Navigator.push(
      context,
      MaterialPageRoute(
        builder: (_) =>
            CompanyScreen(api: widget.api, companyId: _task!['company_id']),
      ),
    );
  }

  Future<void> _save() => runAction(() async {
    await widget.api.updateTask(_personal, widget.taskId, {
      'title': _title.text.trim(),
      'description': _description.text,
    });
    await _load();
  }, done: 'Задача сохранена');

  Future<void> _setStatus(String status) => runAction(() async {
    await widget.api.updateTask(_personal, widget.taskId, {'status': status});
    await _load();
  });

  Future<void> _setResponsible(int profileId) => runAction(() async {
    await widget.api.changeResponsible(widget.taskId, profileId);
    await _load();
  }, done: 'Ответственный изменён');

  Future<void> _delete() async {
    final ok = await confirmAction(
      context,
      'Удалить задачу?',
      'Задача будет удалена без возможности восстановления.',
      confirm: 'Удалить',
    );
    if (!mounted || !ok) return;

    await runAction(() async {
      await widget.api.deleteTask(_personal, widget.taskId);
      if (mounted) Navigator.pop(context);
    });
  }

  @override
  Widget build(BuildContext context) {
    if (_task == null) {
      return Scaffold(
        appBar: AppBar(),
        body: const Center(child: CircularProgressIndicator()),
      );
    }

    final details = _details();
    if (_personal) {
      return Scaffold(
        appBar: AppBar(title: Text(_task!['title'])),
        body: details,
      );
    }

    return DefaultTabController(
      length: 2,
      child: Scaffold(
        appBar: AppBar(
          title: Text(_task!['title']),
          bottom: const TabBar(
            tabs: [
              Tab(text: 'Задача'),
              Tab(text: 'Обсуждение'),
            ],
          ),
        ),
        body: TabBarView(
          children: [
            details,
            ChatView(
              path: widget.api.companyTaskMessagesPath(widget.taskId),
              api: widget.api,
              profiles: widget.members.profiles,
              myProfileId: _myProfileId!,
            ),
          ],
        ),
      ),
    );
  }

  Widget _details() {
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 840),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                SectionCard('Статус', [
                  if (_canEdit)
                    SegmentedButton<String>(
                      showSelectedIcon: false,
                      style: SegmentedButton.styleFrom(
                        padding: const EdgeInsets.symmetric(horizontal: 4),
                      ),
                      segments: const [
                        ButtonSegment(value: 'new', label: Text('Новая')),
                        ButtonSegment(
                          value: 'in_progress',
                          label: Text('В работе'),
                        ),
                        ButtonSegment(value: 'done', label: Text('Готово')),
                      ],
                      selected: {_task!['status']},
                      onSelectionChanged: (s) => _setStatus(s.first),
                    )
                  else
                    Text(statusName(_task!['status'])),
                ]),

                if (!_personal)
                  SectionCard('Люди', [
                    ListTile(
                      contentPadding: EdgeInsets.zero,
                      leading: const CircleAvatar(child: Icon(Icons.business)),
                      title: Text(_companyName ?? '…'),
                      subtitle: const Text('Компания'),
                      trailing: const Icon(Icons.chevron_right),
                      onTap: _openCompany,
                    ),
                    _person(_task!['author_id'], 'Поставил'),
                    const SizedBox(height: 8),
                    if (_canEdit)
                      AppDropdown<int>(
                        key: ValueKey(_task!['responsible_id']),
                        label: 'Ответственный',
                        value: _task!['responsible_id'],
                        options: widget.members.names,
                        leading: (id) => Avatar(
                          api: widget.api,
                          profile: widget.members.profiles[id],
                          radius: 12,
                        ),
                        onChanged: (id) {
                          if (id != _task!['responsible_id']) {
                            _setResponsible(id);
                          }
                        },
                      )
                    else
                      _person(_task!['responsible_id'], 'Ответственный'),
                  ]),
                SectionCard('Задача', [
                  TextField(
                    controller: _title,
                    readOnly: !_canEdit,
                    decoration: const InputDecoration(labelText: 'Название'),
                  ),
                  TextField(
                    controller: _description,
                    readOnly: !_canEdit,
                    maxLines: 5,
                    decoration: const InputDecoration(labelText: 'Описание'),
                  ),
                  if (_canEdit)
                    Padding(
                      padding: const EdgeInsets.only(top: 12),
                      child: Align(
                        alignment: Alignment.centerLeft,
                        child: FilledButton.tonal(
                          onPressed: _save,
                          child: const Text('Сохранить'),
                        ),
                      ),
                    ),
                ]),
                if (_canDelete) ...[
                  const SizedBox(height: 16),
                  OutlinedButton(
                    onPressed: _delete,
                    style: OutlinedButton.styleFrom(
                      foregroundColor: Theme.of(context).colorScheme.error,
                    ),
                    child: const Text('Удалить задачу'),
                  ),
                ],
              ],
            ),
          ),
        ),
      ],
    );
  }
}
