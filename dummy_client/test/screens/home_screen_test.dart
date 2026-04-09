// AI-NOTE-OWNER: HomeScreen UI 테스트.
// TcpClient.injectPacketForTest()를 통해 네트워크 없이 수신 패킷을 시뮬레이션하여
// 시스템 에러 로그 표시와 상세 다이얼로그를 검증한다.

import 'dart:typed_data';

import 'package:flat_buffers/flat_buffers.dart' as fb;
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:dummy_client/schemas/common/envelope.dart';
import 'package:dummy_client/screens/home_screen.dart';
import 'package:dummy_client/tcp/tcp_client.dart';

/// ErrorResponse FlatBuffers payload를 빌드한다.
Uint8List _buildErrorResponsePayload(int code, String message) {
  final builder = fb.Builder(initialSize: 256);
  final msgOffset = builder.writeString(message);
  builder.startTable(2);
  builder.addInt32(0, code);
  builder.addOffset(1, msgOffset);
  final offset = builder.endTable();
  builder.finish(offset);
  return builder.buffer;
}

/// Envelope FlatBuffers 바이트를 빌드한다 (app_id=0, message_id=0, payload=ErrorResponse).
Uint8List _buildErrorEnvelope(int code, String message) {
  final payload = _buildErrorResponsePayload(code, message);
  return buildEnvelope(0, 0, payload);
}

void main() {
  group('HomeScreen 시스템 에러 UI', () {
    testWidgets('ErrorResponse 수신 시 에러 로그가 표시된다',
        (WidgetTester tester) async {
      final client = TcpClient();
      addTearDown(client.dispose);

      await tester.pumpWidget(
        MaterialApp(home: HomeScreen(client: client)),
      );

      // ErrorResponse 패킷 주입
      final errorEnvelope = _buildErrorEnvelope(-1, 'test error msg');
      client.injectPacketForTest(errorEnvelope);

      // 스트림 이벤트가 처리될 때까지 pump
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 100));

      // 로그 리스트에 에러 요약이 표시되는지 확인
      expect(find.textContaining('[에러]'), findsOneWidget);
      expect(find.textContaining('code=-1'), findsOneWidget);
      expect(find.textContaining('test error msg'), findsOneWidget);
    });

    testWidgets('에러 로그 탭 시 상세 다이얼로그에 code/message 표시',
        (WidgetTester tester) async {
      final client = TcpClient();
      addTearDown(client.dispose);

      await tester.pumpWidget(
        MaterialApp(home: HomeScreen(client: client)),
      );

      // ErrorResponse 패킷 주입
      final errorEnvelope = _buildErrorEnvelope(-42, 'detail error');
      client.injectPacketForTest(errorEnvelope);

      await tester.pump();
      await tester.pump(const Duration(milliseconds: 100));

      // 로그 항목 탭
      final logItem = find.byKey(const Key('log_item_0'));
      expect(logItem, findsOneWidget);
      await tester.tap(logItem);
      await tester.pumpAndSettle();

      // 상세 다이얼로그가 열렸는지 확인
      expect(find.byKey(const Key('packet_detail_dialog')), findsOneWidget);

      // 에러 정보 섹션에 code와 message가 표시되는지 확인
      expect(find.text('에러 정보:'), findsOneWidget);
      expect(find.text('code: -42'), findsOneWidget);
      expect(find.text('message: detail error'), findsOneWidget);

      // 닫기 버튼으로 다이얼로그 닫기
      await tester.tap(find.byKey(const Key('packet_detail_close_button')));
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('packet_detail_dialog')), findsNothing);
    });

    testWidgets('에러 로그 텍스트가 빨간색으로 표시된다',
        (WidgetTester tester) async {
      final client = TcpClient();
      addTearDown(client.dispose);

      await tester.pumpWidget(
        MaterialApp(home: HomeScreen(client: client)),
      );

      final errorEnvelope = _buildErrorEnvelope(-1, 'red text test');
      client.injectPacketForTest(errorEnvelope);

      await tester.pump();
      await tester.pump(const Duration(milliseconds: 100));

      // 로그 항목의 Text 위젯을 찾아 색상 확인
      final logItemFinder = find.byKey(const Key('log_item_0'));
      final textWidget = tester.widget<Text>(
        find.descendant(of: logItemFinder, matching: find.byType(Text)),
      );

      expect(textWidget.style?.color, const Color(0xFFF44336));
    });
  });
}
