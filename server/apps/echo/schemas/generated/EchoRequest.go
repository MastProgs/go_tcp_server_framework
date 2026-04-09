// AI-NOTE-OWNER: flatc --go로 생성되는 코드와 동일한 패턴으로 수동 작성.
// Echo 앱의 요청 메시지.
package generated

import (
	flatbuffers "github.com/google/flatbuffers/go"
)

type EchoRequest struct {
	_tab flatbuffers.Table
}

func GetRootAsEchoRequest(buf []byte, offset flatbuffers.UOffsetT) *EchoRequest {
	n := flatbuffers.GetUOffsetT(buf[offset:])
	x := &EchoRequest{}
	x.Init(buf, n+offset)
	return x
}

func (rcv *EchoRequest) Init(buf []byte, i flatbuffers.UOffsetT) {
	rcv._tab.Bytes = buf
	rcv._tab.Pos = i
}

func (rcv *EchoRequest) Table() flatbuffers.Table {
	return rcv._tab
}

func (rcv *EchoRequest) Message() []byte {
	o := flatbuffers.UOffsetT(rcv._tab.Offset(4))
	if o != 0 {
		return rcv._tab.ByteVector(o + rcv._tab.Pos)
	}
	return nil
}

func EchoRequestStart(builder *flatbuffers.Builder) {
	builder.StartObject(1)
}

func EchoRequestAddMessage(builder *flatbuffers.Builder, message flatbuffers.UOffsetT) {
	builder.PrependUOffsetTSlot(0, flatbuffers.UOffsetT(message), 0)
}

func EchoRequestEnd(builder *flatbuffers.Builder) flatbuffers.UOffsetT {
	return builder.EndObject()
}
