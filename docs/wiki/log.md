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

## [2026-04-09] ingest | 패킷 흐름도 Mermaid 다이어그램 추가

코드 구조 분석 기반으로 TCP 클라이언트-서버 간 전체 패킷 흐름을 Mermaid 다이어그램으로 시각화.

### 생성된 문서
- `features/packet-flow-diagram.md` — 6개 Mermaid 다이어그램 포함:
  1. 서버 초기화 흐름 (sequence diagram)
  2. 전체 패킷 흐름 정상 경로 (sequence diagram, Echo 앱 예시)
  3. 패킷 수신 처리 판단 흐름 (flowchart, 분기별 색상 구분)
  4. 에러 처리 흐름 5개 시나리오 (sequence diagram)
  5. 세션 종료 및 Graceful Shutdown (sequence diagram)
  6. 와이어 포맷 구조 (flowchart)

### 갱신된 문서
- `index.md` — Features 섹션에 packet-flow-diagram 추가
- `architecture.md` — 관련 문서에 패킷 흐름도 교차 참조 추가
- `features/wire-protocol.md` — 관련 문서에 교차 참조 추가
- `features/packet-routing.md` — 관련 문서에 교차 참조 추가
- `features/session-management.md` — 관련 문서에 교차 참조 추가
- `features/error-handling.md` — 관련 문서에 교차 참조 추가
- `features/echo-app.md` — 관련 문서에 교차 참조 추가

### 소스
- 코드 구조 직접 분석 (server/core/ 전체, server/apps/echo/, server/cmd/server/main.go)

## [2026-04-09] lint | 패킷 흐름도 정확성 보정 (Codex ① 리뷰 반영)

코드 대조 기반으로 Codex ① 리뷰 지적 2건 반영.

### 수정 내역
- `features/packet-flow-diagram.md` 섹션 3 (flowchart): "응답 전송 완료" → "핸들러 정상 완료(응답은 핸들러가 session.Send로 직접 전송)" 수정. 근거: `router.go:74`는 핸들러를 호출만 하고 정상 반환 시 자동 응답 없음. 응답 전송은 앱 핸들러의 책임
- `features/packet-flow-diagram.md` 섹션 4 (에러 시퀀스): 시나리오 1,2에서 `Router->>Client` → `Router->>Session: Send(0,0,errPayload)` → `Session->>Conn: WriteEnvelope(data)` → `Conn->>Client`로 수정. Session participant 추가. 근거: `router.go:83`이 `session.Send()`를 호출하고 `session.go:48-50`에서 BuildEnvelope → WriteEnvelope 순으로 전송

## [2026-04-09] ingest | CMD batch 코드 생성 스크립트 추가

`scripts/generate_flatbuffers.bat` 생성 — 기존 `.ps1`/`.sh`와 동일 기능의 Windows CMD batch 스크립트.

### 갱신된 문서
- `features/flatbuffers-codegen.md` — 관련 파일에 `.bat` 추가, 실행 방법 섹션에 CMD 명령 추가 (구현 시 반영 완료)
- `decisions.md` — ADR-006에 CMD batch 보조 스크립트 언급 추가

### 소스
- Director 구현 검수 통과
