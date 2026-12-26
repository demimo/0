import 'package:mime/mime.dart';

// У вставленных из буфера файлов расширение может отсутствовать.
String fileMimeType(String name, List<int> bytes) =>
    lookupMimeType(name, headerBytes: bytes) ?? 'application/octet-stream';

// Форматы, которые можно показать через Image.memory.
bool canPreviewImage(String mimeType) => const {
  'image/png',
  'image/jpeg',
  'image/gif',
  'image/webp',
  'image/bmp',
}.contains(mimeType);
