// Unit tests for FIX_25 Flash/H5 email credential parsing on global and scene RTMP connections.
package rtmp

import (
	"testing"

	rtmpmsg "mcgame-server/pkg/rtmp/message"

	"github.com/yutopp/go-amf0"
)

func TestParseCredentialsAndSceneCredentials_EmailAndTrim(t *testing.T) {
	conn, dispatcher := newGlobalConnectionForTest(t)

	ct, user, pass, _, _, _ := conn.parseCredentials([]interface{}{
		[]interface{}{"G", "  Player.Mail@Example.com  ", "md5pass", "", "false", "hash"},
	})
	if ct != "G" || user != "Player.Mail@Example.com" || pass != "md5pass" {
		t.Fatalf("parseCredentials slice got ct=%q user=%q pass=%q", ct, user, pass)
	}

	ct2, user2, pass2, _, _, lineID, charID := conn.parseSceneCredentials([]interface{}{
		map[string]interface{}{
			"0": "C",
			"1": "  Player.Mail@Example.com\t",
			"2": "md5pass",
			"3": "",
			"4": "false",
			"5": 2,
			"6": int64(456),
		},
	})
	if ct2 != "C" || user2 != "Player.Mail@Example.com" || pass2 != "md5pass" || lineID != 2 || charID != 456 {
		t.Fatalf("parseSceneCredentials map got ct=%q user=%q line=%d char=%d", ct2, user2, lineID, charID)
	}

	var authUser string
	dispatcher.Register("onConnectAuth", func(ctx *RPCContext, args []interface{}) (interface{}, error) {
		authUser, _ = args[1].(string)
		ctx.Connection.SetSession("s1", "acc-email-1", "playerOne")
		return nil, nil
	})

	cmd := &rtmpmsg.NetConnectionConnect{
		Command: rtmpmsg.NetConnectionConnectCommand{App: "line/1", TCURL: "rtmpe://127.0.0.1:1935/line/1"},
		ExtraArgs: []interface{}{
			amf0.ECMAArray{
				"0": "L",
				"1": "  player.mail@example.com ",
				"2": "md5pass",
				"3": "",
				"4": "false",
				"5": float64(1),
			},
		},
	}
	if err := conn.handleSceneConnect(cmd); err != nil {
		t.Fatalf("handleSceneConnect with email failed: %v", err)
	}
	if authUser != "player.mail@example.com" {
		t.Fatalf("expected trimmed email forwarded to onConnectAuth, got %q", authUser)
	}
	if sess := conn.GetSession(); sess.Username != "playerOne" || sess.AccountID != "acc-email-1" {
		t.Fatalf("expected canonical session username/account, got %+v", sess)
	}
}
