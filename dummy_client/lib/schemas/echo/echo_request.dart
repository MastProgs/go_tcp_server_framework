// AI-NOTE-OWNER: flatc 생성물(echo_generated.dart)의 EchoRequest를 re-export하고
// 편의 헬퍼 함수(buildEchoRequest)를 제공하는 래퍼 파일.

import 'dart:typed_data';
import 'package:flat_buffers/flat_buffers.dart' as fb;

export 'package:dummy_client/schemas/echo/echo_generated.dart'
    show EchoRequest, EchoRequestBuilder, EchoRequestObjectBuilder;

/// EchoRequest를 빌드한다.
Uint8List buildEchoRequest(String message) {
  final builder = fb.Builder(initialSize: 128);
  final msgOffset = builder.writeString(message);

  builder.startTable(1);
  builder.addOffset(0, msgOffset);
  final reqOffset = builder.endTable();
  builder.finish(reqOffset);

  return builder.buffer;
}
