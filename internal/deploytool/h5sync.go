// Fetches the H5 pictures a server lacks onto its own disk, so players load them from that server only.
//
// Sources are tried in order for every file, and each file is checked against the list before it replaces anything.
// A source that fails h5SourceFailLimit times in a row is dropped. A stopped run continues where it left off.
package deploytool

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	DefaultH5AssetsSource = "https://baobeo.io.vn,http://baobeo.loginto.me:8080"
	h5SourceFailLimit     = 10
	h5Attempts            = 3
	h5MaxRetryAfter       = time.Minute
)

type H5SyncOptions struct {
	Root          string
	Map           *H5Map
	Sources       []string
	Workers       int
	RatePerSecond int
	RetryDelay    time.Duration
	Client        *http.Client
	Logf          func(string, ...any)
}

type H5SyncResult struct {
	Total      int
	Downloaded int
	Failed     int
	Bytes      int64
}

type h5Source struct {
	base  string
	mu    sync.Mutex
	fails int
	last  error
}

type h5LocalError struct{ err error }

func (e h5LocalError) Error() string { return e.err.Error() }
func (e h5LocalError) Unwrap() error { return e.err }

type h5RetryError struct {
	err   error
	after time.Duration
}

func (e h5RetryError) Error() string { return e.err.Error() }

func (s *h5Source) dead() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.fails >= h5SourceFailLimit
}

func (s *h5Source) note(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err == nil {
		s.fails = 0
		return
	}
	s.fails++
	s.last = err
}

// H5Sources picks the source list: the flag, then H5_ASSETS_SOURCE in docker/.env, then the picture hosting with the main server behind it.
func H5Sources(flagValue string, env map[string]string) ([]string, error) {
	raw := DefaultH5AssetsSource
	for _, v := range []string{flagValue, env["H5_ASSETS_SOURCE"]} {
		if strings.TrimSpace(v) != "" {
			raw = v
			break
		}
	}
	var out []string
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimRight(strings.TrimSpace(part), "/")
		if part == "" {
			continue
		}
		u, err := url.Parse(part)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return nil, fmt.Errorf("nguon hinh H5 khong hop le: %q (can dang http://ten-mien)", part)
		}
		out = append(out, part)
	}
	if len(out) == 0 {
		return nil, errors.New("chua khai bao nguon hinh H5")
	}
	return out, nil
}

func newH5Client() *http.Client {
	return &http.Client{
		Timeout: 3 * time.Minute,
		Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			DialContext:           (&net.Dialer{Timeout: 8 * time.Second}).DialContext,
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 20 * time.Second,
			MaxIdleConnsPerHost:   16,
		},
	}
}

func FetchH5Map(ctx context.Context, client *http.Client, source string) (*H5Map, error) {
	if client == nil {
		client = newH5Client()
	}
	body, err := openH5(ctx, client, source, H5MapName)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	raw, err := io.ReadAll(io.LimitReader(body, 64*1024*1024))
	if err != nil {
		return nil, err
	}
	return ParseH5Map(raw)
}

func SyncH5Assets(ctx context.Context, o H5SyncOptions) (H5SyncResult, error) {
	if o.Client == nil {
		o.Client = newH5Client()
	}
	if o.Workers <= 0 {
		o.Workers = 6
	}
	if o.RatePerSecond <= 0 {
		o.RatePerSecond = 10
	}
	if o.RetryDelay <= 0 {
		o.RetryDelay = 2 * time.Second
	}
	if o.Logf == nil {
		o.Logf = func(string, ...any) {}
	}
	res := H5SyncResult{Total: len(o.Map.Files)}
	missing, err := MissingH5Files(o.Root, o.Map)
	if err != nil {
		return res, err
	}
	if len(missing) == 0 {
		return res, markH5Synced(o.Root, o.Map)
	}
	totalBytes := sumH5Bytes(missing)
	o.Logf("Can tai %d/%d file, %.1f MB, toi da %d file/giay.", len(missing), res.Total, mb(totalBytes), o.RatePerSecond)

	sources := make([]*h5Source, 0, len(o.Sources))
	for _, s := range o.Sources {
		sources = append(sources, &h5Source{base: s})
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	tick := time.NewTicker(time.Second / time.Duration(o.RatePerSecond))
	defer tick.Stop()

	jobs := make(chan H5File)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for range o.Workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for f := range jobs {
				err := fetchH5File(ctx, o, sources, tick.C, f)
				var local h5LocalError
				if errors.As(err, &local) {
					cancel(fmt.Errorf("khong ghi duoc %s: %w", f.Path, err))
				}
				mu.Lock()
				if err == nil {
					res.Downloaded++
					res.Bytes += f.Size
				} else {
					res.Failed++
				}
				mu.Unlock()
			}
		}()
	}

	stopLog := make(chan struct{})
	var logDone sync.WaitGroup
	logDone.Add(1)
	go func() {
		defer logDone.Done()
		t := time.NewTicker(10 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-stopLog:
				return
			case <-t.C:
				mu.Lock()
				o.Logf("%d/%d file, %.1f/%.1f MB, loi %d", res.Downloaded, len(missing), mb(res.Bytes), mb(totalBytes), res.Failed)
				mu.Unlock()
			}
		}
	}()

feed:
	for _, f := range missing {
		if allH5Dead(sources) {
			break
		}
		select {
		case jobs <- f:
		case <-ctx.Done():
			break feed
		}
	}
	close(jobs)
	wg.Wait()
	close(stopLog)
	logDone.Wait()

	if ctx.Err() != nil {
		return res, context.Cause(ctx)
	}
	if left := len(missing) - res.Downloaded; left > 0 {
		return res, fmt.Errorf("con thieu %d/%d hinh H5; %s", left, res.Total, describeH5Sources(sources))
	}
	return res, markH5Synced(o.Root, o.Map)
}

func fetchH5File(ctx context.Context, o H5SyncOptions, sources []*h5Source, tick <-chan time.Time, f H5File) error {
	err := errors.New("khong con nguon nao dung duoc")
	for _, src := range sources {
		for attempt := range h5Attempts {
			if src.dead() {
				break
			}
			select {
			case <-tick:
			case <-ctx.Done():
				return ctx.Err()
			}
			err = downloadH5File(ctx, o, src.base, f)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			var local h5LocalError
			if errors.As(err, &local) {
				return err
			}
			src.note(err)
			if err == nil {
				return nil
			}
			var retry h5RetryError
			if !errors.As(err, &retry) || attempt == h5Attempts-1 {
				break
			}
			wait := max(retry.after, o.RetryDelay<<attempt)
			select {
			case <-time.After(wait):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
	return err
}

func openH5(ctx context.Context, client *http.Client, source, rel string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source+"/assets/"+rel, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "bb-assets/1")
	resp, err := client.Do(req)
	if err != nil {
		return nil, h5RetryError{err: err}
	}
	if resp.StatusCode == http.StatusOK {
		return resp.Body, nil
	}
	resp.Body.Close()
	err = fmt.Errorf("%s/assets/%s tra ve HTTP %d", source, rel, resp.StatusCode)
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		secs, _ := strconv.Atoi(resp.Header.Get("Retry-After"))
		return nil, h5RetryError{err: err, after: min(time.Duration(max(secs, 0))*time.Second, h5MaxRetryAfter)}
	}
	return nil, err
}

func downloadH5File(ctx context.Context, o H5SyncOptions, source string, f H5File) error {
	body, err := openH5(ctx, o.Client, source, f.Path)
	if err != nil {
		return err
	}
	defer body.Close()

	dst := filepath.Join(o.Root, filepath.FromSlash(H5AssetsDir), filepath.FromSlash(f.Path))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return h5LocalError{err}
	}
	tmp := dst + ".part"
	out, err := os.Create(tmp)
	if err != nil {
		return h5LocalError{err}
	}
	sum := md5.New()
	w := &h5DiskWriter{f: out}
	n, copyErr := io.Copy(io.MultiWriter(w, sum), io.LimitReader(body, f.Size+1))
	closeErr := out.Close()
	defer os.Remove(tmp)
	if w.err != nil {
		return h5LocalError{w.err}
	}
	if copyErr != nil {
		return h5RetryError{err: copyErr}
	}
	if closeErr != nil {
		return h5LocalError{closeErr}
	}
	if n != f.Size || hex.EncodeToString(sum.Sum(nil))[:h5HashHexLength] != f.Hash {
		return fmt.Errorf("%s/assets/%s khac voi danh sach", source, f.Path)
	}
	if err := os.Rename(tmp, dst); err != nil {
		return h5LocalError{err}
	}
	return nil
}

type h5DiskWriter struct {
	f   *os.File
	err error
}

func (w *h5DiskWriter) Write(p []byte) (int, error) {
	n, err := w.f.Write(p)
	if err != nil {
		w.err = err
	}
	return n, err
}

func allH5Dead(sources []*h5Source) bool {
	for _, s := range sources {
		if !s.dead() {
			return false
		}
	}
	return true
}

func describeH5Sources(sources []*h5Source) string {
	var parts []string
	for _, s := range sources {
		s.mu.Lock()
		if s.last != nil {
			parts = append(parts, fmt.Sprintf("nguon %s loi gan nhat: %v", s.base, s.last))
		}
		s.mu.Unlock()
	}
	return strings.Join(parts, "; ")
}

func mb(n int64) float64 { return float64(n) / (1024 * 1024) }

// UpdateH5Assets is the bb-update and bb-install step. The web port of this machine is the last source: before the
// edge is replaced, an older one may still hand out pictures that this server does not have on disk.
func UpdateH5Assets(ctx context.Context, root string, env map[string]string, flagSource string, logf func(string, ...any)) (H5SyncResult, error) {
	list, err := LoadH5Map(root)
	if err != nil {
		return H5SyncResult{}, err
	}
	sources, err := H5Sources(flagSource, env)
	if err != nil {
		return H5SyncResult{}, err
	}
	if port := strings.TrimSpace(env["WEB_HTTP_PORT"]); port != "" {
		sources = append(sources, "http://127.0.0.1:"+port)
	}
	return SyncH5Assets(ctx, H5SyncOptions{Root: root, Map: list, Sources: sources, Logf: logf})
}
