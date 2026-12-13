package monitor

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/api"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/config"
	"github.com/GEMILUXVII/BiliBeacon/internal/atoms/pusher"
)

type qqDeliveryRecorder struct {
	pusher.Pusher
	calls []string
}

func (r *qqDeliveryRecorder) SendMessages(target pusher.Target, messages []pusher.Message) error {
	r.calls = append(r.calls, target.GroupOpenID)
	if target.GroupOpenID == "B" && len(r.calls) == 2 {
		return errors.New("rate limited")
	}
	return nil
}

func TestDynamicDeliveryTracksQQGroupsByOpenID(t *testing.T) {
	recorder := &qqDeliveryRecorder{}
	s := NewDynamicScheduler(&config.Config{}, nil, recorder, nil)
	d := &dynamicDelivery{Item: &api.DynamicItem{IDStr: "101"}}
	targets := []config.PushTarget{{Type: "group", GroupOpenID: "A"}, {Type: "group", GroupOpenID: "B"}, {Type: "group", GroupOpenID: "A"}}
	if err := s.deliverDynamic(1, targets, d); err == nil {
		t.Fatal("missing failed delivery")
	}
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	var retry dynamicDelivery
	if err := json.Unmarshal(b, &retry); err != nil {
		t.Fatal(err)
	}
	if err := s.deliverDynamic(1, targets, &retry); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(recorder.calls, []string{"A", "B", "B"}) {
		t.Errorf("sent to %v", recorder.calls)
	}
}
