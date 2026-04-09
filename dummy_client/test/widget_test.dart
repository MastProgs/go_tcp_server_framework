import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:dummy_client/main.dart';

void main() {
  testWidgets('앱 초기 로드 스모크 테스트', (WidgetTester tester) async {
    await tester.pumpWidget(const DummyClientApp());

    // 서버 주소 입력 필드 존재 확인
    expect(find.byKey(const Key('server_address_input')), findsOneWidget);

    // 연결 버튼 존재 확인
    expect(find.byKey(const Key('connect_button')), findsOneWidget);

    // 상태 인디케이터 존재 확인
    expect(find.byKey(const Key('connection_status_indicator')), findsOneWidget);

    // 앱 선택 드롭다운 존재 확인
    expect(find.byKey(const Key('app_selector')), findsOneWidget);

    // Echo 입력 필드 존재 확인
    expect(find.byKey(const Key('echo_input')), findsOneWidget);

    // Echo 전송 버튼 존재 확인
    expect(find.byKey(const Key('echo_send_button')), findsOneWidget);
  });
}
