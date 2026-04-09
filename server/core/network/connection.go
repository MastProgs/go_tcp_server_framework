// Package network는 TCP 연결의 저수준 I/O를 담당한다.
package network

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"sync"
)

// AI-NOTE-OWNER: 최대 Envelope 크기 16MB. 초과 시 연결 강제 종료.
const MaxEnvelopeSize = 16 * 1024 * 1024 // 16MB

// Connection은 net.Conn을 래핑하여 4바이트 길이 prefix 기반
// Envelope 단위 읽기/쓰기를 제공한다.
type Connection struct {
	conn   net.Conn
	reader *bufio.Reader
	mu     sync.Mutex // 쓰기 동시성 보호
}

// NewConnection은 net.Conn을 래핑한 Connection을 생성한다.
func NewConnection(conn net.Conn) *Connection {
	return &Connection{
		conn:   conn,
		reader: bufio.NewReader(conn),
	}
}

// ReadEnvelope는 4바이트 길이 prefix를 읽고, 해당 크기만큼 Envelope 바이트를 읽어 반환한다.
// AI-NOTE-OWNER: 프레임 구조 [4바이트 big-endian uint32 길이][N바이트 Envelope FlatBuffers]
func (c *Connection) ReadEnvelope() ([]byte, error) {
	// 4바이트 길이 읽기
	var lengthBuf [4]byte
	if _, err := io.ReadFull(c.reader, lengthBuf[:]); err != nil {
		return nil, fmt.Errorf("길이 prefix 읽기 실패: %w", err)
	}

	length := binary.BigEndian.Uint32(lengthBuf[:])

	// 최대 크기 검증
	if length > MaxEnvelopeSize {
		return nil, fmt.Errorf("Envelope 크기 초과: %d > %d", length, MaxEnvelopeSize)
	}

	if length == 0 {
		return nil, fmt.Errorf("Envelope 크기가 0")
	}

	// Envelope 바이트 읽기
	buf := make([]byte, length)
	if _, err := io.ReadFull(c.reader, buf); err != nil {
		return nil, fmt.Errorf("Envelope 바이트 읽기 실패: %w", err)
	}

	return buf, nil
}

// WriteEnvelope는 Envelope 바이트에 4바이트 길이 prefix를 붙여 전송한다.
func (c *Connection) WriteEnvelope(data []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	var lengthBuf [4]byte
	binary.BigEndian.PutUint32(lengthBuf[:], uint32(len(data)))

	// 길이 prefix + 데이터를 한 번에 전송
	if _, err := c.conn.Write(lengthBuf[:]); err != nil {
		return fmt.Errorf("길이 prefix 쓰기 실패: %w", err)
	}
	if _, err := c.conn.Write(data); err != nil {
		return fmt.Errorf("Envelope 바이트 쓰기 실패: %w", err)
	}

	return nil
}

// Close는 TCP 연결을 종료한다.
func (c *Connection) Close() error {
	return c.conn.Close()
}

// RemoteAddr는 원격 주소를 반환한다.
func (c *Connection) RemoteAddr() net.Addr {
	return c.conn.RemoteAddr()
}
