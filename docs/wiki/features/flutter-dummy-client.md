---
tags: [feature, client, flutter]
status: active
updated: 2026-04-09
---
# Flutter 더미 클라이언트

## 개요
Windows 데스크톱 전용 GUI 도구. TCP 서버에 연결하여 패킷 송수신을 테스트한다. 서버와 동일한 와이어 프로토콜(4바이트 길이 prefix + FlatBuffers Envelope)을 사용한다.

## 관련 파일
- `dummy_client/lib/main.dart` — 앱 진입점
- `dummy_client/lib/tcp/tcp_client.dart` — TCP 연결 관리 (Socket, 상태 스트림)
- `dummy_client/lib/tcp/packet.dart` — PacketParser + Envelope 빌더/파서
- `dummy_client/lib/screens/home_screen.dart` — 메인 화면 (연결 바 + 로그)
- `dummy_client/lib/screens/echo_test_screen.dart` — Echo 테스트 위젯
- `dummy_client/lib/models/log_entry.dart` — 송수신 로그 모델
- `dummy_client/lib/schemas/` — FlatBuffers 생성 Dart 코드 + 래퍼

## 기능

### TCP 연결 관리
- 서버 주소 입력 (기본 `127.0.0.1:9000`)
- 연결/해제 버튼
- 상태 인디케이터: 연결=#4CAF50(초록), 끊김=#F44336(빨강)

### 앱 선택
- DropdownButton으로 테스트할 앱 선택
- 현재 Echo 1개 등록

### Echo 테스트
- 메시지 TextField + 전송 버튼
- 응답 수신 시 메시지 텍스트 표시

### 송수신 로그
- 화면 하단 40% 영역, ListView
- 각 항목: 방향(→/←) + 타임스탬프(HH:mm:ss.SSS) + app_id + message_id + 요약(50자)
- 항목 탭 → 다이얼로그 (HEX 덤프 + 디코딩 필드)

### 시스템 에러 표시
- app_id=0 수신 → ErrorResponse 디코딩
- 빨간색 로그 항목 + 상세 보기에서 code/message 표시

## UI 레이아웃
- **상단 바** (56px): [서버 주소 TextField (flex:3)] [연결 버튼] [12x12 원형 상태 인디케이터]
- **앱 선택** (48px): DropdownButton 전체 폭
- **중앙** (flex:6): 앱별 테스트 위젯
- **하단** (flex:4): 송수신 로그 ListView, Divider로 분리

## TCP 통신 구현
- `dart:io` Socket 클래스 사용
- PacketParser: TCP 스트림을 패킷 단위로 분리 (버퍼 누적 → 4바이트 길이 → 해당 크기만큼 수신)
- TcpClient 상태: disconnected → connecting → connected

## 빌드 및 실행
```
cd dummy_client && flutter run -d windows
```

## 관련 문서
- [[features/wire-protocol]] — 서버와 동일한 프로토콜
- [[features/echo-app]] — Echo 앱 테스트 대상
- [[features/error-handling]] — 에러 표시
