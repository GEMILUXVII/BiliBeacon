package pusher

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestDiscoverQQGroupID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upgrader := websocket.Upgrader{}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		send := func(body string) {
			if err := conn.WriteMessage(websocket.TextMessage, []byte(body)); err != nil {
				t.Error(err)
			}
		}
		send(`{"op":10,"d":{"heartbeat_interval":80}}`)
		var identify struct {
			Op   int `json:"op"`
			Data struct {
				Token   string `json:"token"`
				Intents int    `json:"intents"`
				Shard   []int  `json:"shard"`
			} `json:"d"`
		}
		if err := conn.ReadJSON(&identify); err != nil {
			t.Error(err)
			return
		}
		if identify.Op != 2 || identify.Data.Intents != 1<<25 || identify.Data.Token != "QQBot token" || len(identify.Data.Shard) != 2 || identify.Data.Shard[1] != 1 {
			t.Errorf("wrong identification: %+v", identify)
		}
		send(`{"op":0,"t":"READY","s":1,"d":{}}`)
		send(`{"op":0,"t":"GROUP_AT_MESSAGE_CREATE","s":2,"d":{"group_openid":"unrelated","content":"hello"}}`)
		send(`{"op":0,"t":"C2C_MESSAGE_CREATE","s":3,"d":{"content":"群ID"}}`)
		for {
			var beat qqEvent
			if err := conn.ReadJSON(&beat); err != nil {
				t.Error(err)
				return
			}
			if beat.Op != 1 {
				t.Errorf("unexpected operation %d", beat.Op)
				return
			}
			var seq int
			if err := json.Unmarshal(beat.Data, &seq); err != nil {
				t.Error(err)
				return
			}
			if seq == 3 {
				break
			}
		}
		send(`{"op":11}`)
		send(`{"op":0,"s":4,"t":"GROUP_AT_MESSAGE_CREATE","d":{"group_openid":"TESTGROUP","content":" 群id "}}`)
	}))
	defer server.Close()
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	ready := false
	id, err := readQQGroupID(ctx, conn, "token", func() { ready = true })
	if err != nil || id != "TESTGROUP" || !ready {
		t.Fatalf("id=%s ready=%t err=%v", id, ready, err)
	}
}
