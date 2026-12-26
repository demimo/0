import 'package:material_ui/material_ui.dart';

import '../api.dart';
import 'companies_screen.dart';
import 'home_screen.dart';
import 'messages_screen.dart';
import 'tasks_screen.dart';

class ShellScreen extends StatefulWidget {
  final Api api;
  final VoidCallback onLoggedOut;
  const ShellScreen({super.key, required this.api, required this.onLoggedOut});

  @override
  State<ShellScreen> createState() => _ShellScreenState();
}

class _ShellScreenState extends State<ShellScreen> {
  int _selected = 0;
  int _opened = 0;

  Future<void> _logout() async {
    try {
      await widget.api.logout();
    } catch (_) {}
    widget.onLoggedOut();
  }

  void _onSelect(int index) {
    setState(() {
      _selected = index;
      _opened++;
    });
  }

  Widget _section() {
    final screen = switch (_selected) {
      0 => TasksScreen(api: widget.api),
      1 => MessagesScreen(api: widget.api),
      2 => CompaniesScreen(api: widget.api),
      _ => HomeScreen(api: widget.api, onLoggedOut: widget.onLoggedOut),
    };

    return Navigator(
      key: ValueKey(_opened),
      onGenerateRoute: (_) => MaterialPageRoute(builder: (_) => screen),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: Row(
        children: [
          NavigationRail(
            selectedIndex: _selected,
            onDestinationSelected: _onSelect,
            labelType: NavigationRailLabelType.all,
            destinations: const [
              NavigationRailDestination(
                icon: Icon(Icons.task_alt_outlined),
                selectedIcon: Icon(Icons.task_alt),
                label: Text('Задачи'),
              ),
              NavigationRailDestination(
                icon: Icon(Icons.chat_bubble_outline),
                selectedIcon: Icon(Icons.chat_bubble),
                label: Text('Сообщения'),
              ),
              NavigationRailDestination(
                icon: Icon(Icons.business_outlined),
                selectedIcon: Icon(Icons.business),
                label: Text('Компании'),
              ),
              NavigationRailDestination(
                icon: Icon(Icons.person_outline),
                selectedIcon: Icon(Icons.person),
                label: Text('Профиль'),
              ),
            ],

            trailing: Expanded(
              child: Align(
                alignment: Alignment.bottomCenter,
                child: Padding(
                  padding: const EdgeInsets.only(bottom: 16),
                  child: IconButton(
                    tooltip: 'Выйти',
                    icon: const Icon(Icons.logout),
                    onPressed: _logout,
                  ),
                ),
              ),
            ),
          ),
          const VerticalDivider(width: 1),
          Expanded(child: _section()),
        ],
      ),
    );
  }
}
