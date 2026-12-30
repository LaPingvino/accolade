// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestLLMSuggestModel(t *testing.T) {
	for _, c := range []struct {
		ram  float64
		want string
	}{
		{0, "qwen2.5-1.5b-instruct"}, // unknown: the safe middle
		{2, "qwen2.5-0.5b-instruct"},
		{3.9, "qwen2.5-1.5b-instruct"}, // 2 GB of 3.9: room to write
		{4, "qwen2.5-1.5b-instruct"},
		{7.9, "qwen3-4b"},
		{8, "qwen3-4b"}, // not the 7B: 6 of 8 GB leaves too little
		{15.9, "gemma-4-12b-it"}, // Gemma 4 12B: Apache-2.0, broad, 9 of 16 GB
		{16, "gemma-4-12b-it"},
		{32, "gemma-4-12b-it"}, // ahead of gpt-oss: half the download, room to write, no thinking pause
		{64, "gpt-oss-20b"},
	} {
		if got := llmSuggestModel(c.ram); got != c.want {
			t.Errorf("llmSuggestModel(%v) = %s, want %s", c.ram, got, c.want)
		}
		if _, ok := llmLocalModelByID(c.want); !ok {
			t.Errorf("suggested %s is not in the catalogue", c.want)
		}
	}
}

func TestLLMLocalCatalogueSanity(t *testing.T) {
	seen := map[string]bool{}
	for _, m := range llmLocalModels {
		if seen[m.ID] {
			t.Errorf("duplicate model ID %s", m.ID)
		}
		seen[m.ID] = true
		if !strings.HasPrefix(m.URL(), "https://huggingface.co/") {
			t.Errorf("%s: URL %s is not an https Hugging Face address", m.ID, m.URL())
		}
		if m.Licence == "" || m.Blurb == "" || m.Params == "" {
			t.Errorf("%s: licence, blurb and params must all be stated", m.ID)
		}
		if m.DownloadBytes <= 0 || m.RAMNeededGB <= 0 {
			t.Errorf("%s: size and memory must be stated", m.ID)
		}
		if filepath.Base(m.File) != m.File || !strings.HasSuffix(m.File, ".gguf") {
			t.Errorf("%s: file %q is not a plain .gguf name", m.ID, m.File)
		}
	}
	// the licence trap: Qwen2.5-3B is non-commercial and not offered
	if _, ok := llmLocalModelByID("qwen2.5-3b-instruct"); ok {
		t.Error("Qwen2.5-3B offered; its licence is non-commercial")
	}
}

func TestLLMParseMeminfo(t *testing.T) {
	if got := llmParseMeminfoGB("MemTotal:       16384000 kB\nMemFree: 1 kB\n"); got < 16 || got > 17 {
		t.Errorf("meminfo parse = %v GB, want about 16.8", got)
	}
	if got := llmParseMeminfoGB("nothing here"); got != 0 {
		t.Errorf("meminfo without MemTotal = %v, want 0", got)
	}
}

// llmLocalTestDir points the config folder at a temp dir.
func llmLocalTestDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	old := llmLocalConfigDir
	llmLocalConfigDir = func() string { return dir }
	t.Cleanup(func() { llmLocalConfigDir = old })
	return dir
}

func TestLLMDownloadModelVerified(t *testing.T) {
	llmLocalTestDir(t)
	content := []byte("fake gguf weights")
	sum := sha256.Sum256(content)
	sha := hex.EncodeToString(sum[:])
	mux := http.NewServeMux()
	mux.HandleFunc("/api/models/Qwen/Qwen2.5-0.5B-Instruct-GGUF/tree/main", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]map[string]any{
			{"path": "README.md"},
			{"path": "qwen2.5-0.5b-instruct-q4_k_m.gguf", "lfs": map[string]any{"oid": sha}},
		})
	})
	mux.HandleFunc("/model.gguf", func(w http.ResponseWriter, r *http.Request) { w.Write(content) })
	srv := httptest.NewServer(mux)
	defer srv.Close()

	oldHF, oldURL := llmLocalHFAPIBase, llmLocalModelURL
	llmLocalHFAPIBase = srv.URL
	llmLocalModelURL = func(llmLocalModel) string { return srv.URL + "/model.gguf" }
	t.Cleanup(func() { llmLocalHFAPIBase, llmLocalModelURL = oldHF, oldURL })

	m, _ := llmLocalModelByID("qwen2.5-0.5b-instruct")
	var lastDone, lastTotal int64
	verified, hashErr, err := llmDownloadModel(context.Background(), m, func(done, total int64) {
		lastDone, lastTotal = done, total
	})
	if err != nil || hashErr != nil || !verified {
		t.Fatalf("download: verified=%v hashErr=%v err=%v", verified, hashErr, err)
	}
	if lastDone != int64(len(content)) || lastTotal != int64(len(content)) {
		t.Errorf("progress ended at %d/%d, want %d", lastDone, lastTotal, len(content))
	}
	if !llmLocalInstalled(m) {
		t.Error("model not installed after download")
	}
	if _, err := os.Stat(llmLocalModelPath(m) + ".part"); !os.IsNotExist(err) {
		t.Error(".part file left behind")
	}
	if err := llmLocalDeleteModel(m); err != nil || llmLocalInstalled(m) {
		t.Errorf("delete: err=%v installed=%v", err, llmLocalInstalled(m))
	}
}

func TestLLMDownloadHashMismatchKeepsNothing(t *testing.T) {
	dir := llmLocalTestDir(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not what was promised"))
	}))
	defer srv.Close()
	dest := filepath.Join(dir, "x.gguf")
	verified, err := llmDownloadFile(context.Background(), srv.URL, dest, strings.Repeat("0", 64), nil)
	if err == nil || verified {
		t.Fatalf("mismatch: verified=%v err=%v, want an error", verified, err)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Error("mismatched file was kept")
	}
	if _, err := os.Stat(dest + ".part"); !os.IsNotExist(err) {
		t.Error(".part of mismatched file was kept")
	}
}

func TestLLMDownloadNoHashIsHonestlyUnverified(t *testing.T) {
	llmLocalTestDir(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r) // no hash to be had
			return
		}
		w.Write([]byte("weights"))
	}))
	defer srv.Close()
	oldHF, oldURL := llmLocalHFAPIBase, llmLocalModelURL
	llmLocalHFAPIBase = srv.URL
	llmLocalModelURL = func(llmLocalModel) string { return srv.URL + "/m.gguf" }
	t.Cleanup(func() { llmLocalHFAPIBase, llmLocalModelURL = oldHF, oldURL })

	m, _ := llmLocalModelByID("qwen2.5-0.5b-instruct")
	verified, hashErr, err := llmDownloadModel(context.Background(), m, nil)
	if err != nil || verified || hashErr == nil {
		t.Fatalf("unverified download: verified=%v hashErr=%v err=%v", verified, hashErr, err)
	}
	if !llmLocalInstalled(m) {
		t.Error("model should still be installed, just unchecked")
	}
}

func TestLLMDownloadCancel(t *testing.T) {
	dir := llmLocalTestDir(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(50 * time.Millisecond); cancel() }()
	dest := filepath.Join(dir, "x.gguf")
	if _, err := llmDownloadFile(ctx, srv.URL, dest, "", nil); err == nil {
		t.Fatal("cancelled download reported success")
	}
	if _, err := os.Stat(dest + ".part"); !os.IsNotExist(err) {
		t.Error(".part left after cancel")
	}
}

func llmTarGz(t *testing.T, entries map[string]string, links map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, body := range entries {
		tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(body)), Typeflag: tar.TypeReg})
		tw.Write([]byte(body))
	}
	for name, target := range links {
		tw.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeSymlink, Linkname: target})
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

func TestLLMExtractTraversalGuard(t *testing.T) {
	dir := t.TempDir()
	for name, archive := range map[string][]byte{
		"escape.tar.gz": llmTarGz(t, map[string]string{"../evil": "x"}, nil),
		"abs.tar.gz":    llmTarGz(t, map[string]string{"/tmp/evil": "x"}, nil),
		"link.tar.gz":   llmTarGz(t, nil, map[string]string{"lib.so": "../../etc/passwd"}),
		"nested.tar.gz": llmTarGz(t, map[string]string{"a/../../evil": "x"}, nil),
	} {
		path := filepath.Join(dir, name)
		os.WriteFile(path, archive, 0o644)
		if err := llmExtractArchive(path, filepath.Join(dir, "out")); err == nil {
			t.Errorf("%s: extraction escaped or was allowed", name)
		}
	}
	// zip escape
	var zbuf bytes.Buffer
	zw := zip.NewWriter(&zbuf)
	w, _ := zw.Create("../evil")
	w.Write([]byte("x"))
	zw.Close()
	zpath := filepath.Join(dir, "escape.zip")
	os.WriteFile(zpath, zbuf.Bytes(), 0o644)
	if err := llmExtractArchive(zpath, filepath.Join(dir, "out")); err == nil {
		t.Error("zip extraction escaped or was allowed")
	}
	if _, err := os.Stat(filepath.Join(dir, "evil")); !os.IsNotExist(err) {
		t.Error("an evil file landed outside the destination")
	}
	// and a good archive, internal link included, extracts
	good := filepath.Join(dir, "good.tar.gz")
	os.WriteFile(good, llmTarGz(t,
		map[string]string{"build/bin/llama-server": "#!/bin/sh\n", "build/bin/libllama.so.0": "lib"},
		map[string]string{"build/bin/libllama.so": "libllama.so.0"}), 0o644)
	out := filepath.Join(dir, "good-out")
	if err := llmExtractArchive(good, out); err != nil {
		t.Fatalf("good archive: %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "build/bin/llama-server")); err != nil {
		t.Errorf("llama-server not extracted: %v", err)
	}
}

func TestLLMEnsureLlamaServerDownloads(t *testing.T) {
	if llmLlamaAssetPattern() == "" {
		t.Skip("no llama.cpp asset pattern for this machine")
	}
	llmLocalTestDir(t)
	ext := ".tar.gz"
	if runtime.GOOS == "windows" {
		ext = ".zip"
	}
	assetName := "llama-b9999-bin-" + llmLlamaAssetPattern() + ext
	var archive []byte
	if ext == ".zip" {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		w, _ := zw.Create(llmLlamaExeName())
		w.Write([]byte("MZ fake"))
		zw.Close()
		archive = buf.Bytes()
	} else {
		archive = llmTarGz(t, map[string]string{"build/bin/" + llmLlamaExeName(): "#!/bin/sh\n"}, nil)
	}
	sum := sha256.Sum256(archive)
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("/repos/ggml-org/llama.cpp/releases", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]map[string]any{{
			"tag_name": "b9999",
			"assets": []map[string]any{
				{"name": "llama-b9999-bin-something-else.tar.gz", "browser_download_url": srv.URL + "/no"},
				{"name": assetName, "browser_download_url": srv.URL + "/asset",
					"digest": "sha256:" + hex.EncodeToString(sum[:])},
			},
		}})
	})
	mux.HandleFunc("/asset", func(w http.ResponseWriter, r *http.Request) { w.Write(archive) })
	srv = httptest.NewServer(mux)
	defer srv.Close()

	oldGH, oldLook := llmLocalGitHubAPIBase, llmLocalLookPath
	llmLocalGitHubAPIBase = srv.URL
	llmLocalLookPath = func(string) (string, error) { return "", exec.ErrNotFound }
	t.Cleanup(func() { llmLocalGitHubAPIBase, llmLocalLookPath = oldGH, oldLook })

	path, verified, downloaded, err := llmEnsureLlamaServer(context.Background(), nil)
	if err != nil || !verified || !downloaded {
		t.Fatalf("ensure: path=%s verified=%v downloaded=%v err=%v", path, verified, downloaded, err)
	}
	if filepath.Base(path) != llmLlamaExeName() {
		t.Errorf("server path %s", path)
	}
	if runtime.GOOS != "windows" {
		if fi, err := os.Stat(path); err != nil || fi.Mode()&0o100 == 0 {
			t.Errorf("llama-server not executable: %v %v", fi, err)
		}
	}
	// second time: the downloaded one is reused, nothing fetched
	if _, _, downloaded, err := llmEnsureLlamaServer(context.Background(), nil); err != nil || downloaded {
		t.Errorf("reuse: downloaded=%v err=%v", downloaded, err)
	}
	// and a PATH install wins over the downloaded one
	llmLocalLookPath = func(string) (string, error) { return "/usr/bin/llama-server", nil }
	if p, _, _, err := llmEnsureLlamaServer(context.Background(), nil); err != nil || p != "/usr/bin/llama-server" {
		t.Errorf("PATH preference: %s %v", p, err)
	}
}

func TestLLMFreePort(t *testing.T) {
	port, err := llmFreePort()
	if err != nil || port <= 0 || port > 65535 {
		t.Fatalf("free port %d, %v", port, err)
	}
}

// TestLLMLocalFakeServerHelper is the fake llama-server: run as
// a subprocess by TestLLMLocalServerLifecycle, it serves /health
// on the --port it was given, like the real one once loaded.
func TestLLMLocalFakeServerHelper(t *testing.T) {
	if os.Getenv("LLM_LOCAL_FAKE_SERVER") != "1" {
		t.Skip("helper process only")
	}
	port := ""
	args := os.Args
	for i, a := range args {
		if a == "--port" && i+1 < len(args) {
			port = args[i+1]
		}
	}
	if port == "" {
		fmt.Fprintln(os.Stderr, "no --port given")
		os.Exit(2)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":[]}`))
	})
	if err := http.ListenAndServe("127.0.0.1:"+port, mux); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func TestLLMLocalServerLifecycle(t *testing.T) {
	llmLocalTestDir(t)
	m, _ := llmLocalModelByID("qwen2.5-0.5b-instruct")
	os.MkdirAll(filepath.Dir(llmLocalModelPath(m)), 0o755)
	os.WriteFile(llmLocalModelPath(m), []byte("weights"), 0o644)

	oldCmd, oldPoll := llmLocalCommand, llmLocalHealthPoll
	llmLocalHealthPoll = 10 * time.Millisecond
	llmLocalCommand = func(name string, args ...string) *exec.Cmd {
		cmd := exec.Command(os.Args[0], append([]string{"-test.run=TestLLMLocalFakeServerHelper", "--"}, args...)...)
		cmd.Env = append(os.Environ(), "LLM_LOCAL_FAKE_SERVER=1")
		return cmd
	}
	t.Cleanup(func() { llmLocalCommand, llmLocalHealthPoll = oldCmd, oldPoll })

	srv := &llmLocalServer{}
	if running, _, _ := srv.Status(); running {
		t.Fatal("fresh server reports running")
	}
	if err := srv.Start(context.Background(), "llama-server", m); err != nil {
		t.Fatalf("start: %v", err)
	}
	running, id, base := srv.Status()
	if !running || id != m.ID || !strings.HasPrefix(base, "http://127.0.0.1:") || !strings.HasSuffix(base, "/v1") {
		t.Fatalf("status: %v %s %s", running, id, base)
	}
	if port, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(base, "http://127.0.0.1:"), "/v1")); err != nil || port <= 0 {
		t.Errorf("base URL port: %s", base)
	}
	// starting the same model again is a no-op, same address
	if err := srv.Start(context.Background(), "llama-server", m); err != nil || srv.BaseURL() != base {
		t.Errorf("restart same model: %v, base %s -> %s", err, base, srv.BaseURL())
	}
	srv.Stop()
	if running, _, base := srv.Status(); running || base != "" {
		t.Errorf("after stop: running=%v base=%s", running, base)
	}
	srv.Stop() // twice is fine
}

func TestLLMLocalServerDiesAtOnce(t *testing.T) {
	llmLocalTestDir(t)
	m, _ := llmLocalModelByID("qwen2.5-0.5b-instruct")
	oldCmd := llmLocalCommand
	llmLocalCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command(os.Args[0], "-test.run=TestLLMNoSuchTest") // exits 0 at once, serves nothing
	}
	t.Cleanup(func() { llmLocalCommand = oldCmd })
	srv := &llmLocalServer{}
	if err := srv.Start(context.Background(), "llama-server", m); err == nil {
		t.Fatal("a server that exits at once reported ready")
	}
	if running, _, _ := srv.Status(); running {
		t.Error("failed server left marked running")
	}
}

// Agy review regressions (2026-12-29).
func TestLLMTagNumberSort(t *testing.T) {
	if llmTagNumber("b13805") <= llmTagNumber("b9999") {
		t.Error("tags must sort numerically, not lexically")
	}
	if llmTagNumber("v1.2.0") != 0 {
		t.Error("non-b tag should be 0")
	}
}

func TestLLMLlamaAssetSkipsPartialAndLatest(t *testing.T) {
	digest := strings.Repeat("a", 64)
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/ggml-org/llama.cpp/releases", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("per_page") != "10" {
			t.Errorf("per_page = %q", r.URL.Query().Get("per_page"))
		}
		pat := llmLlamaAssetPattern()
		ext := ".tar.gz"
		if runtime.GOOS == "windows" {
			ext = ".zip"
		}
		json.NewEncoder(w).Encode([]map[string]any{
			{"tag_name": "v1.2.0", "assets": []any{}},
			{"tag_name": "b9999", "assets": []map[string]any{{"name": "llama-b9999-bin-other" + ext, "browser_download_url": "x"}}},
			{"tag_name": "b13805", "assets": []map[string]any{{"name": "llama-b13805-bin-" + pat + ext, "browser_download_url": "https://example.invalid/a", "digest": "sha256:" + digest}}},
		})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	old := llmLocalGitHubAPIBase
	llmLocalGitHubAPIBase = srv.URL
	defer func() { llmLocalGitHubAPIBase = old }()
	if llmLlamaAssetPattern() == "" {
		t.Skip("no asset for this platform")
	}
	tag, url, _, dig, err := llmLlamaLatestAsset(context.Background())
	if err != nil || tag != "b13805" || url == "" || dig != digest {
		t.Errorf("asset = %s %s %s %v", tag, url, dig, err)
	}
}

func TestLLMSplitModelShards(t *testing.T) {
	m, ok := llmLocalModelByID("qwen2.5-7b-instruct")
	if !ok || len(m.files()) != 2 || m.File != m.files()[0] {
		t.Fatalf("7B shards = %v", m.files())
	}
	for _, f := range m.files() {
		if !strings.Contains(f, "-of-00002.gguf") {
			t.Errorf("shard %q", f)
		}
	}
	llmLocalTestDir(t)
	if llmLocalInstalled(m) {
		t.Error("installed with no shards")
	}
	dir := filepath.Join(llmLocalDir(), "models")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, m.files()[0]), []byte("x"), 0o644)
	if llmLocalInstalled(m) {
		t.Error("installed with one shard")
	}
	os.WriteFile(filepath.Join(dir, m.files()[1]), []byte("y"), 0o644)
	if !llmLocalInstalled(m) {
		t.Error("not installed with both shards")
	}
	if err := llmLocalDeleteModel(m); err != nil || llmLocalInstalled(m) {
		t.Errorf("delete shards: %v", err)
	}
}

func TestLLMServerCrashClearsStatus(t *testing.T) {
	llmLocalTestDir(t)
	m, _ := llmLocalModelByID("qwen2.5-0.5b-instruct")
	os.MkdirAll(filepath.Dir(llmLocalModelPath(m)), 0o755)
	os.WriteFile(llmLocalModelPath(m), []byte("weights"), 0o644)
	oldCmd, oldPoll := llmLocalCommand, llmLocalHealthPoll
	llmLocalHealthPoll = 10 * time.Millisecond
	llmLocalCommand = func(name string, args ...string) *exec.Cmd {
		cmd := exec.Command(os.Args[0], append([]string{"-test.run=TestLLMLocalFakeServerHelper", "--"}, args...)...)
		cmd.Env = append(os.Environ(), "LLM_LOCAL_FAKE_SERVER=1")
		return cmd
	}
	t.Cleanup(func() { llmLocalCommand, llmLocalHealthPoll = oldCmd, oldPoll })
	srv := &llmLocalServer{}
	if err := srv.Start(context.Background(), "llama-server", m); err != nil {
		t.Fatalf("start: %v", err)
	}
	srv.mu.Lock()
	proc := srv.cmd.Process
	srv.mu.Unlock()
	proc.Kill() // crash: not Stop
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if running, _, _ := srv.Status(); !running {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Error("crashed server still reports running")
}
