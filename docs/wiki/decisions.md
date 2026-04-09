---
tags: [decisions, adr]
status: active
updated: 2026-04-09
---
# 설계 결정사항

주요 설계 결정과 그 근거를 ADR(Architecture Decision Record) 스타일로 기록한다.

---

## ADR-001: FlatBuffers Envelope 방식 채택

**결정**: 와이어 프로토콜을 `4바이트 길이 prefix + FlatBuffers Envelope`로 설계. app_id, message_id를 raw binary 헤더가 아닌 FlatBuffers 테이블에 포함.

**배경**: v1에서는 `[길이][appID][msgID][payload]` 8바이트 raw binary 헤더를 사용했으나, "모든 네트워크 통신은 반드시 FlatBuffers" 요구사항과 충돌 가능성이 제기됨.

**근거**:
- 메시지 의미 단위가 전부 하나의 FlatBuffers 스키마로 기술됨
- FlatBuffers zero-copy로 app_id/message_id 읽기 비용이 raw binary과 동일 수준
- payload를 `[ubyte]`로 두면 Envelope이 내부 메시지 타입을 알 필요 없음 → 플러그인 독립성 유지

**대안 기각**: 8바이트 raw header — 기술적으로 동작하지만 FlatBuffers 강제 요구사항의 해석 여지가 생김

---

## ADR-002: main.go 명시적 앱 등록

**결정**: 앱을 `main.go`에서 명시적으로 import + Register 호출하는 방식.

**배경**: Go의 `init()` 함수 기반 자동 등록도 가능.

**근거**:
- 어떤 앱이 로드되는지 main.go만 보면 즉시 확인 가능
- 디버깅 및 가독성 우수
- 앱 ID 충돌을 서버 시작 시점에 즉시 발견
- 정적 컴파일 기반 프레임워크에서 합리적인 수준의 수동 등록

**대안 기각**: init() 자동등록 — 암묵적 로딩으로 디버깅 어려움, 로드 순서 불투명

---

## ADR-003: 에러 응답에 app_id=0, message_id=0 예약

**결정**: 시스템 수준 에러는 app_id=0, message_id=0으로 전송. 앱 플러그인은 app_id 1 이상 사용.

**근거**:
- 프레임워크 레벨의 에러 전달 경로 필요 (핸들러 에러, panic, malformed 패킷)
- 클라이언트가 시스템 에러와 앱 응답을 명확히 구분 가능
- 0번 예약은 네트워크 프로토콜의 일반적 관례

---

## ADR-004: 스키마 원본 위치 이원화

**결정**: 공통 스키마는 `server/schemas/common/`, 앱별 스키마는 `server/apps/{앱}/schemas/`.

**배경**: v1에서 루트 `schemas/`와 앱 폴더 내 스키마가 동시에 존재하는 자기모순이 있었음.

**근거**:
- 앱 스키마가 앱 폴더 하위에 있으면 "앱 폴더만 추가/삭제"하는 플러그인 구조에 부합
- 공통 스키마(Envelope, ErrorResponse)는 프레임워크 코어의 일부이므로 core 영역에 위치
- `shared` 같은 모호한 중간 디렉토리 없이 직관적 경로 사용

---

## ADR-005: 연결당 앱 바인딩 없음

**결정**: 하나의 TCP 연결에서 매 패킷마다 다른 app_id를 사용할 수 있다.

**근거**:
- "여러 앱/게임이 동시에 사용할 수 있는 구조" 요구사항에 부합
- 패킷 단위 라우팅으로 최대 유연성 확보
- 클라이언트가 하나의 연결로 여러 앱을 테스트 가능 (더미 클라이언트 사용성 향상)

---

## ADR-006: Windows 기본 생성 스크립트

**결정**: FlatBuffers 코드 생성의 기본 스크립트를 PowerShell(`.ps1`), 보조로 CMD batch(`.bat`) 및 bash(`.sh`) 제공.

**근거**:
- 유저 환경이 Windows 11
- Flutter Windows 데스크톱이 주 타겟
- PowerShell은 Windows에서 항상 사용 가능, 호환성 최고
- CMD batch는 PowerShell 미사용 환경이나 CI에서의 대안 (순수 ASCII, CP949 호환)

## 관련 문서
- [[architecture]] — 전체 아키텍처
- [[features/wire-protocol]] — ADR-001의 결과물
- [[concepts/app-plugin-interface]] — ADR-002의 결과물
- [[concepts/envelope]] — ADR-001의 결과물
