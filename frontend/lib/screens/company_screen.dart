import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';

import '../api.dart';
import '../task_list.dart';
import '../widgets/screen_actions.dart';
import '../widgets/app_menu_item.dart';
import '../widgets/avatar.dart';
import '../widgets/chat_view.dart';
import '../widgets/new_task_dialog.dart';
import 'task_screen.dart';
import 'tasks_screen.dart';

class CompanyScreen extends StatefulWidget {
  final Api api;
  final int companyId;
  const CompanyScreen({super.key, required this.api, required this.companyId});

  @override
  State<CompanyScreen> createState() => _CompanyScreenState();
}

class _CompanyScreenState extends State<CompanyScreen>
    with ScreenActions<CompanyScreen> {
  Map<String, dynamic>? _company;
  CompanyMembers _members = const CompanyMembers();
  late TaskList _tasks;
  int? _myProfileId;

  final _name = TextEditingController();
  final _secretCode = TextEditingController();

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _name.dispose();
    _secretCode.dispose();
    super.dispose();
  }

  String get _myRole => _members.role(_myProfileId);

  bool get _isOwner => _myRole == 'owner';
  bool get _isAdmin => _myRole == 'owner' || _myRole == 'admin';

  Future<void> _load() async {
    await runAction(() async {
      final me = await widget.api.myProfile();
      final company = await widget.api.company(widget.companyId);
      final members = await widget.api.members(widget.companyId);
      final tasks = TaskList(widget.companyId);
      await tasks.loadMore(widget.api);
      if (!mounted) return;
      setState(() {
        _myProfileId = me['id'];
        _company = company;
        _members = members;
        _tasks = tasks;
        _name.text = company['name'];
      });
    });
  }

  Future<void> _loadMoreTasks() => runAction(() async {
    if (await _tasks.loadMore(widget.api) && mounted) setState(() {});
  });

  Future<void> _openTask(int taskId) async {
    await Navigator.push(
      context,
      MaterialPageRoute(
        builder: (_) => TaskScreen(
          api: widget.api,
          personal: false,
          taskId: taskId,
          members: _members,
        ),
      ),
    );
    await _load();
  }

  Future<void> _newTask() async {
    final draft = await showNewTaskDialog(context, members: _members.names);
    if (draft == null || !mounted) return;

    await runAction(() async {
      await widget.api.createTask(
        widget.companyId,
        draft.title,
        draft.description,
        draft.responsibleId!,
      );
      if (mounted) await _load();
    }, done: 'Задача создана');
  }

  Future<void> _addByUserCode() => runAction(() async {
    await widget.api.addMemberByUserCode(
      widget.companyId,
      _secretCode.text.trim(),
    );
    _secretCode.clear();
    await _load();
  }, done: 'Пользователь добавлен');

  Future<void> _changeRole(int profileId, String role) => runAction(() async {
    await widget.api.changeRole(widget.companyId, profileId, role);
    await _load();
  }, done: 'Роль изменена');

  Future<void> _remove(int profileId) async {
    if (!await confirmAction(
      context,
      'Удалить участника?',
      '${_members.name(profileId)} будет удалён из компании.',
    )) {
      return;
    }
    await runAction(() async {
      await widget.api.removeMember(widget.companyId, profileId);
      await _load();
    }, done: 'Участник удалён');
  }

  Future<void> _transfer(int profileId) async {
    if (!await confirmAction(
      context,
      'Передать владение?',
      '${_members.name(profileId)} станет владельцем, а вы — админом.',
    )) {
      return;
    }
    await runAction(() async {
      await widget.api.transferOwnership(widget.companyId, profileId);
      await _load();
    }, done: 'Владение передано');
  }

  Future<void> _rename() => runAction(() async {
    await widget.api.renameCompany(widget.companyId, _name.text);
    await _load();
  }, done: 'Название изменено');

  Future<void> _regenerateJoinCode() async {
    if (!await confirmAction(
      context,
      'Выдать новый код?',
      'Старый код перестанет работать.',
    )) {
      return;
    }
    await runAction(() async {
      await widget.api.regenerateJoinCode(widget.companyId);
      await _load();
    }, done: 'Новый код выдан');
  }

  Future<void> _leave() async {
    if (!await confirmAction(
      context,
      'Выйти из компании?',
      'Вернуться можно будет по коду компании.',
    )) {
      return;
    }
    await runAction(() async {
      await widget.api.leaveCompany(widget.companyId);
      if (mounted) Navigator.pop(context);
    });
  }

  Future<void> _delete() async {
    if (!await confirmAction(
      context,
      'Удалить компанию?',
      'Компания и все участники будут удалены без возможности восстановления.',
    )) {
      return;
    }
    await runAction(() async {
      await widget.api.deleteCompany(widget.companyId);
      if (mounted) Navigator.pop(context);
    });
  }

  @override
  Widget build(BuildContext context) {
    if (_company == null) {
      return Scaffold(
        appBar: AppBar(),
        body: const Center(child: CircularProgressIndicator()),
      );
    }

    return DefaultTabController(
      length: _isAdmin ? 5 : 4,
      child: Scaffold(
        appBar: AppBar(
          title: Text(_company!['name']),
          bottom: TabBar(
            isScrollable: true,
            tabAlignment: TabAlignment.start,
            tabs: [
              const Tab(text: 'Главная'),
              const Tab(text: 'Задачи'),
              const Tab(text: 'Чат'),
              const Tab(text: 'Участники'),
              if (_isAdmin) const Tab(text: 'Настройки'),
            ],
          ),
        ),
        body: TabBarView(
          children: [
            _homeTab(),
            _tasksTab(),

            ChatView(
              path: widget.api.companyMessagesPath(widget.companyId),
              api: widget.api,
              profiles: _members.profiles,
              myProfileId: _myProfileId!,
            ),
            _membersTab(),
            if (_isAdmin) _settingsTab(),
          ],
        ),
      ),
    );
  }

  Widget _homeTab() {
    return _page([
      SectionCard('О компании', [
        Text(
          _company!['name'],
          style: Theme.of(context).textTheme.headlineSmall,
        ),
        const SizedBox(height: 12),
        Text('Участников: ${_members.list.length}'),
        Text('Ваша роль: ${_roleName(_myRole)}'),
      ]),
      const SizedBox(height: 16),

      if (_isOwner)
        const Text(
          'Чтобы выйти из компании, сначала передайте владение другому участнику во вкладке «Участники».',
        )
      else
        OutlinedButton(
          onPressed: _leave,
          child: const Text('Выйти из компании'),
        ),
    ]);
  }

  Widget _tasksTab() {
    return Scaffold(
      floatingActionButton: FloatingActionButton.extended(
        onPressed: _newTask,
        icon: const Icon(Icons.add),
        label: const Text('Новая задача'),
      ),

      body: NotificationListener<ScrollNotification>(
        onNotification: (n) {
          if (n.metrics.extentAfter < 300) _loadMoreTasks();
          return false;
        },
        child: _page([
          if (_tasks.items.isEmpty)
            const Padding(
              padding: EdgeInsets.all(24),
              child: Text('Задач пока нет', textAlign: TextAlign.center),
            ),
          for (final t in _tasks.items)
            Card(
              child: ListTile(
                leading: Avatar(
                  api: widget.api,
                  profile: _members.profiles[t['responsible_id']],
                ),
                title: Text(t['title']),
                subtitle: Text(_members.taskPeople(t)),
                trailing: Chip(label: Text(statusName(t['status']))),
                onTap: () => _openTask(t['id']),
              ),
            ),
          const SizedBox(height: 80),
        ]),
      ),
    );
  }

  Widget _membersTab() {
    return _page([
      SectionCard('Участники', [for (final m in _members.list) _memberTile(m)]),

      if (_isAdmin)
        SectionCard('Добавить по коду пользователя', [
          TextField(
            controller: _secretCode,
            decoration: const InputDecoration(
              labelText: 'Секретный код пользователя',
            ),
          ),
          sectionButton('Добавить', _addByUserCode),
        ]),
    ]);
  }

  Widget _settingsTab() {
    return _page([
      if (_isOwner)
        SectionCard('Название', [
          TextField(
            controller: _name,
            decoration: const InputDecoration(labelText: 'Название'),
          ),
          sectionButton('Переименовать', _rename),
        ]),

      SectionCard('Код компании', [
        const Text('Передайте его, чтобы человек вступил сам.'),
        const SizedBox(height: 8),
        Row(
          children: [
            Expanded(
              child: SelectableText(
                _company!['join_code'],
                style: const TextStyle(fontSize: 18),
              ),
            ),
            IconButton(
              tooltip: 'Скопировать',
              icon: const Icon(Icons.copy),
              onPressed: () {
                Clipboard.setData(ClipboardData(text: _company!['join_code']));
                toast('Скопировано');
              },
            ),
          ],
        ),
        sectionButton('Выдать новый код', _regenerateJoinCode),
      ]),

      if (_isOwner) ...[
        const SizedBox(height: 16),
        OutlinedButton(
          onPressed: _delete,
          style: OutlinedButton.styleFrom(
            foregroundColor: Theme.of(context).colorScheme.error,
          ),
          child: const Text('Удалить компанию'),
        ),
      ],
    ]);
  }

  Widget _memberTile(Map<String, dynamic> m) {
    final profileId = m['profile_id'] as int;
    final role = m['role'] as String;
    final isMe = profileId == _myProfileId;

    final canManage = !isMe && role != 'owner';

    return ListTile(
      contentPadding: EdgeInsets.zero,
      leading: Avatar(api: widget.api, profile: _members.profiles[profileId]),
      title: Text('${_members.name(profileId)}${isMe ? ' (вы)' : ''}'),
      subtitle: Text(_roleName(role)),
      trailing: !_isAdmin || !canManage
          ? null
          : PopupMenuButton<String>(
              tooltip: 'Управление участником',
              onSelected: (action) {
                switch (action) {
                  case 'role':
                    _changeRole(
                      profileId,
                      role == 'admin' ? 'member' : 'admin',
                    );
                  case 'transfer':
                    _transfer(profileId);
                  case 'remove':
                    _remove(profileId);
                }
              },
              itemBuilder: (_) => [
                if (_isOwner) ...[
                  AppMenuItem(
                    value: 'role',
                    icon: role == 'admin'
                        ? Icons.person_outline
                        : Icons.admin_panel_settings_outlined,
                    label: role == 'admin'
                        ? 'Сделать участником'
                        : 'Сделать админом',
                  ),
                  AppMenuItem(
                    value: 'transfer',
                    icon: Icons.swap_horiz_rounded,
                    label: 'Передать владение',
                  ),
                  const PopupMenuDivider(),
                ],
                AppMenuItem(
                  value: 'remove',
                  icon: Icons.person_remove_outlined,
                  label: 'Удалить из компании',
                  destructive: true,
                ),
              ],
            ),
    );
  }

  String _roleName(String role) {
    return switch (role) {
      'owner' => 'Владелец',
      'admin' => 'Админ',
      _ => 'Участник',
    };
  }

  Widget _page(List<Widget> children) {
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 900),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: children,
            ),
          ),
        ),
      ],
    );
  }
}
