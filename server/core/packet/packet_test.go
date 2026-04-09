package packet

import (
	"testing"
)

func TestBuildAndParseEnvelope(t *testing.T) {
	// 기본 Envelope 생성/파싱 왕복 테스트
	appID := uint16(1)
	msgID := uint16(2)
	payload := []byte("hello world")

	data := BuildEnvelope(appID, msgID, payload)
	if len(data) == 0 {
		t.Fatal("BuildEnvelope 결과가 빈 바이트")
	}

	gotAppID, gotMsgID, gotPayload, err := ParseEnvelope(data)
	if err != nil {
		t.Fatalf("ParseEnvelope 에러: %v", err)
	}
	if gotAppID != appID {
		t.Errorf("app_id 불일치: got=%d, want=%d", gotAppID, appID)
	}
	if gotMsgID != msgID {
		t.Errorf("message_id 불일치: got=%d, want=%d", gotMsgID, msgID)
	}
	if string(gotPayload) != string(payload) {
		t.Errorf("payload 불일치: got=%s, want=%s", string(gotPayload), string(payload))
	}
}

func TestBuildAndParseEnvelope_EmptyPayload(t *testing.T) {
	// 빈 payload 허용 테스트
	data := BuildEnvelope(5, 10, nil)
	appID, msgID, payload, err := ParseEnvelope(data)
	if err != nil {
		t.Fatalf("ParseEnvelope 에러: %v", err)
	}

	if appID != 5 {
		t.Errorf("app_id 불일치: got=%d, want=5", appID)
	}
	if msgID != 10 {
		t.Errorf("message_id 불일치: got=%d, want=10", msgID)
	}
	if payload != nil {
		t.Errorf("빈 payload 기대했으나 값이 있음: %v", payload)
	}
}

func TestParseEnvelope_MalformedTooShort(t *testing.T) {
	// 8바이트 미만 → 즉시 에러 반환 (panic 아님)
	_, _, _, err := ParseEnvelope([]byte{0x01, 0x02})
	if err == nil {
		t.Fatal("짧은 바이트에서 에러가 반환되지 않음")
	}
}

func TestParseEnvelope_MalformedGarbage(t *testing.T) {
	// 8바이트 이상이지만 유효한 FlatBuffers가 아닌 쓰레기 바이트
	garbage := make([]byte, 64)
	for i := range garbage {
		garbage[i] = byte(i * 7)
	}
	// panic 없이 에러 또는 정상 반환 둘 다 OK — panic만 아니면 된다
	_, _, _, _ = ParseEnvelope(garbage)
}

func TestBuildAndParseErrorResponse(t *testing.T) {
	code := int32(-1)
	msg := "test error message"

	data := BuildErrorResponse(code, msg)
	if len(data) == 0 {
		t.Fatal("BuildErrorResponse 결과가 빈 바이트")
	}

	gotCode, gotMsg := ParseErrorResponse(data)
	if gotCode != code {
		t.Errorf("code 불일치: got=%d, want=%d", gotCode, code)
	}
	if gotMsg != msg {
		t.Errorf("message 불일치: got=%s, want=%s", gotMsg, msg)
	}
}
