// AI-NOTE-OWNER: flatc 생성물(envelope_generated.dart)을 re-export하고
// 편의 헬퍼 함수(buildEnvelope)를 제공하는 래퍼 파일.
// 기존 import 경로(package:dummy_client/schemas/common/envelope.dart)를
// 유지하면서 flatc 재생성 일관성을 보장한다.

import 'dart:typed_data';
import 'package:flat_buffers/flat_buffers.dart' as fb;

export 'package:dummy_client/schemas/common/envelope_generated.dart'
    show Envelope, EnvelopeBuilder, EnvelopeObjectBuilder;

// AI-NOTE-OWNER: ErrorResponse도 같은 .fbs에서 생성되므로 여기서 함께 export.
export 'package:dummy_client/schemas/common/envelope_generated.dart'
    show ErrorResponse, ErrorResponseBuilder, ErrorResponseObjectBuilder;

/// Envelope을 쉽게 빌드하기 위한 헬퍼.
Uint8List buildEnvelope(int appId, int messageId, Uint8List? payload) {
  final builder = fb.Builder(initialSize: 256);

  int? payloadOffset;
  if (payload != null && payload.isNotEmpty) {
    payloadOffset = builder.writeListUint8(payload);
  }

  builder.startTable(3);
  builder.addUint16(0, appId);
  builder.addUint16(1, messageId);
  if (payloadOffset != null) {
    builder.addOffset(2, payloadOffset);
  }
  final envOffset = builder.endTable();
  builder.finish(envOffset);

  return builder.buffer;
}
