import 'package:mime/mime.dart';

String fileSizeText(int size) {
  if (size < 1024) return '$size Б';
  if (size < 1024 * 1024) return '${(size / 1024).toStringAsFixed(0)} КБ';
  final gb = size >= 1 << 30;
  final value = (size / (gb ? 1 << 30 : 1 << 20))
      .toStringAsFixed(1)
      .replaceAll('.', ',');
  return '$value ${gb ? 'ГБ' : 'МБ'}';
}

String fileMimeType(String name, List<int> bytes) =>
    lookupMimeType(name, headerBytes: bytes) ?? 'application/octet-stream';

bool canPreviewImage(String mimeType) => const {
  'image/png',
  'image/jpeg',
  'image/gif',
  'image/webp',
  'image/bmp',
}.contains(mimeType);
