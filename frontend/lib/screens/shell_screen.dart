import 'package:material_ui/material_ui.dart';

import '../api.dart';
import 'companies_screen.dart';
import 'home_screen.dart';
import 'messages_screen.dart';
import 'tasks_screen.dart';

// ShellScreen — каркас после входа: боковая панель слева, выбранный раздел справа.
// Новый раздел добавляется одним пунктом в destinations и одной строкой в _section.
// Каждое нажатие на пункт открывает раздел заново — он всегда показывает свежие данные.
class ShellScreen extends StatefulWidget {
  final Api api;
  final VoidCallback onLoggedOut;
  const ShellScreen({super.key, required this.api, required this.onLoggedOut});

  @override
  State<ShellScreen> createState() => _ShellScreenState();
}

class _ShellScreenState extends State<ShellScreen> {
  int _selected = 0; // какой раздел открыт
  int _opened = 0; // сколько раз открывали раздел — меняется при каждом нажатии

  Future<void> _logout() async {
    // выход — не ошибка, даже если сервер не ответил
    try {
      await widget.api.logout();
    } catch (_) {}
    widget.onLoggedOut();
  }

  // нажали на раздел — открываем его заново с начала: он загрузит свежие данные
  void _onSelect(int index) {
    setState(() {
      _selected = index;
      _opened++;
    });
  }

  // выбранный раздел со своим навигатором: экраны внутри открываются справа,
  // а боковая панель остаётся на месте
  Widget _section() {
    final screen = switch (_selected) {
      0 => TasksScreen(api: widget.api),
      1 => MessagesScreen(api: widget.api),
      2 => CompaniesScreen(api: widget.api),
      _ => HomeScreen(api: widget.api, onLoggedOut: widget.onLoggedOut),
    };

    // новый ключ при каждом нажатии — раздел создаётся заново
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
            // выход — внизу панели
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
