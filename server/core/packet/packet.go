// Package packet은 Envelope FlatBuffers 생성/파싱 헬퍼를 제공한다.
package packet

import (
	"fmt"

	flatbuffers "github.com/google/flatbuffers/go"
	fb "go_tcp_server_framework/server/schemas/common/generated"
)

// BuildEnvelope는 app_id, message_id, payload로 Envelope FlatBuffers 바이트를 생성한다.
func BuildEnvelope(appID uint16, msgID uint16, payload []byte) []byte {
	builder := flatbuffers.NewBuilder(256)

	// payload 벡터 생성
	var payloadOffset flatbuffers.UOffsetT
	if len(payload) > 0 {
		payloadOffset = builder.CreateByteVector(payload)
	}

	fb.EnvelopeStart(builder)
	fb.EnvelopeAddAppId(builder, appID)
	fb.EnvelopeAddMessageId(builder, msgID)
	if len(payload) > 0 {
		fb.EnvelopeAddPayload(builder, payloadOffset)
	}
	envelope := fb.EnvelopeEnd(builder)

	builder.Finish(envelope)
	return builder.FinishedBytes()
}

// ParseEnvelope는 FlatBuffers 바이트에서 app_id, message_id, payload를 추출한다.
// AI-NOTE-OWNER: malformed 바이트 방어 — FlatBuffers reader는 유효한 버퍼를 전제하므로,
// 최소 크기 검증 + recover로 panic을 잡아 에러로 변환한다.
func ParseEnvelope(data []byte) (appID uint16, msgID uint16, payload []byte, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("malformed envelope: %v", r)
		}
	}()

	// AI-NOTE-OWNER: FlatBuffers 최소 구조 — root offset(4) + vtable soffset(4) = 최소 8바이트.
	// 그보다 짧으면 reader가 잘못된 메모리를 읽을 수 있다.
	if len(data) < 8 {
		return 0, 0, nil, fmt.Errorf("envelope 바이트가 너무 짧음: %d < 8", len(data))
	}

	envelope := fb.GetRootAsEnvelope(data, 0)
	appID = envelope.AppId()
	msgID = envelope.MessageId()
	payload = envelope.PayloadBytes()
	return appID, msgID, payload, nil
}

// BuildErrorResponse는 에러 코드와 메시지로 ErrorResponse FlatBuffers 바이트를 생성한다.
// AI-NOTE-OWNER: 에러 응답은 app_id=0, message_id=0으로 전송된다.
func BuildErrorResponse(code int32, message string) []byte {
	builder := flatbuffers.NewBuilder(256)

	msgOffset := builder.CreateString(message)

	fb.ErrorResponseStart(builder)
	fb.ErrorResponseAddCode(builder, code)
	fb.ErrorResponseAddMessage(builder, msgOffset)
	errResp := fb.ErrorResponseEnd(builder)

	builder.Finish(errResp)
	return builder.FinishedBytes()
}

// ParseErrorResponse는 FlatBuffers 바이트에서 에러 코드와 메시지를 추출한다.
func ParseErrorResponse(data []byte) (code int32, message string) {
	errResp := fb.GetRootAsErrorResponse(data, 0)
	code = errResp.Code()
	message = string(errResp.Message())
	return
}
