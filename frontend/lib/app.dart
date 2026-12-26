import 'package:material_ui/material_ui.dart';

import 'api.dart';
import 'screens/auth_screen.dart';
import 'screens/shell_screen.dart';
import 'theme.dart';

class App extends StatefulWidget {
  final Api api;
  final ThemeMode initialTheme;
  final ValueChanged<ThemeMode>? onThemeChanged;
  const App({
    super.key,
    required this.api,
    this.initialTheme = ThemeMode.system,
    this.onThemeChanged,
  });

  @override
  State<App> createState() => _AppState();
}

class _AppState extends State<App> {
  late ThemeMode mode = widget.initialTheme;

  void _setTheme(ThemeMode value) {
    setState(() => mode = value);
    widget.onThemeChanged?.call(value);
  }

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'App',
      debugShowCheckedModeBanner: false,
      theme: appTheme(Brightness.light),
      darkTheme: appTheme(Brightness.dark),
      themeMode: mode,
      home: StartScreen(
        api: widget.api,
        themeMode: mode,
        onThemeChanged: _setTheme,
      ),
    );
  }
}

class StartScreen extends StatefulWidget {
  final Api api;
  final ThemeMode themeMode;
  final ValueChanged<ThemeMode> onThemeChanged;
  const StartScreen({
    super.key,
    required this.api,
    required this.themeMode,
    required this.onThemeChanged,
  });

  @override
  State<StartScreen> createState() => _StartScreenState();
}

class _StartScreenState extends State<StartScreen> {
  bool? _loggedIn;

  @override
  void initState() {
    super.initState();
    _check();
  }

  Future<void> _check() async {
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
      true => ShellScreen(
        api: widget.api,
        onLoggedOut: _onLoggedOut,
        themeMode: widget.themeMode,
        onThemeChanged: widget.onThemeChanged,
      ),
      false => AuthScreen(api: widget.api, onLoggedIn: _onLoggedIn),
    };
  }
}
