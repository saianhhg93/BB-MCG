// FIX_118 Review Round 1 R3 tests: Redis delete-before-evict ordering with an in-process fake RESP2 server.
package cache

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/skill"
	"mcgame-server/internal/infrastructure/config"
	infraredis "mcgame-server/internal/infrastructure/redis"

	"go.uber.org/zap"
)

type fakeRESPServer struct {
	ln      net.Listener
	mu      sync.Mutex
	store   map[string]string
	failDel atomic.Bool
	delHits atomic.Int64
	wg      sync.WaitGroup
}

func startFakeRESPServer(t *testing.T) (*fakeRESPServer, *infraredis.Client) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen fake redis: %v", err)
	}
	srv := &fakeRESPServer{
		ln:    ln,
		store: make(map[string]string),
	}
	srv.wg.Add(1)
	go func() {
		defer srv.wg.Done()
		for {
			conn, acceptErr := ln.Accept()
			if acceptErr != nil {
				return
			}
			srv.wg.Add(1)
			go func(c net.Conn) {
				defer srv.wg.Done()
				defer c.Close()
				srv.serveConn(c)
			}(conn)
		}
	}()

	host, portStr, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		_ = ln.Close()
		t.Fatalf("split addr: %v", err)
	}
	port, _ := strconv.Atoi(portStr)
	client, err := infraredis.NewClient(config.RedisConfig{Host: host, Port: port}, zap.NewNop())
	if err != nil {
		_ = ln.Close()
		t.Fatalf("NewClient fake redis: %v", err)
	}
	t.Cleanup(func() {
		_ = client.Close()
		_ = ln.Close()
		srv.wg.Wait()
	})
	return srv, client
}

func (s *fakeRESPServer) serveConn(conn net.Conn) {
	r := bufio.NewReader(conn)
	for {
		args, err := readRESPCommand(r)
		if err != nil {
			return
		}
		if len(args) == 0 {
			continue
		}
		cmd := strings.ToUpper(args[0])
		switch cmd {
		case "HELLO":
			_, _ = io.WriteString(conn, "-ERR unknown command 'HELLO'\r\n")
		case "CLIENT":
			_, _ = io.WriteString(conn, "+OK\r\n")
		case "PING":
			_, _ = io.WriteString(conn, "+PONG\r\n")
		case "QUIT":
			_, _ = io.WriteString(conn, "+OK\r\n")
			return
		case "SET":
			if len(args) < 3 {
				_, _ = io.WriteString(conn, "-ERR wrong number of arguments\r\n")
				continue
			}
			s.mu.Lock()
			s.store[args[1]] = args[2]
			s.mu.Unlock()
			_, _ = io.WriteString(conn, "+OK\r\n")
		case "GET":
			if len(args) < 2 {
				_, _ = io.WriteString(conn, "-ERR wrong number of arguments\r\n")
				continue
			}
			s.mu.Lock()
			val, ok := s.store[args[1]]
			s.mu.Unlock()
			if !ok {
				_, _ = io.WriteString(conn, "$-1\r\n")
				continue
			}
			_, _ = fmt.Fprintf(conn, "$%d\r\n%s\r\n", len(val), val)
		case "DEL":
			s.delHits.Add(1)
			if s.failDel.Load() {
				_, _ = io.WriteString(conn, "-ERR simulated del error\r\n")
				continue
			}
			removed := 0
			s.mu.Lock()
			for _, key := range args[1:] {
				if _, ok := s.store[key]; ok {
					delete(s.store, key)
					removed++
				}
			}
			s.mu.Unlock()
			_, _ = fmt.Fprintf(conn, ":%d\r\n", removed)
		default:
			_, _ = fmt.Fprintf(conn, "-ERR unknown command '%s'\r\n", cmd)
		}
	}
}

func readRESPCommand(r *bufio.Reader) ([]string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return nil, err
	}
	line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
	if len(line) == 0 {
		return nil, nil
	}
	if line[0] != '*' {
		return strings.Fields(line), nil
	}
	count, err := strconv.Atoi(line[1:])
	if err != nil || count < 0 {
		return nil, fmt.Errorf("invalid array length: %q", line)
	}
	args := make([]string, 0, count)
	for i := 0; i < count; i++ {
		hdr, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		hdr = strings.TrimSuffix(strings.TrimSuffix(hdr, "\n"), "\r")
		if len(hdr) == 0 || hdr[0] != '$' {
			return nil, fmt.Errorf("invalid bulk header: %q", hdr)
		}
		size, err := strconv.Atoi(hdr[1:])
		if err != nil || size < 0 {
			return nil, fmt.Errorf("invalid bulk length: %q", hdr)
		}
		buf := make([]byte, size+2)
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, err
		}
		args = append(args, string(buf[:size]))
	}
	return args, nil
}

func (s *fakeRESPServer) hasKey(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.store[key]
	return ok
}

func setupFIX118RedisEvictCache(t *testing.T) (*fakeRESPServer, *PlayerCache, *copySkillRepo, *CachedSkillRepository) {
	t.Helper()
	srv, redisClient := startFakeRESPServer(t)
	c, cr, _, sr, _, _ := newTestPlayerCache(t)
	c.redisClient = redisClient
	c.warmLoader = NewWarmInventoryLoader(redisClient, c.itemRepo, c.logger)
	c.coldLoader = NewColdLoader(redisClient, c.questRepo, sr, c.petRepo, c.logger)

	cr.characters[1] = &character.Character{ID: 1, Name: "T"}
	r := &copySkillRepo{
		mockSkillRepo: sr,
		rows: map[int64]skill.CharacterSkill{
			7: {ID: 7, CharacterID: 1, SkillID: 2248, Level: 4},
		},
	}
	c.skillRepo = r
	c.coldLoader.skillRepo = r
	if _, err := c.LoadPlayer(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	return srv, c, r, NewCachedSkillRepository(c, r)
}

func TestFIX118_EvictRedisDeleteFailurePreventsStaleSkillRegression(t *testing.T) {
	srv, c, r, repo := setupFIX118RedisEvictCache(t)
	ctx := context.Background()
	redisKey := fmt.Sprintf("%s%d", redisKeyPrefix, 1)
	if !srv.hasKey(redisKey) {
		t.Fatal("expected LoadPlayer to populate fake Redis blob with Lv4")
	}

	upgradeFIX118Skill(t, repo, 2249, 5)
	srv.failDel.Store(true)

	_ = c.SaveAndEvict(ctx, 1)

	r.mu.Lock()
	dbLvl := r.rows[7].Level
	r.mu.Unlock()
	if dbLvl != 5 {
		t.Fatalf("expected DB level 5 after SaveAndEvict, got %d", dbLvl)
	}

	if _, err := c.LoadPlayer(ctx, 1); err != nil {
		t.Fatalf("LoadPlayer after failed redis DEL: %v", err)
	}
	skills, err := repo.FindByCharacterID(ctx, 1)
	if err != nil || len(skills) == 0 {
		t.Fatalf("FindByCharacterID failed: skills=%v err=%v", skills, err)
	}
	if skills[0].Level != 5 {
		t.Fatalf("skill regressed to Lv%d from stale Redis blob after DEL failure, want Lv5", skills[0].Level)
	}
}

func TestFIX118_PendingEvictRetriesRedisDeleteOnSaveAllDirty(t *testing.T) {
	srv, c, _, repo := setupFIX118RedisEvictCache(t)
	ctx := context.Background()
	redisKey := fmt.Sprintf("%s%d", redisKeyPrefix, 1)

	upgradeFIX118Skill(t, repo, 2249, 5)
	srv.failDel.Store(true)

	if err := c.SaveAndEvict(ctx, 1); err == nil {
		t.Fatal("expected SaveAndEvict to return error when Redis DEL fails")
	}
	if !c.HasPlayer(1) {
		t.Fatal("expected session kept in activeSessions after Redis DEL failure")
	}

	if _, err := c.SaveAllDirty(ctx); err != nil {
		t.Fatalf("SaveAllDirty err = %v", err)
	}
	if !c.HasPlayer(1) {
		t.Fatal("expected session still kept in activeSessions while Redis DEL keeps failing")
	}

	srv.failDel.Store(false)
	if _, err := c.SaveAllDirty(ctx); err != nil {
		t.Fatalf("SaveAllDirty retry err = %v", err)
	}
	if c.HasPlayer(1) {
		t.Fatal("expected session evicted once Redis DEL succeeds")
	}
	if srv.hasKey(redisKey) {
		t.Fatal("expected stale Redis blob deleted once retry succeeds")
	}

	if _, err := c.LoadPlayer(ctx, 1); err != nil {
		t.Fatalf("LoadPlayer after successful eviction: %v", err)
	}
	skills, err := repo.FindByCharacterID(ctx, 1)
	if err != nil || len(skills) == 0 || skills[0].Level != 5 {
		t.Fatalf("expected Lv5 from DB after relog, got %+v err=%v", skills, err)
	}
}
