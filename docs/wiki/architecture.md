---
tags: [architecture, core]
status: active
updated: 2026-04-09
---
# 아키텍처

## 개요
Go 기반 TCP 서버 프레임워크. 앱별 플러그인 구조로 여러 비즈니스 로직을 독립 운영하며, 모든 통신에 FlatBuffers 직렬화를 사용한다.

## 디렉토리 구조

```
go_tcp_server_framework/
├── server/                          # Go 서버
│   ├── cmd/server/main.go          # 진입점, 앱 등록 + graceful shutdown
│   ├── core/                        # 재사용 가능한 프레임워크 코어
│   │   ├── network/                 # TCP 리스너 + 연결 래퍼
│   │   ├── session/                 # 세션 구조체 + 매니저
│   │   ├── packet/                  # Envelope 파싱/생성 + 라우터
│   │   └── app/                     # App 인터페이스 + 플러그인 등록소
│   ├── apps/                        # 앱 플러그인 (각 앱 독립 폴더)
│   │   └── echo/                    # Echo 예시 앱
│   └── schemas/common/              # 공통 FlatBuffers 스키마 (Envelope, ErrorResponse)
├── dummy_client/                    # Flutter Windows 더미 클라이언트
│   ├── lib/tcp/                     # TCP 연결 + 패킷 파서
│   ├── lib/screens/                 # UI 화면
│   ├── lib/schemas/                 # FlatBuffers 생성 Dart 코드
│   └── lib/models/                  # 로그 모델
└── scripts/                         # FlatBuffers 코드 생성 스크립트
```

## 모듈 의존 관계

```
main.go
  ├── app.Registry ─┬── packet.Router
  │     │           │
  │     ├── session.Manager ─── packet.Router
  │     └── apps/echo
  ├── session.Manager
  │     └── session.Session
  │           └── network.Connection
  └── network.Listener
```

- `main.go`가 모든 코어 모듈을 조립하고 앱을 등록
- `Registry`는 `Router`와 `Manager` 양쪽을 참조: 핸들러를 `Router`에 등록하고, 세션 종료 콜백을 `Manager`에 등록
- `Manager`는 새 연결마다 세션을 생성하고 읽기 루프를 시작
- 읽기 루프에서 수신된 패킷은 `Router`를 통해 앱 핸들러로 전달
- 앱 핸들러는 `packet.Session` 인터페이스만 의존 (순환 참조 방지)

## 핵심 파일 참조

| 컴포넌트 | 경로 | 역할 |
|----------|------|------|
| 진입점 | `server/cmd/server/main.go` | 서버 부트스트랩, 앱 등록, graceful shutdown |
| App 인터페이스 | `server/core/app/registry.go` | 플러그인 정의 + 등록소 |
| 라우터 | `server/core/packet/router.go` | app_id+message_id → 핸들러 디스패치 |
| Envelope 유틸 | `server/core/packet/packet.go` | FlatBuffers Envelope 생성/파싱 |
| 세션 매니저 | `server/core/session/manager.go` | 세션 생명주기, 읽기 루프 |
| 세션 | `server/core/session/session.go` | 개별 클라이언트 연결 대표 |
| TCP 리스너 | `server/core/network/listener.go` | 연결 수락 |
| TCP 연결 | `server/core/network/connection.go` | 길이 prefix 프레이밍 |
| Envelope 스키마 | `server/schemas/common/envelope.fbs` | 공통 와이어 포맷 정의 |
| Echo 앱 | `server/apps/echo/app.go` | 레퍼런스 플러그인 구현 |
| Flutter TCP | `dummy_client/lib/tcp/tcp_client.dart` | 클라이언트 TCP 연결 |

## 기술 스택

| 영역 | 기술 | 버전 |
|------|------|------|
| 서버 언어 | Go | 1.24.1 |
| 직렬화 | FlatBuffers | v25.12.19 (Go) |
| 클라이언트 | Flutter (Windows) | 3.7.2+ |
| 클라이언트 직렬화 | flat_buffers (Dart) | ^25.9.23 |

## 관련 문서
- [[concepts/app-plugin-interface]] — 앱 플러그인 규약
- [[features/wire-protocol]] — 와이어 프로토콜 상세
- [[features/packet-flow-diagram]] — 패킷 흐름도 (Mermaid 다이어그램)
- [[decisions]] — 설계 결정사항
