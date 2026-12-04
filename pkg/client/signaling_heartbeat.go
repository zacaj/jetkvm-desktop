package client

import (
	"time"

	"github.com/gorilla/websocket"
)

// signalingHeartbeatInterval matches the web UI heartbeat. The JetKVM Mini
// closes a signaling socket that only carries protocol-level pings after about
// 90-100 seconds; it keeps the socket open when it receives this text "ping",
// which it answers with a text "pong".
const signalingHeartbeatInterval = 20 * time.Second

const (
	signalingHeartbeatPing = "ping"
	signalingHeartbeatPong = "pong"
)

// sendSignalingHeartbeats sends the text heartbeat every interval until stop
// is closed, the client closes, or a write fails.
func (c *Client) sendSignalingHeartbeats(conn *websocket.Conn, stop <-chan struct{}) {
	ticker := time.NewTicker(signalingHeartbeatInterval)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-c.closeCh:
			return
		case <-ticker.C:
			if err := conn.WriteMessage(websocket.TextMessage, []byte(signalingHeartbeatPing)); err != nil {
				c.noteTransportDebug("signaling_heartbeat_error")
				return
			}
		}
	}
}
