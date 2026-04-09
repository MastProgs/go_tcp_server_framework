# 변경 기록

시간순 변경 이력. append-only.

---

## [2026-04-09] ingest | 프로젝트 초기 Wiki 구축

프로젝트 전체 구현 완료 후 첫 Wiki 작성. 기획서 v3 최종 합의 + 구현 결과(35/35 테스트 통과) 기반.

### 생성된 문서
- `index.md` — 전체 카탈로그
- `architecture.md` — 아키텍처, 디렉토리 구조, 모듈 관계도
- `features/wire-protocol.md` — 4바이트 prefix + FlatBuffers Envelope 와이어 프로토콜
- `features/echo-app.md` — Echo 예시 앱 (플러그인 레퍼런스)
- `features/session-management.md` — 세션 생명주기, 읽기 루프, graceful shutdown
- `features/packet-routing.md` — app_id+message_id 기반 핸들러 디스패치
- `features/error-handling.md` — ErrorResponse 자동 전송, panic recovery
- `features/flutter-dummy-client.md` — Flutter Windows 더미 클라이언트
- `features/flatbuffers-codegen.md` — FlatBuffers 스키마 관리 및 코드 생성
- `concepts/app-plugin-interface.md` — App 인터페이스 규약, 등록 방법, 추가 절차
- `concepts/envelope.md` — Envelope 개념 및 설계 근거
- `decisions.md` — 6개 ADR (Envelope 방식, 명시적 등록, 에러 예약, 스키마 위치, 앱 바인딩, 스크립트)
- `log.md` — 변경 기록

### 소스
- 기획서 v3 (기획팀 합의 완료)
- Director 구현 검수 결과 (35/35 PASS)

## [2026-04-09] lint | 코드 대조 기반 정확성 보정 (리뷰 피드백 반영)

Codex ① 리뷰 지적 3건을 코드와 직접 대조하여 수정.

### 수정 내역
- `features/error-handling.md` 수정: 개요에서 "malformed 패킷도 ErrorResponse로 변환"이라는 부정확한 서술 제거. ErrorResponse 자동 전송은 핸들러 error/panic일 때만 발생(router.go). malformed Envelope은 경고 로그 후 무시(manager.go). 16MB 초과는 연결 종료(connection.go). 에러 시나리오 테이블에 처리 위치 컬럼과 ErrorResponse 전송 여부 컬럼 추가
- `concepts/app-plugin-interface.md` 수정: 새 앱 추가 절차의 스키마 경로를 `schemas/{앱이름}.fbs` → `server/apps/{앱이름}/schemas/{앱이름}.fbs`로 정정. 실제 파일 구조 및 flatbuffers-codegen.md와 일치하도록 통일
- `architecture.md` 수정: 모듈 의존 관계도에 `Registry → Manager` 의존 추가 (registry.go가 *session.Manager를 직접 보유하고 OnSessionClosed 콜백 등록). Go 버전을 `1.21+` → `1.24.1`로 정정 (go.mod 실제 값 반영)
