import 'package:material_ui/material_ui.dart';

import '../api.dart';
import '../widgets/screen_actions.dart';
import '../widgets/workspace.dart';
import 'company_screen.dart';

class CompaniesScreen extends StatefulWidget {
  final Api api;
  final OpenPage onOpen;
  const CompaniesScreen({super.key, required this.api, required this.onOpen});

  @override
  State<CompaniesScreen> createState() => _CompaniesScreenState();
}

class _CompaniesScreenState extends State<CompaniesScreen>
    with ScreenActions<CompaniesScreen> {
  List<dynamic>? _companies;
  final _name = TextEditingController();
  final _code = TextEditingController();

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _name.dispose();
    _code.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    await runAction(() async {
      final list = await widget.api.myCompanies();
      if (mounted) setState(() => _companies = list);
    });
  }

  Future<void> _create() => runAction(() async {
    await widget.api.createCompany(_name.text);
    if (!mounted) return;
    _name.clear();
    await _load();
  }, done: 'Компания создана');

  Future<void> _join() => runAction(() async {
    await widget.api.joinByCompanyCode(_code.text.trim());
    if (!mounted) return;
    _code.clear();
    await _load();
  }, done: 'Вы вступили в компанию');

  Future<void> _open(int id) async {
    await widget.onOpen(CompanyScreen(api: widget.api, companyId: id));
    if (mounted) await _load();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Компании')),
      body: ListView(
        padding: const EdgeInsets.all(10),
        children: [
          SectionCard('Мои компании', [
            if (_companies == null)
              const Center(child: CircularProgressIndicator()),
            if (_companies != null && _companies!.isEmpty)
              const Text('Вы пока ни в одной компании.'),
            for (final c in _companies ?? [])
              ListTile(
                contentPadding: EdgeInsets.zero,
                title: Text(
                  c['name'],
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                ),
                trailing: const Icon(Icons.chevron_right),
                onTap: () => _open(c['id']),
              ),
          ], bottom: 10),
          SectionCard('Создать компанию', [
            TextField(
              controller: _name,
              decoration: const InputDecoration(labelText: 'Название'),
            ),
            sectionButton('Создать', _create),
          ], bottom: 10),
          SectionCard('Вступить по коду компании', [
            TextField(
              controller: _code,
              decoration: const InputDecoration(labelText: 'Код компании'),
            ),
            sectionButton('Вступить', _join),
          ], bottom: 10),
        ],
      ),
    );
  }
}
