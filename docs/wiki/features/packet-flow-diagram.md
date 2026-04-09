---
tags: [feature, protocol, diagram, core]
status: active
updated: 2026-04-09
---
# 패킷 흐름도

## 개요
TCP 클라이언트와 서버 간 전체 패킷 흐름을 Mermaid 다이어그램으로 시각화한다. 연결 수립부터 패킷 송수신, 라우팅, 핸들러 처리, 응답 반환까지의 전 과정을 포함한다.

## 관련 파일
- `server/core/network/listener.go` — TCP 연결 수락
- `server/core/network/connection.go` — 길이 prefix 프레이밍 (ReadEnvelope, WriteEnvelope)
- `server/core/session/manager.go` — 세션 생성, 읽기 루프, 종료 처리
- `server/core/session/session.go` — 세션 구조체, Send()
- `server/core/packet/packet.go` — Envelope 파싱/생성
- `server/core/packet/router.go` — 핸들러 디스패치
- `server/core/app/registry.go` — 앱 등록

## 1. 서버 초기화 흐름

서버 시작 시 모듈 조립과 앱 등록 순서.

```mermaid
sequenceDiagram
    participant Main as main.go
    participant Router as packet.Router
    participant Manager as session.Manager
    participant Registry as app.Registry
    participant Echo as echo.EchoApp
    participant Listener as network.Listener

    Main->>Router: NewRouter()
    Main->>Manager: NewManager(router)
    Main->>Registry: NewRegistry(router, manager)

    Main->>Echo: echo.New()
    Main->>Registry: Register(echoApp)
    Registry->>Router: Register(appID=1, msgID=1, HandleEcho)
    Registry->>Manager: OnSessionClosed(echoApp.OnSessionClosed)

    Main->>Listener: NewListener(addr, mgr.HandleConnection)
    Main->>Listener: Start()
    Note over Listener: net.Listen() → Accept() 루프 시작
```

## 2. 전체 패킷 흐름 (정상 경로)

클라이언트 연결부터 응답 수신까지의 전체 시퀀스. Echo 앱을 예시로 사용.

```mermaid
sequenceDiagram
    participant Client as TCP Client
    participant Listener as network.Listener
    participant Conn as network.Connection
    participant Manager as session.Manager
    participant Session as session.Session
    participant Parser as packet.ParseEnvelope
    participant Router as packet.Router
    participant Handler as echo.HandleEcho
    participant Builder as packet.BuildEnvelope

    %% 연결 수립
    Client->>Listener: TCP 연결 요청
    Listener->>Conn: NewConnection(conn)
    Listener->>Manager: HandleConnection(conn)
    Manager->>Session: NewSession(conn) [ID 자동 부여]
    Manager->>Manager: sessions 맵에 저장
    Manager->>Manager: readLoop(session) 시작

    %% 패킷 전송
    Note over Client: FlatBuffers로 EchoRequest 직렬화<br/>→ BuildEnvelope(appID=1, msgID=1, payload)<br/>→ 4바이트 길이 prefix 부착
    Client->>Conn: [4B 길이][Envelope 바이트]

    %% 수신 및 파싱
    Conn->>Conn: ReadEnvelope()<br/>4B 읽기 → 길이 검증 (≤16MB)<br/>→ N바이트 읽기
    Conn->>Manager: envelope 바이트 반환
    Manager->>Parser: ParseEnvelope(data)
    Parser->>Parser: FlatBuffers 디코딩<br/>appID=1, msgID=1, payload 추출
    Parser->>Manager: (appID, msgID, payload)

    %% 라우팅
    Manager->>Router: Route(session, 1, 1, payload)
    Router->>Router: handlers[1][1] 조회 (RLock)
    Router->>Handler: handler(session, payload)

    %% 핸들러 처리
    Handler->>Handler: FlatBuffers 역직렬화<br/>GetRootAsEchoRequest(payload)
    Handler->>Handler: message 추출
    Handler->>Handler: FlatBuffers 직렬화<br/>EchoResponse 생성
    Handler->>Session: Send(appID=1, msgID=1, respBytes)

    %% 응답 전송
    Session->>Builder: BuildEnvelope(1, 1, respBytes)
    Builder->>Session: envelope 바이트
    Session->>Conn: WriteEnvelope(data)
    Note over Conn: Mutex 잠금<br/>4B 길이 prefix 쓰기<br/>Envelope 바이트 쓰기
    Conn->>Client: [4B 길이][Response Envelope]
    Note over Client: 4B 읽기 → Envelope 디코딩<br/>→ EchoResponse 역직렬화
```

## 3. 패킷 수신 처리 판단 흐름

서버가 패킷을 수신한 후 각 단계에서의 분기 처리.

```mermaid
flowchart TD
    A[readLoop: 패킷 수신 대기] --> B{ReadEnvelope 성공?}

    B -->|네트워크 에러 / EOF| C[읽기 루프 종료]
    C --> C1[removeSession]
    C1 --> C2[OnSessionClosed 콜백 호출]
    C2 --> C3[연결 Close]

    B -->|16MB 초과| D[에러 반환 → 읽기 루프 종료]
    D --> C1

    B -->|성공| E{ParseEnvelope 성공?}

    E -->|malformed| F[경고 로그 출력]
    F --> A

    E -->|성공| G{app_id 등록됨?}

    G -->|미등록| H["경고 로그: 미등록 app_id"]
    H --> A

    G -->|등록됨| I{message_id 등록됨?}

    I -->|미등록| J["경고 로그: 미등록 message_id"]
    J --> A

    I -->|등록됨| K[핸들러 호출]

    K --> L{핸들러 결과?}

    L -->|정상 반환| M["핸들러 정상 완료<br/>(응답은 핸들러가 session.Send로 직접 전송)"]
    M --> A

    L -->|error 반환| N["ErrorResponse 자동 전송<br/>(app_id=0, msg_id=0, code=-1)"]
    N --> A

    L -->|panic 발생| O["recover → ErrorResponse 전송<br/>(app_id=0, msg_id=0, code=-1)"]
    O --> A

    style C fill:#f66,color:#fff
    style C3 fill:#f66,color:#fff
    style D fill:#f66,color:#fff
    style F fill:#fa0,color:#fff
    style H fill:#fa0,color:#fff
    style J fill:#fa0,color:#fff
    style M fill:#6c6,color:#fff
    style N fill:#f96,color:#fff
    style O fill:#f96,color:#fff
```

## 4. 에러 처리 흐름

에러 시나리오별 서버-클라이언트 간 상호작용.

```mermaid
sequenceDiagram
    participant Client as TCP Client
    participant Conn as network.Connection
    participant Manager as session.Manager
    participant Session as session.Session
    participant Router as packet.Router
    participant Handler as App Handler

    rect rgb(255, 240, 240)
    Note over Client,Handler: 시나리오 1: 핸들러 에러 반환
    Client->>Conn: [4B][Envelope]
    Conn->>Manager: envelope 바이트
    Manager->>Router: Route(sess, appID, msgID, payload)
    Router->>Handler: handler(session, payload)
    Handler-->>Router: return error
    Router->>Router: BuildErrorResponse(code=-1, msg)
    Router->>Session: Send(0, 0, errPayload)
    Session->>Conn: WriteEnvelope(data)
    Conn->>Client: [4B][Envelope(app_id=0, msg_id=0, ErrorResponse)]
    Note over Client: 연결 유지됨
    end

    rect rgb(255, 235, 235)
    Note over Client,Handler: 시나리오 2: 핸들러 panic
    Client->>Conn: [4B][Envelope]
    Conn->>Manager: envelope 바이트
    Manager->>Router: Route(sess, appID, msgID, payload)
    Router->>Handler: handler(session, payload)
    Handler--xRouter: panic!
    Router->>Router: recover → BuildErrorResponse
    Router->>Session: Send(0, 0, errPayload)
    Session->>Conn: WriteEnvelope(data)
    Conn->>Client: [4B][Envelope(app_id=0, msg_id=0, ErrorResponse)]
    Note over Client: 연결 유지됨
    end

    rect rgb(255, 250, 230)
    Note over Client,Handler: 시나리오 3: 미등록 app_id / message_id
    Client->>Conn: [4B][Envelope(app_id=99)]
    Conn->>Manager: envelope 바이트
    Manager->>Router: Route(sess, 99, msgID, payload)
    Router->>Router: handlers[99] 없음 → 경고 로그
    Note over Client: 응답 없음, 연결 유지됨
    end

    rect rgb(240, 240, 255)
    Note over Client,Handler: 시나리오 4: malformed Envelope
    Client->>Conn: [4B][깨진 바이트]
    Conn->>Manager: 바이트 데이터
    Manager->>Manager: ParseEnvelope 실패 → 경고 로그
    Note over Client: 응답 없음, 연결 유지됨
    end

    rect rgb(255, 230, 230)
    Note over Client,Handler: 시나리오 5: 16MB 초과 패킷
    Client->>Conn: [4B: 17MB 길이]
    Conn->>Conn: 크기 검증 실패 → 에러 반환
    Conn--xManager: readLoop 종료
    Manager->>Manager: removeSession → 연결 종료
    Note over Client: 연결 끊김
    end
```

## 5. 세션 종료 및 Graceful Shutdown

정상 종료와 강제 종료 두 경로를 포함.

```mermaid
sequenceDiagram
    participant OS as OS Signal
    participant Main as main.go
    participant Listener as network.Listener
    participant Manager as session.Manager
    participant Session as session.Session
    participant App as 앱 플러그인

    rect rgb(230, 245, 255)
    Note over OS,App: 경로 A: 클라이언트 연결 종료 (정상)
    Note over Session: readLoop에서 EOF 수신
    Session->>Manager: readLoop 종료
    Manager->>Manager: removeSession(sess)
    Manager->>Session: Close() [sync.Once]
    Manager->>App: OnSessionClosed(sess)
    end

    rect rgb(255, 245, 230)
    Note over OS,App: 경로 B: 서버 Graceful Shutdown
    OS->>Main: SIGINT / SIGTERM
    Main->>Listener: Close()
    Note over Listener: Accept() 루프 종료
    Listener->>Main: Start() 반환
    Main->>Manager: CloseAll()
    loop 모든 활성 세션
        Manager->>Session: Close() [sync.Once]
        Manager->>App: OnSessionClosed(sess)
    end
    Note over Main: main() 정상 종료
    end
```

## 6. 와이어 포맷 구조

패킷이 네트워크를 통해 전송되는 실제 바이트 구조.

```mermaid
flowchart LR
    subgraph TCP["TCP 스트림"]
        direction LR
        subgraph Frame1["패킷 1"]
            L1["4B<br/>길이<br/>(big-endian)"]
            subgraph Env1["FlatBuffers Envelope"]
                A1["app_id<br/>ushort"]
                M1["msg_id<br/>ushort"]
                subgraph P1["payload [ubyte]"]
                    FB1["FlatBuffers<br/>메시지 바이트<br/>(예: EchoRequest)"]
                end
            end
        end
        subgraph Frame2["패킷 2"]
            L2["4B<br/>길이"]
            Env2["Envelope ..."]
        end
    end

    style L1 fill:#4a9,color:#fff
    style A1 fill:#69c,color:#fff
    style M1 fill:#69c,color:#fff
    style FB1 fill:#96c,color:#fff
    style L2 fill:#4a9,color:#fff
    style Env2 fill:#69c,color:#fff
```

## 관련 문서
- [[architecture]] — 전체 아키텍처 및 모듈 관계
- [[features/wire-protocol]] — 와이어 프로토콜 상세 규격
- [[features/session-management]] — 세션 생명주기 상세
- [[features/packet-routing]] — 라우팅 동작 상세
- [[features/error-handling]] — 에러 시나리오별 처리
- [[features/echo-app]] — 다이어그램 예시에 사용된 Echo 앱
- [[concepts/envelope]] — Envelope 개념 및 설계 근거
