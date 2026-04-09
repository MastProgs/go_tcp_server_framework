// AI-NOTE-OWNER: Envelope 조립/파싱 및 TCP 스트림 패킷 분리기.
// 와이어 프로토콜: [4바이트 big-endian 길이][N바이트 FlatBuffers Envelope]

import 'dart:typed_data';

import 'package:dummy_client/schemas/common/envelope.dart';

/// TCP 수신 버퍼에서 완성된 Envelope 패킷을 분리하는 파서.
/// AI-NOTE-OWNER: TCP 스트림은 패킷 경계를 보장하지 않으므로,
/// 수신 바이트를 버퍼에 누적하고 완전한 패킷이 되면 추출한다.
class PacketParser {
  final BytesBuilder _buffer = BytesBuilder(copy: false);
  int? _expectedLength;

  /// 수신된 바이트를 버퍼에 추가하고, 완성된 Envelope 바이트 목록을 반환한다.
  List<Uint8List> feed(Uint8List data) {
    _buffer.add(data);
    final results = <Uint8List>[];

    while (true) {
      final bytes = _buffer.toBytes();

      // 길이 prefix 읽기 (4바이트 필요)
      if (_expectedLength == null) {
        if (bytes.length < 4) break;
        _expectedLength = ByteData.sublistView(bytes).getUint32(0, Endian.big);
      }

      // Envelope 바이트 완성 확인
      final totalNeeded = 4 + _expectedLength!;
      if (bytes.length < totalNeeded) break;

      // 완성된 Envelope 추출
      final envelopeBytes = Uint8List.fromList(bytes.sublist(4, totalNeeded));
      results.add(envelopeBytes);

      // 버퍼에서 사용한 부분 제거
      final remaining = bytes.sublist(totalNeeded);
      _buffer.clear();
      if (remaining.isNotEmpty) {
        _buffer.add(remaining);
      }
      _expectedLength = null;
    }

    return results;
  }

  void reset() {
    _buffer.clear();
    _expectedLength = null;
  }
}

/// Envelope FlatBuffers 바이트를 파싱하여 appId, messageId, payload를 추출한다.
({int appId, int messageId, Uint8List? payload}) parseEnvelope(Uint8List data) {
  final envelope = Envelope(data);
  final payloadList = envelope.payload;
  return (
    appId: envelope.appId,
    messageId: envelope.messageId,
    payload: payloadList != null ? Uint8List.fromList(payloadList) : null,
  );
}

/// 전송용 바이트를 생성한다: 4바이트 길이 prefix + Envelope FlatBuffers 바이트.
Uint8List buildWirePacket(int appId, int messageId, Uint8List? payload) {
  final envelopeBytes = buildEnvelope(appId, messageId, payload);
  final length = envelopeBytes.length;
  final wire = BytesBuilder(copy: false);

  final lenBuf = Uint8List(4);
  ByteData.sublistView(lenBuf).setUint32(0, length, Endian.big);
  wire.add(lenBuf);
  wire.add(envelopeBytes);

  return wire.toBytes();
}
