// AI-NOTE-OWNER: ErrorResponse FlatBuffers 파싱 테스트.
// 서버가 보내는 형식과 동일한 바이트를 생성하여 Dart 측 파싱이 정상 동작하는지 검증.

import 'dart:typed_data';

import 'package:flat_buffers/flat_buffers.dart' as fb;
import 'package:flutter_test/flutter_test.dart';
import 'package:dummy_client/schemas/common/error_response.dart';

/// ErrorResponse FlatBuffers 바이트를 빌드한다 (서버 측 BuildErrorResponse와 동일 로직).
Uint8List buildTestErrorResponse(int code, String message) {
  final builder = fb.Builder(initialSize: 256);
  final msgOffset = builder.writeString(message);

  builder.startTable(2);
  builder.addInt32(0, code);
  builder.addOffset(1, msgOffset);
  final offset = builder.endTable();
  builder.finish(offset);

  return builder.buffer;
}

void main() {
  group('ErrorResponse 파싱', () {
    test('code와 message 정상 파싱', () {
      final bytes = buildTestErrorResponse(-1, 'handler error: test');
      final resp = ErrorResponse(bytes);

      expect(resp.code, -1);
      expect(resp.message, 'handler error: test');
    });

    test('code=0, 빈 message', () {
      final bytes = buildTestErrorResponse(0, '');
      final resp = ErrorResponse(bytes);

      expect(resp.code, 0);
      expect(resp.message, '');
    });
  });
}
