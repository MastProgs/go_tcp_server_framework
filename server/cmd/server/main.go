// Package main은 TCP 서버의 진입점이다.
package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"go_tcp_server_framework/server/apps/echo"
	"go_tcp_server_framework/server/core/app"
	"go_tcp_server_framework/server/core/network"
	"go_tcp_server_framework/server/core/packet"
	"go_tcp_server_framework/server/core/session"
)

// AI-NOTE-OWNER: 서버 기본 바인드 주소. 커맨드라인 인자로 변경 가능.
const defaultAddr = ":9000"

func main() {
	addr := defaultAddr
	if len(os.Args) > 1 {
		addr = os.Args[1]
	}

	// 코어 컴포넌트 초기화
	router := packet.NewRouter()
	mgr := session.NewManager(router)
	registry := app.NewRegistry(router, mgr)

	// AI-NOTE-OWNER: 앱 등록 — 새 앱 추가 시 여기에 1줄 추가.
	registry.Register(echo.New())

	// TCP 리스너 시작
	listener := network.NewListener(addr, mgr.HandleConnection)

	// AI-NOTE-OWNER: graceful shutdown 처리.
	// SIGINT/SIGTERM 수신 → 리스너 Close (Accept 루프 종료) → Start() 리턴
	// → CloseAll (세션 종료 + 콜백 동기 실행) → main 자연 종료.
	// os.Exit를 사용하지 않아 모든 cleanup이 완료된 뒤 프로세스가 종료된다.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigCh
		log.Printf("[서버] 종료 신호 수신: %v", sig)
		listener.Close()
	}()

	// 리스너 시작 (블로킹 — Close 시 리턴)
	if err := listener.Start(); err != nil {
		log.Printf("[서버] 리스너 종료: %v", err)
	}

	// 리스너 종료 후 모든 활성 세션 정리 (콜백 포함)
	mgr.CloseAll()
	log.Printf("[서버] 정상 종료 완료")
}
