// AI-NOTE-OWNER: flatc --go로 생성되는 코드와 동일한 패턴으로 수동 작성.
// Echo 앱의 응답 메시지.
package generated

import (
	flatbuffers "github.com/google/flatbuffers/go"
)

type EchoResponse struct {
	_tab flatbuffers.Table
}

func GetRootAsEchoResponse(buf []byte, offset flatbuffers.UOffsetT) *EchoResponse {
	n := flatbuffers.GetUOffsetT(buf[offset:])
	x := &EchoResponse{}
	x.Init(buf, n+offset)
	return x
}

func (rcv *EchoResponse) Init(buf []byte, i flatbuffers.UOffsetT) {
	rcv._tab.Bytes = buf
	rcv._tab.Pos = i
}

func (rcv *EchoResponse) Table() flatbuffers.Table {
	return rcv._tab
}

func (rcv *EchoResponse) Message() []byte {
	o := flatbuffers.UOffsetT(rcv._tab.Offset(4))
	if o != 0 {
		return rcv._tab.ByteVector(o + rcv._tab.Pos)
	}
	return nil
}

func EchoResponseStart(builder *flatbuffers.Builder) {
	builder.StartObject(1)
}

func EchoResponseAddMessage(builder *flatbuffers.Builder, message flatbuffers.UOffsetT) {
	builder.PrependUOffsetTSlot(0, flatbuffers.UOffsetT(message), 0)
}

func EchoResponseEnd(builder *flatbuffers.Builder) flatbuffers.UOffsetT {
	return builder.EndObject()
}
