import 'package:flutter_test/flutter_test.dart';
import 'package:frontend/widgets/new_task_dialog.dart';
import 'package:material_ui/material_ui.dart';

void main() {
  Future<void> openDialog(
    WidgetTester tester,
    void Function(TaskDraft?) onResult, {
    Map<int, String>? members,
  }) async {
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: Builder(
            builder: (context) => TextButton(
              onPressed: () async =>
                  onResult(await showNewTaskDialog(context, members: members)),
              child: const Text('Открыть'),
            ),
          ),
        ),
      ),
    );
    await tester.tap(find.text('Открыть'));
    await tester.pumpAndSettle();
  }

  testWidgets('Личная задача без выбора ответственного', (tester) async {
    TaskDraft? draft;
    await openDialog(tester, (value) => draft = value);
    expect(find.text('Новая личная задача'), findsOneWidget);
    expect(find.text('Ответственный'), findsNothing);
    await tester.enterText(find.byType(TextFormField).first, '  Купить хлеб  ');
    await tester.enterText(find.byType(TextFormField).last, 'Две буханки');
    await tester.tap(find.text('Создать'));
    await tester.pumpAndSettle();
    expect(draft, (
      title: 'Купить хлеб',
      description: 'Две буханки',
      responsibleId: null,
    ));
  });

  testWidgets('Задача компании требует название и ответственного', (
    tester,
  ) async {
    TaskDraft? draft;
    await openDialog(tester, (value) => draft = value, members: {42: 'Анна'});
    await tester.enterText(find.byType(TextFormField).first, '   ');
    await tester.tap(find.text('Создать'));
    await tester.pumpAndSettle();
    expect(find.text('Введите название'), findsOneWidget);
    expect(find.text('Выберите ответственного'), findsOneWidget);
    expect(draft, isNull);
    await tester.enterText(find.byType(TextFormField).first, 'Отчёт');
    await tester.tap(find.byType(DropdownButtonFormField<int>));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Анна').last);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Создать'));
    await tester.pumpAndSettle();
    expect(draft, (title: 'Отчёт', description: '', responsibleId: 42));
  });

  testWidgets('Длинный список открывается на выбранном участнике', (
    tester,
  ) async {
    await tester.binding.setSurfaceSize(const Size(360, 640));
    addTearDown(() => tester.binding.setSurfaceSize(null));
    final members = {
      for (var i = 1; i <= 20; i++) i: 'Александра Константиновна Смирнова №$i',
    };
    await openDialog(tester, (_) {}, members: members);
    final field = find.byType(DropdownButtonFormField<int>);
    await tester.tap(field);
    await tester.pumpAndSettle();
    expect(find.byIcon(Icons.check_rounded), findsNothing);
    await tester.drag(find.text(members[2]!).last, const Offset(0, -1900));
    await tester.pumpAndSettle();
    await tester.tap(find.text(members[20]!).last);
    await tester.pumpAndSettle();
    await tester.tap(field);
    await tester.pumpAndSettle();
    expect(find.byIcon(Icons.check_rounded).hitTestable(), findsOneWidget);
    final last = find.text(members[20]!).hitTestable();
    expect(last, findsOneWidget);
    expect(
      tester.getBottomLeft(last).dy,
      lessThanOrEqualTo(tester.getBottomLeft(find.byType(ListView)).dy),
    );
  });

  testWidgets('Отмена не создаёт задачу', (tester) async {
    final results = <TaskDraft?>[];
    await openDialog(tester, results.add);
    await tester.tap(find.text('Отмена'));
    await tester.pumpAndSettle();
    expect(results, [null]);
  });
}
