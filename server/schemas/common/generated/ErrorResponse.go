// AI-NOTE-OWNER: flatc --go로 생성되는 코드와 동일한 패턴으로 수동 작성.
// 시스템 에러 응답 (app_id=0, message_id=0일 때 payload에 담김).
package generated

import (
	flatbuffers "github.com/google/flatbuffers/go"
)

type ErrorResponse struct {
	_tab flatbuffers.Table
}

func GetRootAsErrorResponse(buf []byte, offset flatbuffers.UOffsetT) *ErrorResponse {
	n := flatbuffers.GetUOffsetT(buf[offset:])
	x := &ErrorResponse{}
	x.Init(buf, n+offset)
	return x
}

func (rcv *ErrorResponse) Init(buf []byte, i flatbuffers.UOffsetT) {
	rcv._tab.Bytes = buf
	rcv._tab.Pos = i
}

func (rcv *ErrorResponse) Table() flatbuffers.Table {
	return rcv._tab
}

func (rcv *ErrorResponse) Code() int32 {
	o := flatbuffers.UOffsetT(rcv._tab.Offset(4))
	if o != 0 {
		return rcv._tab.GetInt32(o + rcv._tab.Pos)
	}
	return 0
}

func (rcv *ErrorResponse) Message() []byte {
	o := flatbuffers.UOffsetT(rcv._tab.Offset(6))
	if o != 0 {
		return rcv._tab.ByteVector(o + rcv._tab.Pos)
	}
	return nil
}

func ErrorResponseStart(builder *flatbuffers.Builder) {
	builder.StartObject(2)
}

func ErrorResponseAddCode(builder *flatbuffers.Builder, code int32) {
	builder.PrependInt32Slot(0, code, 0)
}

func ErrorResponseAddMessage(builder *flatbuffers.Builder, message flatbuffers.UOffsetT) {
	builder.PrependUOffsetTSlot(1, flatbuffers.UOffsetT(message), 0)
}

func ErrorResponseEnd(builder *flatbuffers.Builder) flatbuffers.UOffsetT {
	return builder.EndObject()
}
