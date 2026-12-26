import 'package:flutter_dotenv/flutter_dotenv.dart';
import 'package:http/browser_client.dart';
import 'package:material_ui/material_ui.dart';

import 'api.dart';
import 'app.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();

  // читаем настройки из frontend/.env (он подключён как файл приложения в pubspec.yaml)
  await dotenv.load(isOptional: true);

  // адреса бэкенда нет — показываем, что не так, вместо пустой страницы
  final apiUrl = dotenv.env['API_URL']?.trim() ?? '';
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
