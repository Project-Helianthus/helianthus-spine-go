package spine

import (
	"testing"

	"github.com/Project-Helianthus/helianthus-spine-go/model"
)

func TestRequestCacheDoesNotRetainSynchronousReply(t *testing.T) {
	writer := newCorrelatedWriteRecorder()
	fixture := newCorrelatedFixture(t, writer, "request-cache-reply")

	writer.onWrite = func(request model.DatagramType) {
		reply := correlatedResponse(request, model.CmdClassifierTypeReply, []model.CmdType{fixture.reply})
		if _, err := fixture.remote.HandleSpineMesssage(reply); err != nil {
			t.Errorf("handle synchronous reply: %v", err)
		}
	}

	request := fixture.request
	first, err := fixture.sender.Request(request.Classifier, &request.Source, &request.Destination, request.AckRequest, []model.CmdType{request.Cmd})
	if err != nil || first == nil {
		t.Fatalf("first request counter %v, error %v", first, err)
	}
	second, err := fixture.sender.Request(request.Classifier, &request.Source, &request.Destination, request.AckRequest, []model.CmdType{request.Cmd})
	if err != nil || second == nil {
		t.Fatalf("second request counter %v, error %v", second, err)
	}
	if *first == *second || writer.count() != 2 {
		t.Fatalf("completed request was coalesced: counters %d and %d, writes %d", *first, *second, writer.count())
	}
}
