package network

import (
	"encoding/binary"
	"net"
	"testing"
)

// AI-NOTE-OWNER: net.Pipe()를 사용한 Connection 단위 테스트.
// 실제 TCP 소켓 대신 메모리 내 파이프를 사용.

func TestConnection_WriteAndReadEnvelope(t *testing.T) {
	// net.Pipe로 양방향 연결 생성
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	writer := NewConnection(clientConn)
	reader := NewConnection(serverConn)

	testData := []byte("hello flatbuffers envelope")

	// 쓰기 고루틴
	go func() {
		if err := writer.WriteEnvelope(testData); err != nil {
			t.Errorf("WriteEnvelope 실패: %v", err)
		}
	}()

	// 읽기
	got, err := reader.ReadEnvelope()
	if err != nil {
		t.Fatalf("ReadEnvelope 실패: %v", err)
	}

	if string(got) != string(testData) {
		t.Errorf("데이터 불일치: got=%s, want=%s", string(got), string(testData))
	}
}

func TestConnection_ReadEnvelope_OversizeReject(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	reader := NewConnection(serverConn)

	// MaxEnvelopeSize 초과하는 길이 prefix 전송
	go func() {
		var buf [4]byte
		binary.BigEndian.PutUint32(buf[:], MaxEnvelopeSize+1)
		clientConn.Write(buf[:])
	}()

	_, err := reader.ReadEnvelope()
	if err == nil {
		t.Fatal("최대 크기 초과 패킷에서 에러가 발생하지 않음")
	}
}

func TestConnection_MultipleEnvelopes(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	writer := NewConnection(clientConn)
	reader := NewConnection(serverConn)

	messages := []string{"first", "second", "third"}

	go func() {
		for _, msg := range messages {
			if err := writer.WriteEnvelope([]byte(msg)); err != nil {
				t.Errorf("WriteEnvelope 실패: %v", err)
				return
			}
		}
	}()

	for _, want := range messages {
		got, err := reader.ReadEnvelope()
		if err != nil {
			t.Fatalf("ReadEnvelope 실패: %v", err)
		}
		if string(got) != want {
			t.Errorf("데이터 불일치: got=%s, want=%s", string(got), want)
		}
	}
}
