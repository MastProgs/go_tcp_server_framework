// AI-NOTE-OWNER: PacketParser 단위 테스트.
// TCP fragmentation/coalescing 시나리오를 검증한다.

import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:dummy_client/tcp/packet.dart';

void main() {
  group('PacketParser', () {
    late PacketParser parser;

    setUp(() {
      parser = PacketParser();
    });

    /// 하나의 완전한 패킷을 한 번에 수신
    test('완전한 패킷 단일 수신', () {
      final wire = buildWirePacket(1, 1, Uint8List.fromList([10, 20, 30]));
      final results = parser.feed(wire);
      expect(results.length, 1);
    });

    /// 길이 prefix가 분할되어 수신 (2바이트 + 나머지)
    test('길이 prefix 분할 수신', () {
      final wire = buildWirePacket(1, 1, Uint8List.fromList([1, 2, 3, 4]));

      // 처음 2바이트만 전송
      var results = parser.feed(wire.sublist(0, 2));
      expect(results, isEmpty);

      // 나머지 전송
      results = parser.feed(Uint8List.fromList(wire.sublist(2)));
      expect(results.length, 1);
    });

    /// body가 분할되어 수신 (prefix+body 일부 → 나머지)
    test('body 분할 수신', () {
      final wire = buildWirePacket(2, 3, Uint8List.fromList([5, 6, 7, 8, 9]));

      // 길이 prefix + body 절반
      final splitAt = 4 + 3; // 4바이트 prefix + 3바이트 body
      var results = parser.feed(wire.sublist(0, splitAt));
      expect(results, isEmpty);

      // 나머지 body
      results = parser.feed(Uint8List.fromList(wire.sublist(splitAt)));
      expect(results.length, 1);
    });

    /// 한 chunk에 여러 패킷 동시 수신
    test('한 chunk에 여러 패킷 동시 수신', () {
      final wire1 = buildWirePacket(1, 1, Uint8List.fromList([10]));
      final wire2 = buildWirePacket(2, 2, Uint8List.fromList([20]));
      final wire3 = buildWirePacket(3, 3, Uint8List.fromList([30]));

      final combined = BytesBuilder(copy: false)
        ..add(wire1)
        ..add(wire2)
        ..add(wire3);

      final results = parser.feed(combined.toBytes());
      expect(results.length, 3);
    });

    /// 한 패킷이 끝나고 다음 패킷의 prefix 일부만 붙어서 수신
    test('패킷 경계 걸침 수신', () {
      final wire1 = buildWirePacket(1, 1, Uint8List.fromList([1]));
      final wire2 = buildWirePacket(2, 2, Uint8List.fromList([2]));

      // wire1 전체 + wire2의 처음 2바이트
      final chunk1 = BytesBuilder(copy: false)
        ..add(wire1)
        ..add(wire2.sublist(0, 2));
      var results = parser.feed(chunk1.toBytes());
      expect(results.length, 1); // wire1만 완성

      // wire2의 나머지
      results = parser.feed(Uint8List.fromList(wire2.sublist(2)));
      expect(results.length, 1); // wire2 완성
    });

    test('reset 후 상태 초기화', () {
      final wire = buildWirePacket(1, 1, Uint8List.fromList([1]));
      // 불완전한 데이터 투입
      parser.feed(wire.sublist(0, 3));
      parser.reset();

      // reset 후 새 패킷이 정상 처리되는지 확인
      final results = parser.feed(wire);
      expect(results.length, 1);
    });
  });
}
