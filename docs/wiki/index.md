# Go TCP Server Framework — Wiki Index

프로젝트 전체 지식 카탈로그. AI와 사람 모두 이 페이지에서 시작하여 필요한 문서로 이동한다.

## Architecture
- [[architecture]] — 전체 아키텍처, 디렉토리 구조, 코어 모듈 관계도

## Features
- [[features/echo-app]] — Echo 예시 앱: 플러그인 구조의 레퍼런스 구현
- [[features/wire-protocol]] — 와이어 프로토콜: 4바이트 길이 prefix + FlatBuffers Envelope
- [[features/session-management]] — 세션 관리: 연결 수락, 읽기 루프, 종료 처리
- [[features/packet-routing]] — 패킷 라우팅: app_id + message_id 기반 핸들러 디스패치
- [[features/error-handling]] — 에러 처리: ErrorResponse 자동 전송, panic recovery
- [[features/flutter-dummy-client]] — Flutter 더미 클라이언트: Windows TCP 테스트 도구
- [[features/flatbuffers-codegen]] — FlatBuffers 코드 생성: 스키마 관리 및 스크립트
- [[features/packet-flow-diagram]] — 패킷 흐름도: 클라이언트-서버 간 전체 패킷 라이프사이클 Mermaid 다이어그램

## Concepts
- [[concepts/app-plugin-interface]] — 앱 플러그인 인터페이스: App 인터페이스 규약 및 등록 방법
- [[concepts/envelope]] — Envelope: 모든 패킷의 공통 래퍼 구조

## Decisions
- [[decisions]] — 주요 설계 결정사항과 근거 (ADR 스타일)

## Log
- [[log]] — 시간순 Wiki 변경 기록 (append-only)
