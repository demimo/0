import 'package:material_ui/material_ui.dart';

import 'api.dart';
import 'screens/auth_screen.dart';
import 'screens/shell_screen.dart';

class App extends StatelessWidget {
  final Api api;
  const App({super.key, required this.api});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'App',
      theme: ThemeData(colorSchemeSeed: Colors.indigo, useMaterial3: true),
      home: StartScreen(api: api),
    );
  }
}

// StartScreen проверяет, вошёл ли пользователь, и открывает нужный экран.
class StartScreen extends StatefulWidget {
  final Api api;
  const StartScreen({super.key, required this.api});

  @override
  State<StartScreen> createState() => _StartScreenState();
}

class _StartScreenState extends State<StartScreen> {
  // null — ещё проверяем
  bool? _loggedIn;

  @override
  void initState() {
    super.initState();
    _check();
  }

  Future<void> _check() async {
    // кука действует — /me отвечает 200
    try {
      await widget.api.me();
      setState(() => _loggedIn = true);
    } catch (_) {
      setState(() => _loggedIn = false);
    }
  }

  void _onLoggedIn() => setState(() => _loggedIn = true);
  void _onLoggedOut() => setState(() => _loggedIn = false);

  @override
  Widget build(BuildContext context) {
    return switch (_loggedIn) {
      null => const Scaffold(body: Center(child: CircularProgressIndicator())),
      true => ShellScreen(api: widget.api, onLoggedOut: _onLoggedOut),
      false => AuthScreen(api: widget.api, onLoggedIn: _onLoggedIn),
    };
  }
}
