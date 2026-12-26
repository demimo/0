import 'package:flutter_dotenv/flutter_dotenv.dart';
import 'package:http/browser_client.dart';
import 'package:material_ui/material_ui.dart';
import 'package:web/web.dart' as web;

import 'api.dart';
import 'app.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();

  await dotenv.load(isOptional: true);

  final backendApiUrl = dotenv.env['BACKEND_API_URL']?.trim() ?? '';
  if (backendApiUrl.isEmpty) {
    runApp(
      const MaterialApp(
        home: Scaffold(
          body: Center(
            child: Text('Не задан BACKEND_API_URL — проверьте frontend/.env'),
          ),
        ),
      ),
    );
    return;
  }

  final api = Api(BrowserClient()..withCredentials = true, backendApiUrl);
  var mode = ThemeMode.system;
  try {
    final saved = web.window.localStorage.getItem('themeMode');
    mode = ThemeMode.values.firstWhere(
      (m) => m.name == saved,
      orElse: () => ThemeMode.system,
    );
  } catch (_) {
    // Браузер может запрещать доступ к localStorage.
  }
  runApp(
    App(
      api: api,
      initialTheme: mode,
      onThemeChanged: (mode) {
        try {
          web.window.localStorage.setItem('themeMode', mode.name);
        } catch (_) {
          // В этом случае выбор действует до перезагрузки.
        }
      },
    ),
  );
}
