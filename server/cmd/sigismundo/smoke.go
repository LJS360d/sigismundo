package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"sigismundo/internal/stream"

	"github.com/gorilla/websocket"
)

// smoke plays one session against a server in local mode, the way the
// Activity does: start game, wait for video and audio, stop it.
//
//	sigismundo smoke [base-url] [game]
func smoke(args []string) error {
	base, game := "http://127.0.0.1:8080", "notepad"
	if len(args) > 0 {
		base = strings.TrimSuffix(args[0], "/")
	}
	if len(args) > 1 {
		game = args[1]
	}

	// Retry: under compose, the server and nginx may still be starting.
	var tok struct{ Token string }
	for i := 0; ; i++ {
		resp, err := http.Get(base + "/api/dev-token?id=smoke")
		if err == nil {
			err = errors.New(resp.Status)
			if resp.StatusCode == http.StatusOK {
				err = json.NewDecoder(resp.Body).Decode(&tok)
			}
			resp.Body.Close()
		}
		if err == nil {
			break
		}
		if i == 30 {
			return fmt.Errorf("dev token (is the server in local mode?): %w", err)
		}
		time.Sleep(time.Second)
	}

	conn, _, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(base, "http")+"/api/ws?token="+url.QueryEscape(tok.Token), nil)
	if err != nil {
		return err
	}
	defer conn.Close()
	conn.SetReadDeadline(time.Now().Add(3 * time.Minute))

	t0 := time.Now()
	var started, stopping, video, audio bool
	status := ""
	for {
		typ, b, err := conn.ReadMessage()
		if err != nil {
			return fmt.Errorf("last status %q, video %v, audio %v: %w", status, video, audio, err)
		}
		if typ == websocket.BinaryMessage {
			f := stream.Frame(b)
			video = video || f.Kind() == stream.KindVideo && f.Key()
			audio = audio || f.Kind() == stream.KindAudio
			if video && audio && !stopping {
				fmt.Printf("smoke: +%s streaming, stopping\n", time.Since(t0).Round(time.Millisecond))
				stopping = true
				if err := conn.WriteJSON(map[string]string{"t": "stop"}); err != nil {
					return err
				}
			}
			continue
		}
		var m struct {
			T, Message string
			Session    *struct{ Status string }
		}
		if err := json.Unmarshal(b, &m); err != nil {
			return err
		}
		switch {
		case m.T == "error":
			return errors.New(m.Message)
		case m.T != "state":
		case m.Session != nil:
			if m.Session.Status != status {
				status = m.Session.Status
				fmt.Printf("smoke: +%s %q\n", time.Since(t0).Round(time.Millisecond), status)
			}
		case stopping:
			fmt.Printf("smoke: +%s stopped\n", time.Since(t0).Round(time.Millisecond))
			return nil
		case started:
			return fmt.Errorf("session ended before streaming, last status %q", status)
		default:
			started = true
			if err := conn.WriteJSON(map[string]string{"t": "start", "key": game}); err != nil {
				return err
			}
		}
	}
}
