// Deep sync tool for downloading Vietnamese XML data tables, help.xml, and auditing online assets from mcgame.beyonderluu.com.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	baseDataURL    = "https://mcgame.beyonderluu.com/data/"
	baseProfileURL = "https://mcgame.beyonderluu.com/s/sv/profile/"
	baseRootURL    = "https://mcgame.beyonderluu.com/"
)

type indexDoc struct {
	Version string `xml:"version,attr"`
	Built   string `xml:"built,attr"`
	Tables  []struct {
		ID    string `xml:"id,attr"`
		Name  string `xml:"name,attr"`
		Rows  string `xml:"rows,attr"`
		Bytes string `xml:"bytes,attr"`
		V     string `xml:"v,attr"`
	} `xml:"t"`
}

func fetchBytes(client *http.Client, url string) ([]byte, int, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("User-Agent", "MCG-DeepSync/2.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, resp.StatusCode, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	return raw, resp.StatusCode, nil
}

func headStatus(client *http.Client, url string) int {
	req, err := http.NewRequest("HEAD", url, nil)
	if err != nil {
		return 0
	}
	req.Header.Set("User-Agent", "MCG-DeepSync/2.0")
	resp, err := client.Do(req)
	if err != nil {
		return 0
	}
	resp.Body.Close()
	return resp.StatusCode
}

func sha256Short(data []byte) string {
	sum := sha256.Sum256(data)
	return strings.ToUpper(hex.EncodeToString(sum[:]))[:12]
}

func fileSHA256Short(path string) (string, int64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", 0, err
	}
	return sha256Short(data), int64(len(data)), nil
}

func validateXMLWellFormed(data []byte) error {
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		_, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func extractSampleCodes(xmlPath string, attrs []string, limit int) []string {
	data, err := os.ReadFile(xmlPath)
	if err != nil {
		return nil
	}
	attrSet := make(map[string]bool, len(attrs))
	for _, a := range attrs {
		attrSet[a] = true
	}
	seen := make(map[string]bool)
	var out []string
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		se, ok := tok.(xml.StartElement)
		if !ok || se.Name.Local != "r" {
			continue
		}
		for _, a := range se.Attr {
			if !attrSet[a.Name.Local] {
				continue
			}
			v := strings.TrimSpace(a.Value)
			if v == "" || v == "0" || seen[v] {
				continue
			}
			seen[v] = true
			out = append(out, v)
			if len(out) >= limit {
				return out
			}
		}
	}
	return out
}

func syncHelpXML(client *http.Client, frontendDir string) {
	dest := filepath.Join(frontendDir, "s", "sv", "profile", "help.xml")
	raw, code, err := fetchBytes(client, baseProfileURL+"help.xml")
	if err != nil {
		fmt.Printf("help.xml sync skipped: %v (HTTP %d)\n", err, code)
		return
	}
	if !utf8.Valid(raw) || !bytes.Contains(raw, []byte("Bối cảnh trò chơi")) {
		fmt.Println("help.xml sync skipped: remote content failed Vietnamese UTF-8 validation")
		return
	}
	if err := validateXMLWellFormed(raw); err != nil {
		fmt.Printf("help.xml sync skipped: malformed XML: %v\n", err)
		return
	}
	remoteHash := sha256Short(raw)
	localHash, localSize, err := fileSHA256Short(dest)
	if err == nil && localHash == remoteHash {
		fmt.Printf("help.xml already up to date: %s (%d bytes)\n", localHash, localSize)
		return
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		fmt.Printf("help.xml mkdir failed: %v\n", err)
		return
	}
	if err := os.WriteFile(dest, raw, 0o644); err != nil {
		fmt.Printf("help.xml write failed: %v\n", err)
		return
	}
	fmt.Printf("help.xml synced: %s (%d B) -> %s (%d B)\n", localHash, localSize, remoteHash, len(raw))
}

func auditOnlineAssets(client *http.Client, outDir, frontendDir string) {
	fmt.Println("=== Asset & SWF Audit ===")
	if htmlBytes, _, err := fetchBytes(client, baseRootURL); err == nil {
		re := regexp.MustCompile(`https?://[^\s"'<>]+|/[a-zA-Z0-9_\-./]+\.(?:swf|xml|json)`)
		matches := re.FindAllString(string(htmlBytes), -1)
		seen := make(map[string]bool)
		var swfLinks []string
		for _, m := range matches {
			if strings.Contains(strings.ToLower(m), ".swf") && !seen[m] {
				seen[m] = true
				swfLinks = append(swfLinks, m)
			}
		}
		fmt.Printf("Homepage SWF links found: %d\n", len(swfLinks))
	}

	probePaths := []string{
		"s/sv/GameLoaders.swf",
		"s/sv/6a41a5ba5c0006ab4e0c1321a2b05027",
		"s/sv/profile/config.xml",
		"s/sv/profile/help.xml",
		"s/sv/profile/info.html",
	}
	codes := extractSampleCodes(filepath.Join(outDir, "class.xml"), []string{"resCodeMale", "iconCodeMale"}, 2)
	codes = append(codes, extractSampleCodes(filepath.Join(outDir, "item_template.xml"), []string{"iconCode", "resCode"}, 2)...)
	codes = append(codes, extractSampleCodes(filepath.Join(outDir, "map.xml"), []string{"resCode"}, 1)...)
	for _, c := range codes {
		probePaths = append(probePaths, "s/res/"+c+".swf")
	}

	for _, p := range probePaths {
		code := headStatus(client, baseRootURL+p)
		fmt.Printf("  PROBE %s -> HTTP %d\n", p, code)
	}

	svFiles := []string{
		"s/sv/GameLoaders.swf",
		"s/sv/6a41a5ba5c0006ab4e0c1321a2b05027",
		"s/sv/profile/config.xml",
		"s/sv/profile/help.xml",
		"s/sv/profile/info.html",
	}
	for _, rel := range svFiles {
		h, sz, err := fileSHA256Short(filepath.Join(frontendDir, filepath.FromSlash(rel)))
		if err != nil {
			fmt.Printf("  LOCAL %s -> ERR %v\n", rel, err)
			continue
		}
		fmt.Printf("  LOCAL %s -> SHA256=%s (%d B)\n", rel, h, sz)
	}
}

func main() {
	outDir := flag.String("out", "tmp_vi_xml", "Directory to save downloaded XML files")
	frontendDir := flag.String("frontend", "frontend", "Frontend directory path")
	syncHelp := flag.Bool("sync-help", true, "Sync help.xml from mcgame.beyonderluu.com")
	probeAssets := flag.Bool("probe-assets", true, "Audit online SWF/asset paths")
	flag.Parse()

	client := &http.Client{Timeout: 30 * time.Second}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir %s: %v\n", *outDir, err)
		os.Exit(1)
	}

	indexBytes, code, err := fetchBytes(client, baseDataURL+"index.xml")
	if err != nil {
		fmt.Fprintf(os.Stderr, "fetch index.xml failed (HTTP %d): %v\n", code, err)
		os.Exit(1)
	}
	indexPath := filepath.Join(*outDir, "index.xml")
	if err := os.WriteFile(indexPath, indexBytes, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write index.xml: %v\n", err)
		os.Exit(1)
	}

	var doc indexDoc
	if err := xml.Unmarshal(indexBytes, &doc); err != nil {
		fmt.Fprintf(os.Stderr, "parse index.xml: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("index.xml: version=%s built=%s tables=%d (%d bytes)\n", doc.Version, doc.Built, len(doc.Tables), len(indexBytes))

	var targets []string
	seen := make(map[string]bool, len(doc.Tables))
	for _, t := range doc.Tables {
		if t.Name == "" || seen[t.Name] {
			continue
		}
		seen[t.Name] = true
		targets = append(targets, t.Name+".xml")
	}
	sort.Strings(targets)

	var mu sync.Mutex
	okCount := 0
	var failed []string
	sem := make(chan struct{}, 8)
	var wg sync.WaitGroup
	for _, fname := range targets {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			raw, status, err := fetchBytes(client, baseDataURL+name)
			if err == nil {
				err = validateXMLWellFormed(raw)
			}
			if err == nil {
				err = os.WriteFile(filepath.Join(*outDir, name), raw, 0o644)
			}
			mu.Lock()
			if err == nil {
				okCount++
			} else {
				failed = append(failed, fmt.Sprintf("%s (HTTP %d: %v)", name, status, err))
			}
			mu.Unlock()
		}(fname)
	}
	wg.Wait()

	fmt.Printf("Data XMLs downloaded & validated: %d/%d\n", okCount, len(targets))
	if len(failed) > 0 {
		fmt.Fprintf(os.Stderr, "Failed tables: %v\n", failed)
		os.Exit(1)
	}

	if *syncHelp {
		syncHelpXML(client, *frontendDir)
	}
	if *probeAssets {
		auditOnlineAssets(client, *outDir, *frontendDir)
	}
}
