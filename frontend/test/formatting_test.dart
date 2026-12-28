import 'package:flutter_test/flutter_test.dart';
import 'package:frontend/dates.dart';
import 'package:frontend/file_type.dart';

void main() {
  test('Даты с сервера отображаются в местном времени', () {
    final iso = DateTime(2001, 2, 3, 4, 5).toUtc().toIso8601String();
    expect(formatDate(iso), '03.02.2001');
    expect(formatDateTime(iso), '03.02.2001 04:05');
    expect(formatMessageTime(iso), '03.02 04:05');
    expect(formatMessageTime(iso, inChatList: true), '03.02');
    expect(formatMessageTime(null, inChatList: true), isEmpty);
  });

  test('Сегодня для сообщений достаточно времени', () {
    final today = DateTime.now()
        .copyWith(hour: 12, minute: 7)
        .toIso8601String();
    expect(formatMessageTime(today), '12:07');
    expect(formatMessageTime(today, inChatList: true), '12:07');
  });

  test('Размеры файлов и квота используют одни единицы измерения', () {
    expect(fileSizeText(512), '512 Б');
    expect(fileSizeText(2048), '2 КБ');
    expect(fileSizeText(3 << 19), '1,5 МБ');
    expect(fileSizeText(3 << 29), '1,5 ГБ');
  });

  test('Тип файла определяется по содержимому, затем по расширению', () {
    const png = [0x89, 0x50, 0x4e, 0x47, 13, 10, 26, 10];
    expect(fileMimeType('вставка', png), 'image/png');
    expect(fileMimeType('photo.jpg', png), 'image/png');
    expect(fileMimeType('КНИГА.PDF', []), 'application/pdf');
    expect(fileMimeType('unknown', []), 'application/octet-stream');
    expect(canPreviewImage('image/png'), isTrue);
    expect(canPreviewImage('application/pdf'), isFalse);
  });
}
