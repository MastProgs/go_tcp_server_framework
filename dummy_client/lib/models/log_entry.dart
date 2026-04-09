// AI-NOTE-OWNER: 송수신 로그 항목 모델. 방향, 타임스탬프, 패킷 정보를 담는다.

import 'dart:typed_data';

enum PacketDirection { send, receive }

class LogEntry {
  final PacketDirection direction;
  final DateTime timestamp;
  final int appId;
  final int messageId;
  final Uint8List rawEnvelope;
  final Uint8List? payload;
  final String summary;
  final bool isError;

  LogEntry({
    required this.direction,
    required this.timestamp,
    required this.appId,
    required this.messageId,
    required this.rawEnvelope,
    this.payload,
    required this.summary,
    this.isError = false,
  });

  /// 방향 화살표 (→: 전송, ←: 수신)
  String get directionArrow =>
      direction == PacketDirection.send ? '→' : '←';

  /// HH:mm:ss.SSS 형식 타임스탬프
  String get formattedTime {
    final h = timestamp.hour.toString().padLeft(2, '0');
    final m = timestamp.minute.toString().padLeft(2, '0');
    final s = timestamp.second.toString().padLeft(2, '0');
    final ms = timestamp.millisecond.toString().padLeft(3, '0');
    return '$h:$m:$s.$ms';
  }

  /// 페이로드 요약 (최대 50자)
  String get payloadSummary {
    if (summary.length <= 50) return summary;
    return '${summary.substring(0, 47)}...';
  }
}
