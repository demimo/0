import 'dart:typed_data';

void Function() listenForPaste({
  required bool Function() enabled,
  required void Function(String name, Uint8List bytes) onFile,
}) => () {};

void downloadFile(String name, String type, Uint8List bytes) {
  throw UnsupportedError('Скачивание поддерживается в браузере');
}
