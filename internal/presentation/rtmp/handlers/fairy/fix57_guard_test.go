// FIX_57 regression tests on Flash and H5: a guarding fairy is sent to the player and the map with the int64 creature
// model code, only one fairy guards, and every model that is sent exists in the Flash store.
package fairy

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	appfairy "mcgame-server/internal/application/fairy"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type fix57Wire struct {
	kind string
	mu   sync.Mutex
	sent [][]interface{}
}

func (w *fix57Wire) WriteCommand(_ context.Context, method string, args []interface{}) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.sent = append(w.sent, append([]interface{}{method}, args...))
	return nil
}
func (w *fix57Wire) WriteCommandSync(ctx context.Context, m string, a []interface{}) error {
	return w.WriteCommand(ctx, m, a)
}
func (w *fix57Wire) WriteResult(context.Context, int64, interface{}) error { return nil }
func (w *fix57Wire) WriteError(context.Context, int64, error) error        { return nil }
func (w *fix57Wire) Kind() string                                          { return w.kind }
func (w *fix57Wire) Close() error                                          { return nil }

func (w *fix57Wire) take() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	var out []string
	for _, call := range w.sent {
		out = append(out, fmt.Sprintf("%v", call))
	}
	w.sent = nil
	return out
}

func TestFix57_GuardingFairyFollowsWithItsModel(t *testing.T) {
	const flashStore = "../../../../../frontend/s/res"
	_, storeErr := os.Stat(flashStore)
	var rows []string
	for tid := 1; tid <= 22; tid++ {
		rows = append(rows, fmt.Sprintf(`{"id":%d,"name":"F%d","rc":%d}`, tid, tid, 2060100300000+tid))
	}
	for _, kind := range []string{"rtmp", "ws"} {
		svc := appfairy.NewService(memrepo.NewFeatures(), nil, nil, memrepo.GameData(t, map[string][]string{"TBL_FAIRY_TEMPALTE": rows}), zap.NewNop())
		h := NewHandler(svc, zap.NewNop())
		scenes := rtmp.NewSceneManager()
		h.SetSceneManager(scenes)
		dispatcher := rtmp.NewRPCDispatcher(zap.NewNop())
		h.RegisterHandlers(dispatcher)
		join := func(id uint32, charID int64) (*rtmp.Connection, *fix57Wire) {
			wire := &fix57Wire{kind: kind}
			conn := rtmp.NewConnection(id, nil, nil, zap.NewNop())
			conn.SetProtocol(kind)
			conn.SetTransport(wire)
			conn.SetCharacter(fmt.Sprint(charID))
			conn.SetSceneInfo(1, charID)
			scenes.AddToScene(conn.GetChannelID(), 1, conn)
			return conn, wire
		}
		conn, self := join(1, 10)
		_, other := join(2, 11)
		call := func(rpc string, args ...interface{}) {
			if _, err := dispatcher.Dispatch(conn, rpc, args); err != nil {
				t.Fatal(err)
			}
		}
		for tid := 1; tid <= 22; tid++ {
			if _, err := svc.Adopt(context.Background(), 10, tid); err != nil {
				t.Fatal(err)
			}
			call("changeFairyState", float64(tid), float64(1))
			visual := svc.GuardVisual(context.Background(), 10)
			code, ok := visual["resCode"].(int64)
			want := int64(2060100300000 + tid)
			if !ok || code != want {
				t.Fatalf("%s fairy %d: %v", kind, tid, visual)
			}
			if storeErr == nil {
				for _, suffix := range []string{"", "_NEW.swf"} {
					sum := md5.Sum([]byte(fmt.Sprintf("resource/creature/NPC_CRE_%06d.swf%s", code%1000000, suffix)))
					if _, err := os.Stat(filepath.Join(flashStore, hex.EncodeToString(sum[:]))); err != nil {
						t.Errorf("fairy %d: model %d%s is not in the Flash store", tid, code, suffix)
					}
				}
			}
			on := fmt.Sprintf("[onFairyOn map[cid:10 fairy:map[resCode:%d]]]", want)
			got, seen := self.take(), other.take()
			if got[len(got)-1] != on || len(seen) != 1 || seen[0] != on {
				t.Fatalf("%s fairy %d: self %v other %v", kind, tid, got, seen)
			}
			if tid > 1 && (len(got) != 4 || got[1] != fmt.Sprintf("[onUpdateFairy %d binded 1]", tid) || got[0] != fmt.Sprintf("[onUpdateFairy %d state 0]", tid-1)) {
				t.Fatalf("%s fairy %d: previous one not rested: %v", kind, tid, got)
			}
		}
		call("changeFairyState", float64(22), float64(0))
		if got := self.take(); got[len(got)-1] != "[onFairyOff 10]" || svc.GuardVisual(context.Background(), 10) != nil || other.take()[0] != "[onFairyOff 10]" {
			t.Fatalf("%s off: %v", kind, got)
		}
		call("changeFairyState", float64(1), float64(1))
		self.take()
		call("delFairy", float64(1))
		if got := self.take(); len(got) != 2 || got[1] != "[onFairyOff 10]" {
			t.Fatalf("%s delete: %v", kind, got)
		}
	}
}
