import 'package:material_ui/material_ui.dart';

import '../api.dart';

// AuthScreen — вход и регистрация на одном экране, переключаются кнопкой.
class AuthScreen extends StatefulWidget {
  final Api api;
  final VoidCallback onLoggedIn;
  const AuthScreen({super.key, required this.api, required this.onLoggedIn});

  @override
  State<AuthScreen> createState() => _AuthScreenState();
}

class _AuthScreenState extends State<AuthScreen> {
  final _login = TextEditingController();
  final _password = TextEditingController();
  final _name = TextEditingController();

  bool _isRegister = false;
  bool _loading = false;
  String? _error;

  Future<void> _submit() async {
    setState(() {
      _loading = true;
      _error = null;
    });

    // вызываем вход или регистрацию
    try {
      if (_isRegister) {
        await widget.api.register(_login.text, _password.text, _name.text);
      } else {
        await widget.api.login(_login.text, _password.text);
      }
      widget.onLoggedIn();
    } catch (e) {
      setState(() => _error = e.toString());
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 360),
          child: Padding(
            padding: const EdgeInsets.all(16),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Text(
                  _isRegister ? 'Регистрация' : 'Вход',
                  style: Theme.of(context).textTheme.headlineMedium,
                  textAlign: TextAlign.center,
                ),
                const SizedBox(height: 24),
                TextField(
                  controller: _login,
                  decoration: const InputDecoration(labelText: 'Логин'),
                ),
                const SizedBox(height: 12),
                TextField(
                  controller: _password,
                  obscureText: true,
                  decoration: const InputDecoration(labelText: 'Пароль'),
                  onSubmitted: (_) => _submit(),
                ),
                // имя нужно только при регистрации
                if (_isRegister) ...[
                  const SizedBox(height: 12),
                  TextField(
                    controller: _name,
                    decoration: const InputDecoration(labelText: 'Имя'),
                  ),
                ],
                if (_error != null) ...[
                  const SizedBox(height: 12),
                  Text(
                    _error!,
                    style: TextStyle(
                      color: Theme.of(context).colorScheme.error,
                    ),
                  ),
                ],
                const SizedBox(height: 24),
                FilledButton(
                  onPressed: _loading ? null : _submit,
                  child: Text(_isRegister ? 'Зарегистрироваться' : 'Войти'),
                ),
                TextButton(
                  onPressed: () => setState(() {
                    _isRegister = !_isRegister;
                    _error = null;
                  }),
                  child: Text(
                    _isRegister
                        ? 'Уже есть аккаунт? Войти'
                        : 'Нет аккаунта? Регистрация',
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
