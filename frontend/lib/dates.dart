import 'package:intl/intl.dart';
import 'package:material_ui/material_ui.dart' show DateUtils;

final _date = DateFormat('dd.MM.yyyy');
final _dateTime = DateFormat('dd.MM.yyyy HH:mm');
final _time = DateFormat('HH:mm');
final _shortDate = DateFormat('dd.MM');
final _shortDateTime = DateFormat('dd.MM HH:mm');

String formatDate(String iso) => _date.format(DateTime.parse(iso).toLocal());

String formatDateTime(String iso) =>
    _dateTime.format(DateTime.parse(iso).toLocal());

// Сегодня показываем только время. Для прошлых дней в списке чатов достаточно даты.
String formatMessageTime(String? iso, {bool inChatList = false}) {
  if (iso == null) return '';
  final date = DateTime.parse(iso).toLocal();
  if (DateUtils.isSameDay(date, DateTime.now())) return _time.format(date);
  return (inChatList ? _shortDate : _shortDateTime).format(date);
}
