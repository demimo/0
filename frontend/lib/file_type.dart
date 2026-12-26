import 'package:mime/mime.dart';

String fileMimeType(String name, List<int> bytes) =>
    lookupMimeType(name, headerBytes: bytes) ?? 'application/octet-stream';

bool canPreviewImage(String mimeType) => const {
  'image/png',
  'image/jpeg',
  'image/gif',
  'image/webp',
  'image/bmp',
}.contains(mimeType);
