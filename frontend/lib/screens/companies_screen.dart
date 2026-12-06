import 'package:material_ui/material_ui.dart';

import '../api.dart';
import 'company_screen.dart';

// CompaniesScreen — мои компании: список, создать новую, вступить по коду компании.
class CompaniesScreen extends StatefulWidget {
  final Api api;
  const CompaniesScreen({super.key, required this.api});

  @override
  State<CompaniesScreen> createState() => _CompaniesScreenState();
}

class _CompaniesScreenState extends State<CompaniesScreen> {
  List<dynamic>? _companies;
  final _name = TextEditingController();
  final _code = TextEditingController();

  @override
  void initState() {
    super.initState();
    _load();
  }

  // загружаем мои компании
  Future<void> _load() async {
    await _run(() async {
      final list = await widget.api.myCompanies();
      setState(() => _companies = list);
    });
  }

  // выполняет действие; ошибку показывает внизу
  Future<void> _run(Future<void> Function() action, {String? done}) async {
    try {
      await action();
      if (done != null) _toast(done);
    } on ApiException catch (e) {
      _toast(e.message);
    } catch (e) {
      _toast('нет связи с сервером');
    }
  }

  void _toast(String text) {
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));
  }

  Future<void> _create() => _run(() async {
    await widget.api.createCompany(_name.text);
    _name.clear();
    await _load();
  }, done: 'Компания создана');

  Future<void> _join() => _run(() async {
    await widget.api.joinByCompanyCode(_code.text.trim());
    _code.clear();
    await _load();
  }, done: 'Вы вступили в компанию');

  // открываем компанию; после возврата обновляем список — могли выйти или удалить
  Future<void> _open(int id) async {
    await Navigator.push(
      context,
      MaterialPageRoute(
        builder: (_) => CompanyScreen(api: widget.api, companyId: id),
      ),
    );
    await _load();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Компании')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Center(
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 560),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  _section('Мои компании', [
                    if (_companies == null)
                      const Center(child: CircularProgressIndicator()),
                    if (_companies != null && _companies!.isEmpty)
                      const Text('Вы пока ни в одной компании.'),
                    for (final c in _companies ?? [])
                      ListTile(
                        contentPadding: EdgeInsets.zero,
                        title: Text(c['name']),
                        trailing: const Icon(Icons.chevron_right),
                        onTap: () => _open(c['id']),
                      ),
                  ]),
                  _section('Создать компанию', [
                    TextField(
                      controller: _name,
                      decoration: const InputDecoration(labelText: 'Название'),
                    ),
                    _button('Создать', _create),
                  ]),
                  _section('Вступить по коду компании', [
                    TextField(
                      controller: _code,
                      decoration: const InputDecoration(
                        labelText: 'Код компании',
                      ),
                    ),
                    _button('Вступить', _join),
                  ]),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }

  // карточка с заголовком
  Widget _section(String title, List<Widget> children) {
    return Card(
      margin: const EdgeInsets.only(bottom: 16),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(title, style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(height: 8),
            ...children,
          ],
        ),
      ),
    );
  }

  Widget _button(String text, VoidCallback onPressed) {
    return Padding(
      padding: const EdgeInsets.only(top: 12),
      child: Align(
        alignment: Alignment.centerLeft,
        child: FilledButton.tonal(onPressed: onPressed, child: Text(text)),
      ),
    );
  }
}
