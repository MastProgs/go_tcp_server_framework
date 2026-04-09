// AI-NOTE-OWNER: LogEntry 모델 단위 테스트.
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:dummy_client/models/log_entry.dart';

void main() {
  group('LogEntry', () {
    test('formattedTime HH:mm:ss.SSS 형식', () {
      final entry = LogEntry(
        direction: PacketDirection.send,
        timestamp: DateTime(2026, 4, 9, 14, 5, 3, 42),
        appId: 1,
        messageId: 1,
        rawEnvelope: Uint8List(0),
        summary: 'test',
      );

      expect(entry.formattedTime, '14:05:03.042');
    });

    test('방향 화살표 표시', () {
      final send = LogEntry(
        direction: PacketDirection.send,
        timestamp: DateTime.now(),
        appId: 0,
        messageId: 0,
        rawEnvelope: Uint8List(0),
        summary: '',
      );
      expect(send.directionArrow, '→');

      final recv = LogEntry(
        direction: PacketDirection.receive,
        timestamp: DateTime.now(),
        appId: 0,
        messageId: 0,
        rawEnvelope: Uint8List(0),
        summary: '',
      );
      expect(recv.directionArrow, '←');
    });

    test('payloadSummary 50자 초과 시 잘림', () {
      final longMsg = 'a' * 100;
      final entry = LogEntry(
        direction: PacketDirection.receive,
        timestamp: DateTime.now(),
        appId: 1,
        messageId: 1,
        rawEnvelope: Uint8List(0),
        summary: longMsg,
      );

      expect(entry.payloadSummary.length, 50);
      expect(entry.payloadSummary.endsWith('...'), isTrue);
    });

    test('isError 플래그 기본값 false', () {
      final entry = LogEntry(
        direction: PacketDirection.receive,
        timestamp: DateTime.now(),
        appId: 1,
        messageId: 1,
        rawEnvelope: Uint8List(0),
        summary: 'test',
      );

      expect(entry.isError, isFalse);
    });

    test('isError 플래그 명시적 true', () {
      final entry = LogEntry(
        direction: PacketDirection.receive,
        timestamp: DateTime.now(),
        appId: 0,
        messageId: 0,
        rawEnvelope: Uint8List(0),
        summary: '[에러]',
        isError: true,
      );

      expect(entry.isError, isTrue);
    });
  });
}
