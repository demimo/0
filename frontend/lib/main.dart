import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:http/browser_client.dart';

import 'api.dart';
import 'app.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();

  // читаем настройки из frontend/.env (он подключён как файл приложения в pubspec.yaml)
  final env = await readEnv();

  // адреса бэкенда нет — показываем, что не так, вместо пустой страницы
  final apiUrl = env['API_URL'] ?? '';
  if (apiUrl.isEmpty) {
    runApp(
      const MaterialApp(
        home: Scaffold(
          body: Center(
            child: Text('Не задан API_URL — проверьте frontend/.env'),
          ),
        ),
      ),
    );
    return;
  }

  // withCredentials: браузер отправляет и принимает куку сессии
  final api = Api(BrowserClient()..withCredentials = true, apiUrl);
  runApp(App(api: api));
}

// readEnv читает .env: строки вида КЛЮЧ=значение; пустые и с # пропускаются.
Future<Map<String, String>> readEnv() async {
  final env = <String, String>{};

  // файла нет — настроек нет
  String text;
  try {
    text = await rootBundle.loadString('.env');
  } catch (_) {
    return env;
  }

  for (final raw in text.split('\n')) {
    final line = raw.trim();

    // пустая строка или комментарий
    if (line.isEmpty || line.startsWith('#')) continue;

    // КЛЮЧ=значение
    final eq = line.indexOf('=');
    if (eq < 0) continue;
    env[line.substring(0, eq).trim()] = line.substring(eq + 1).trim();
  }

  return env;
}
