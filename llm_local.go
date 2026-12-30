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
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// A local model without a separate install, Ollama-style but
// Accolade's own: the writer picks a model from llmLocalModels,
// Accolade downloads it (only when asked, with progress, never
// silently) into llm/models in the configuration folder, fetches
// llama.cpp's llama-server the same way if none is on PATH, and
// runs it on 127.0.0.1 at a free port. It then speaks the same
// OpenAI-compatible shape as every other provider (llm.go), so
// ghost text and New from a Writing Prompt need no special case: the UI
// (llm_local_ui.go) writes provider "Accolade local", the server's
// address and the model into the settings, on the writer's click.
//
// Ghost completion does not need much power, so the catalogue is
// small models, Q4_K_M GGUF, multilingual first. Sizes are
// approximate (the progress bar uses the server's own length);
// RAMNeededGB is a working figure for the weights, a 4096-token
// context and the server, not a promise.
//
// Licence note, checked 2026-12-29/30 against Hugging Face:
// Qwen2.5 0.5B/1.5B/7B, Qwen3 4B, SmolLM2 and gpt-oss are
// Apache-2.0. Qwen2.5-3B is deliberately absent: it is under the
// Qwen Research License (non-commercial), unlike its siblings,
// so Accolade does not offer it. Gemma 3 is under the Gemma
// Terms of Use — not an open licence: use restrictions apply,
// and the card and list say so where it is offered; the ranking
// (llm_models.go) counts that against it, so a permissive model
// of like strength and language fit wins.
// File naming, verified against Hugging Face 2026-12-29:
// qwen2.5-<size>-instruct-q4_k_m.gguf in
// Qwen/Qwen2.5-<size>-Instruct-GGUF for 0.5B/1.5B; the 7B repo
// holds only split shards (-00001-of-00002, -00002-of-00002), so
// both are downloaded and llama-server is pointed at the first,
// which loads the rest. SmolLM2 as named below.
//
// The web version and Plan 9 cannot run a local server:
// llmLocalSupported is false there (llm_local_js.go,
// llm_local_other.go) and the UI points at a local server or the
// Ollama preset instead.

// llmLocalProvider is the provider name written to the settings
// when a local model is put in use. It wants a preset of its own
// in llmPresets (Local, no key, no fixed address — the port is
// picked per run); until then llm_ui.go lists an unknown provider
// as itself, which keeps it working.
const llmLocalProvider = "Accolade local"

// llmLocalModel is one downloadable model.
type llmLocalModel struct {
	ID            string // what the settings' model field holds
	Name          string
	Params        string   // "1.5B"
	Repo          string   // Hugging Face repo
	File          string   // first file in the repo, and on disk
	Files         []string // all files, when split into shards; nil is just File
	DownloadBytes int64    // approximate
	RAMNeededGB   float64
	Licence       string
	Capability    string  // viability class, known for the catalogue
	ParamsB       float64 // billions, for the ranking's strength term
	// Languages are the languages it is strongest in (BCP 47
	// primary tags), curated: the model cards' own language
	// metadata is sparse, so the online lookup (llm_models.go)
	// only adds to this, never replaces it
	Languages []string
	Downloads int64 // Hugging Face downloads, when the lookup knows
	Online    bool  // found by the lookup, not in the curated list
	Blurb     string
}

// URL is where the model file is downloaded from.
func (m llmLocalModel) URL() string { return m.fileURL(m.File) }

func (m llmLocalModel) fileURL(file string) string {
	return "https://huggingface.co/" + m.Repo + "/resolve/main/" + file
}

// files is every file the model needs on disk.
func (m llmLocalModel) files() []string {
	if len(m.Files) > 0 {
		return m.Files
	}
	return []string{m.File}
}

var llmLocalModels = []llmLocalModel{
	{
		ID: "qwen2.5-0.5b-instruct", Name: "Qwen2.5 0.5B Instruct", Params: "0.5B",
		Repo: "Qwen/Qwen2.5-0.5B-Instruct-GGUF", File: "qwen2.5-0.5b-instruct-q4_k_m.gguf",
		DownloadBytes: 491_000_000, RAMNeededGB: 1, Licence: "Apache-2.0", Capability: "instruct", ParamsB: 0.5, Languages: []string{"en", "zh", "es", "fr", "de", "it", "pt", "nl", "ru", "ja", "ko", "ar", "hi", "vi", "th", "id", "tr", "pl", "uk", "sv", "da", "no", "fi", "cs", "hu", "ro", "el", "he", "fa"},
		Blurb: TL("The smallest: fast on any machine, many languages, short suggestions. Good for ghost text on a modest laptop."),
	},
	{
		ID: "qwen2.5-1.5b-instruct", Name: "Qwen2.5 1.5B Instruct", Params: "1.5B",
		Repo: "Qwen/Qwen2.5-1.5B-Instruct-GGUF", File: "qwen2.5-1.5b-instruct-q4_k_m.gguf",
		DownloadBytes: 1_120_000_000, RAMNeededGB: 2, Licence: "Apache-2.0", Capability: "instruct", ParamsB: 1.5, Languages: []string{"en", "zh", "es", "fr", "de", "it", "pt", "nl", "ru", "ja", "ko", "ar", "hi", "vi", "th", "id", "tr", "pl", "uk", "sv", "da", "no", "fi", "cs", "hu", "ro", "el", "he", "fa"},
		Blurb: TL("A good default: many languages, noticeably steadier than the 0.5B, still light."),
	},
	{
		ID: "smollm2-1.7b-instruct", Name: "SmolLM2 1.7B Instruct", Params: "1.7B",
		Repo: "HuggingFaceTB/SmolLM2-1.7B-Instruct-GGUF", File: "smollm2-1.7b-instruct-q4_k_m.gguf",
		DownloadBytes: 1_055_609_536, RAMNeededGB: 2.5, Licence: "Apache-2.0", Capability: "instruct", ParamsB: 1.7, Languages: []string{"en", "fr", "es", "de", "it", "pt", "nl"},
		Blurb: TL("Hugging Face's small model: strong English, some other languages (Qwen is the broader multilingual)."),
	},
	{
		ID: "qwen2.5-7b-instruct", Name: "Qwen2.5 7B Instruct", Params: "7B",
		Repo: "Qwen/Qwen2.5-7B-Instruct-GGUF", File: "qwen2.5-7b-instruct-q4_k_m-00001-of-00002.gguf",
		Files:         []string{"qwen2.5-7b-instruct-q4_k_m-00001-of-00002.gguf", "qwen2.5-7b-instruct-q4_k_m-00002-of-00002.gguf"},
		DownloadBytes: 4_700_000_000, RAMNeededGB: 6, Licence: "Apache-2.0", Capability: "instruct", ParamsB: 7, Languages: []string{"en", "zh", "es", "fr", "de", "it", "pt", "nl", "ru", "ja", "ko", "ar", "hi", "vi", "th", "id", "tr", "pl", "uk", "sv", "da", "no", "fi", "cs", "hu", "ro", "el", "he", "fa"},
		Blurb: TL("Strong and broad in languages; wants a machine with memory to spare and is slower to answer."),
	},
	{
		ID: "qwen3-4b", Name: "Qwen3 4B", Params: "4B",
		Repo: "Qwen/Qwen3-4B-GGUF", File: "Qwen3-4B-Q4_K_M.gguf",
		DownloadBytes: 2_497_280_256, RAMNeededGB: 4, Licence: "Apache-2.0", Capability: "instruct", ParamsB: 4,
		Languages: []string{"en", "zh", "es", "fr", "de", "it", "pt", "nl", "ru", "ja", "ko", "ar", "hi", "vi", "th", "id", "tr", "pl", "uk", "sv", "da", "no", "fi", "cs", "hu", "ro", "el", "he", "fa", "bn", "ta", "ur"},
		Blurb:     TL("Qwen's newer small model: steadier than the 1.5B in many languages, still a modest download."),
	},
	{
		ID: "gemma-3-1b-it", Name: "Gemma 3 1B Instruct", Params: "1B",
		Repo: "google/gemma-3-1b-it-qat-q4_0-gguf", File: "gemma-3-1b-it-q4_0.gguf",
		DownloadBytes: 1_003_541_152, RAMNeededGB: 2, Licence: "Gemma Terms of Use", Capability: "instruct", ParamsB: 1,
		Languages: gemmaLanguages,
		Blurb:     TL("Google's small Gemma, trained for very many languages; its licence is Google's terms, not an open licence."),
	},
	{
		ID: "gemma-3-4b-it", Name: "Gemma 3 4B Instruct", Params: "4B",
		Repo: "google/gemma-3-4b-it-qat-q4_0-gguf", File: "gemma-3-4b-it-q4_0.gguf",
		DownloadBytes: 3_155_051_328, RAMNeededGB: 5, Licence: "Gemma Terms of Use", Capability: "instruct", ParamsB: 4,
		Languages: gemmaLanguages,
		Blurb:     TL("Gemma at a useful size, very broad in languages; its licence is Google's terms, not an open licence."),
	},
	{
		ID: "gemma-3-12b-it", Name: "Gemma 3 12B Instruct", Params: "12B",
		Repo: "google/gemma-3-12b-it-qat-q4_0-gguf", File: "gemma-3-12b-it-q4_0.gguf",
		DownloadBytes: 8_074_473_920, RAMNeededGB: 10, Licence: "Gemma Terms of Use", Capability: "instruct", ParamsB: 12,
		Languages: gemmaLanguages,
		Blurb:     TL("The big Gemma: strong writing in very many languages, for a machine with memory to spare; Google's terms, not an open licence."),
	},
	{
		ID: "gpt-oss-20b", Name: "gpt-oss 20B", Params: "20B",
		Repo: "ggml-org/gpt-oss-20b-GGUF", File: "gpt-oss-20b-MXFP4.gguf",
		DownloadBytes: 12_109_566_624, RAMNeededGB: 18, Licence: "Apache-2.0", Capability: "instruct", ParamsB: 20,
		Languages: []string{"en", "es", "fr", "de", "it", "pt", "nl", "eo", "zh", "ja", "ko", "ru", "ar", "hi", "pl", "uk", "sv", "da", "no", "fi", "cs", "hu", "ro", "el", "he", "tr", "id", "vi", "th", "fa", "ur", "bn"},
		Blurb:     TL("OpenAI's open model: the strongest here and broad in languages, but a 12 GB download for a machine with much memory; it thinks before answering, so ghost suggestions are slower."),
	},
}

// gemmaLanguages are Gemma 3's strongest languages, of the very
// many it was trained on (its card's list runs past a hundred).
var gemmaLanguages = []string{"en", "es", "fr", "de", "it", "pt", "nl", "eo", "zh", "ja", "ko", "ru", "ar", "hi", "pl", "uk", "sv", "da", "no", "fi", "cs", "hu", "ro", "el", "he", "tr", "id", "vi", "th", "fa", "ur", "bn", "ta", "te", "mr", "sw", "af"}

// llmLocalModelByID is the catalogue entry with that ID.
func llmLocalModelByID(id string) (llmLocalModel, bool) {
	for _, m := range llmLocalModels {
		if m.ID == id {
			return m, true
		}
	}
	return llmLocalModel{}, false
}

// llmSuggestModel picks the model for a machine with ramGB of
// memory and no document language in view: the curated
// catalogue's best fit by the ranking (llm_models.go) —
// strength, memory fit and licence together, so a small
// machine gets the 0.5B, a middling one a 1.5–4B, a powerful
// one gpt-oss. Unknown memory (0) assumes a modest machine.
// The writer can always pick another.
func llmSuggestModel(ramGB float64) string {
	return llmRankModelsInstalled(llmLocalModels, ramGB, "", nil)[0].Model.ID
}

// The seams the tests turn: where files live, the HTTP client and
// API bases, how a server process is started and found.
var (
	llmLocalConfigDir     = getConfigDir
	llmLocalHTTPClient    = &http.Client{}
	llmLocalHFAPIBase     = "https://huggingface.co"
	llmLocalGitHubAPIBase = "https://api.github.com"
	llmLocalLookPath      = exec.LookPath
	llmLocalCommand       = exec.Command
	llmLocalHealthTimeout = 2 * time.Minute // a big model loads slowly
	llmLocalHealthPoll    = 250 * time.Millisecond
	// a download that sends nothing for this long is stalled, not
	// slow: it gives up plainly instead of locking the setup up
	llmDownloadStall = 60 * time.Second
	// asking an API (Hugging Face, GitHub) never waits longer
	llmLocalAPITimeout = 30 * time.Second
	// waiting for a killed server to be reaped is bounded: a
	// child holding its stdout must not lock Stop up
	llmLocalStopWait = 5 * time.Second
	llmLocalModelURL = func(m llmLocalModel) string { return m.URL() }
)

// llmLocalDir is llm/ in the configuration folder.
func llmLocalDir() string { return filepath.Join(llmLocalConfigDir(), "llm") }

// llmLocalModelPath is where a model file lives once downloaded.
func llmLocalModelPath(m llmLocalModel) string {
	return filepath.Join(llmLocalDir(), "models", m.File)
}

// llmLocalInstalled reports whether the model file is there.
// Downloads land by rename from a .part file, so a file that is
// there is a whole one.
func llmLocalInstalled(m llmLocalModel) bool {
	for _, file := range m.files() {
		fi, err := os.Stat(filepath.Join(llmLocalDir(), "models", file))
		if err != nil || fi.Size() == 0 {
			return false
		}
	}
	return true
}

// llmLocalDeleteModel removes a downloaded model. It refuses
// while that model is the running one; stop it first.
func llmLocalDeleteModel(m llmLocalModel) error {
	if running, id, _ := llmLocalShared.Status(); running && id == m.ID {
		return fmt.Errorf("%s is running; stop it before deleting it", m.Name)
	}
	for _, file := range m.files() {
		err := os.Remove(filepath.Join(llmLocalDir(), "models", file))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

// llmLocalSystemRAMGB is the machine's total memory in GB, or 0
// when it cannot be read: /proc/meminfo on Linux, sysctl on
// macOS, CIM through PowerShell on Windows (slow, so the UI asks
// once), unknown elsewhere. The suggestion copes with 0.
var llmRAMCache struct {
	once sync.Once
	gb   float64
}

func llmLocalSystemRAMGB() float64 {
	// asked once, then remembered: on Windows this runs
	// PowerShell, and the settings dialog must not wait on it
	// every time it opens
	llmRAMCache.once.Do(func() { llmRAMCache.gb = llmProbeRAMGB() })
	return llmRAMCache.gb
}

func llmProbeRAMGB() float64 {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	switch runtime.GOOS {
	case "linux":
		b, err := os.ReadFile("/proc/meminfo")
		if err != nil {
			return 0
		}
		return llmParseMeminfoGB(string(b))
	case "darwin":
		out, err := exec.CommandContext(ctx, "sysctl", "-n", "hw.memsize").Output()
		if err != nil {
			return 0
		}
		n, err := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
		if err != nil {
			return 0
		}
		return n / 1e9
	case "windows":
		out, err := exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command",
			"(Get-CimInstance Win32_ComputerSystem).TotalPhysicalMemory").Output()
		if err != nil {
			return 0
		}
		n, err := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
		if err != nil {
			return 0
		}
		return n / 1e9
	}
	return 0
}

// llmParseMeminfoGB reads MemTotal (kB) out of /proc/meminfo.
func llmParseMeminfoGB(meminfo string) float64 {
	for _, line := range strings.Split(meminfo, "\n") {
		if rest, ok := strings.CutPrefix(line, "MemTotal:"); ok {
			fields := strings.Fields(rest)
			if len(fields) == 0 {
				return 0
			}
			kb, err := strconv.ParseFloat(fields[0], 64)
			if err != nil {
				return 0
			}
			return kb * 1024 / 1e9
		}
	}
	return 0
}

// llmLocalCPUs is the processor count, for the UI's system line.
func llmLocalCPUs() int { return runtime.NumCPU() }

// llmProgressFunc is told how a download goes: bytes so far, and
// the total when the server said one (else 0).
type llmProgressFunc func(done, total int64)

// llmProgressText is a download's progress as the writer reads
// it: percent and bytes, so a big download never looks stuck
// (Joop, on device: no progress bar or cancel to be seen — the
// bar is shown and refreshed by the dialogs, and this line says
// the numbers beside it). Pure, so it is tested as written.
func llmProgressText(what string, done, total int64) string {
	if total > 0 {
		pct := min(max(done*100/total, 0), 100)
		return T("%s: %d%% (%s of %s)…", what, pct, llmBytesText(done), llmBytesText(total))
	}
	return T("%s: %s so far…", what, llmBytesText(done))
}

// llmBytesText is a byte count in the unit that reads plainly.
func llmBytesText(n int64) string {
	switch {
	case n >= 1_000_000_000:
		return T("%.2f GB", float64(n)/1e9)
	case n >= 1_000_000:
		return T("%.0f MB", float64(n)/1e6)
	case n >= 1_000:
		return T("%.0f KB", float64(n)/1e3)
	default:
		return T("%d bytes", n)
	}
}

// llmDownloadFile downloads url to dest: to dest+".part" first,
// renamed into place only when whole, so an interrupted download
// never looks installed. A restart starts over (no resume — a
// .part from an older attempt is discarded). When wantSHA256 is
// given the file is hashed as it arrives and a mismatch is an
// error and nothing is kept; verified says whether a hash was
// actually checked, so the UI never claims a check that did not
// happen. Cancelling ctx stops the download and removes the part.
func llmDownloadFile(ctx context.Context, url, dest, wantSHA256 string, progress llmProgressFunc) (verified bool, err error) {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return false, err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, err
	}
	resp, err := llmLocalHTTPClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("downloading %s: %s", url, resp.Status)
	}
	part := dest + ".part"
	f, err := os.Create(part)
	if err != nil {
		return false, err
	}
	keep := false
	defer func() {
		f.Close()
		if !keep {
			os.Remove(part)
		}
	}()
	h := sha256.New()
	var w io.Writer = f
	if wantSHA256 != "" {
		w = io.MultiWriter(f, h)
	}
	total := resp.ContentLength
	if total < 0 {
		total = 0
	}
	buf := make([]byte, 256*1024)
	var done int64
	// stall watchdog: no bytes for llmDownloadStall cancels the
	// request, so a dead connection is a plain error, not a lockup
	stalled := make(chan struct{})
	watchdog := time.AfterFunc(llmDownloadStall, func() {
		close(stalled)
		cancel()
	})
	defer watchdog.Stop()
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			watchdog.Reset(llmDownloadStall)
		}
		if n > 0 {
			if _, werr := w.Write(buf[:n]); werr != nil {
				return false, werr
			}
			done += int64(n)
			if progress != nil {
				progress(done, total)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			select {
			case <-stalled:
				return false, fmt.Errorf("the download stalled (nothing arrived for %s); check the connection and try again", llmDownloadStall)
			default:
			}
			return false, rerr
		}
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
	}
	if err := f.Close(); err != nil {
		return false, err
	}
	if wantSHA256 != "" {
		got := hex.EncodeToString(h.Sum(nil))
		if !strings.EqualFold(got, wantSHA256) {
			return false, fmt.Errorf("downloaded file does not match its published SHA-256 (got %s, want %s); nothing was kept", got, wantSHA256)
		}
		verified = true
	}
	if err := os.Rename(part, dest); err != nil {
		return false, err
	}
	keep = true
	if progress != nil {
		progress(done, total)
	}
	return verified, nil
}

// llmHFFileSHA256 asks the Hugging Face API for a repo file's
// LFS object id, which for a GGUF is its SHA-256. An error or an
// empty answer means no hash to check against — the caller says
// so rather than pretending.
func llmHFFileSHA256(ctx context.Context, repo, file string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, llmLocalAPITimeout)
	defer cancel()
	url := llmLocalHFAPIBase + "/api/models/" + repo + "/tree/main"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := llmLocalHTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("asking Hugging Face about %s: %s", repo, resp.Status)
	}
	var entries []struct {
		Path string `json:"path"`
		LFS  *struct {
			OID string `json:"oid"`
		} `json:"lfs"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&entries); err != nil {
		return "", err
	}
	for _, e := range entries {
		if e.Path == file && e.LFS != nil && len(e.LFS.OID) == 64 {
			return e.LFS.OID, nil
		}
	}
	return "", fmt.Errorf("Hugging Face lists no SHA-256 for %s in %s", file, repo)
}

// llmDownloadModel downloads a catalogue model, checking it
// against Hugging Face's published SHA-256 when that can be
// fetched. verified is false when no hash was available (the
// download still happened, at the writer's asking; the UI says
// it was not checked). hashErr says why, for that message.
func llmDownloadModel(ctx context.Context, m llmLocalModel, progress llmProgressFunc) (verified bool, hashErr error, err error) {
	files := m.files()
	verified = true
	var doneBefore int64
	for _, file := range files {
		sha, herr := llmHFFileSHA256(ctx, m.Repo, file)
		if herr != nil && hashErr == nil {
			hashErr = herr
		}
		if ctx.Err() != nil {
			return false, hashErr, ctx.Err()
		}
		url := llmLocalModelURL(m)
		if file != m.File || len(files) > 1 {
			url = m.fileURL(file)
		}
		one := progress
		if progress != nil && len(files) > 1 {
			base := doneBefore
			one = func(done, total int64) {
				// total across shards is the catalogue size
				progress(base+done, m.DownloadBytes)
				_ = total
			}
		}
		v, derr := llmDownloadFile(ctx, url,
			filepath.Join(llmLocalDir(), "models", file), sha, one)
		if derr != nil {
			return false, hashErr, derr
		}
		verified = verified && v
		if fi, serr := os.Stat(filepath.Join(llmLocalDir(), "models", file)); serr == nil {
			doneBefore += fi.Size()
		}
	}
	if progress != nil && len(files) > 1 {
		progress(doneBefore, m.DownloadBytes)
	}
	return verified, hashErr, nil
}

// --- llama.cpp's server binary ---------------------------------

// llmLlamaAssetPattern is the release-asset infix for this
// machine, or "" where llama.cpp publishes none Accolade knows:
// llama-<tag>-bin-<pattern>.tar.gz (zip on Windows).
func llmLlamaAssetPattern() string {
	switch runtime.GOOS + "/" + runtime.GOARCH {
	case "linux/amd64":
		return "ubuntu-x64"
	case "linux/arm64":
		return "ubuntu-arm64"
	case "darwin/arm64":
		return "macos-arm64"
	// darwin/amd64: llama.cpp no longer ships macos-x64
	case "windows/amd64":
		return "win-cpu-x64"
	case "windows/arm64":
		return "win-cpu-arm64"
	}
	return ""
}

func llmLlamaExeName() string {
	if runtime.GOOS == "windows" {
		return "llama-server.exe"
	}
	return "llama-server"
}

// llmTagNumber is a llama.cpp tag's number ("b13805" -> 13805),
// 0 for anything else: tags must not sort lexically ("b9999"
// would beat "b13805").
func llmTagNumber(tag string) int {
	n, err := strconv.Atoi(strings.TrimPrefix(tag, "b"))
	if err != nil {
		return 0
	}
	return n
}

// llmFindLlamaServer looks for a downloaded llama-server under
// llm/bin (any release folder), the newest tag by number.
func llmFindLlamaServer() string {
	root := filepath.Join(llmLocalDir(), "bin")
	found, best := "", -1
	filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() == llmLlamaExeName() {
			rel, rerr := filepath.Rel(root, path)
			tag := ""
			if rerr == nil {
				tag, _, _ = strings.Cut(rel, string(filepath.Separator))
			}
			if n := llmTagNumber(tag); found == "" || n > best {
				found, best = path, n
			}
		}
		return nil
	})
	return found
}

// llmEnsureLlamaServer is the llama-server to run: one on PATH
// first (the writer's own install wins), then one Accolade
// downloaded before, else the latest ggml-org/llama.cpp release
// for this machine, downloaded and unpacked under llm/bin/<tag>
// — only ever called from the writer's explicit action, with
// progress. The release asset's SHA-256 digest from the GitHub
// API is checked when the API gives one; verified says whether
// it was, and downloaded whether this call fetched it (so the
// UI only talks about a download that just happened).
func llmEnsureLlamaServer(ctx context.Context, progress llmProgressFunc) (path string, verified, downloaded bool, err error) {
	if p, err := llmLocalLookPath("llama-server"); err == nil && p != "" {
		return p, false, false, nil
	}
	if p := llmFindLlamaServer(); p != "" {
		return p, false, false, nil
	}
	if !llmLocalSupported || llmLlamaAssetPattern() == "" {
		return "", false, false, fmt.Errorf("no llama.cpp build is known for %s/%s; install llama-server yourself and Accolade will use the one on PATH", runtime.GOOS, runtime.GOARCH)
	}
	tag, assetURL, assetName, digest, err := llmLlamaLatestAsset(ctx)
	if err != nil {
		return "", false, false, err
	}
	dest := filepath.Join(llmLocalDir(), "bin", tag)
	archive := filepath.Join(llmLocalDir(), "bin", assetName)
	verified, err = llmDownloadFile(ctx, assetURL, archive, digest, progress)
	if err != nil {
		return "", verified, true, err
	}
	defer os.Remove(archive)
	tmp := dest + ".tmp"
	os.RemoveAll(tmp)
	if err := llmExtractArchive(archive, tmp); err != nil {
		os.RemoveAll(tmp)
		return "", verified, true, fmt.Errorf("unpacking %s: %w", assetName, err)
	}
	os.RemoveAll(dest)
	if err := os.Rename(tmp, dest); err != nil {
		os.RemoveAll(tmp)
		return "", verified, true, err
	}
	p := llmFindLlamaServer()
	if p == "" {
		return "", verified, true, fmt.Errorf("%s held no %s", assetName, llmLlamaExeName())
	}
	if runtime.GOOS != "windows" {
		os.Chmod(p, 0o755)
	}
	return p, verified, true, nil
}

// llmLlamaLatestAsset resolves the newest llama.cpp release
// carrying this machine's asset: tag, download URL, file name,
// and the asset's SHA-256 digest ("" when the API gives none).
// /releases/latest is not it: that is a versioned release with
// no binaries; the bNNNN builds are prereleases, and some are
// partial, so the list is walked for the first matching asset.
func llmLlamaLatestAsset(ctx context.Context) (tag, url, name, digest string, err error) {
	ctx, cancel := context.WithTimeout(ctx, llmLocalAPITimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		llmLocalGitHubAPIBase+"/repos/ggml-org/llama.cpp/releases?per_page=10", nil)
	if err != nil {
		return "", "", "", "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := llmLocalHTTPClient.Do(req)
	if err != nil {
		return "", "", "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", "", "", fmt.Errorf("asking GitHub for the latest llama.cpp release: %s", resp.Status)
	}
	var rels []struct {
		TagName string `json:"tag_name"`
		Assets  []struct {
			Name               string `json:"name"`
			BrowserDownloadURL string `json:"browser_download_url"`
			Digest             string `json:"digest"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 32<<20)).Decode(&rels); err != nil {
		return "", "", "", "", err
	}
	ext := ".tar.gz"
	if runtime.GOOS == "windows" {
		ext = ".zip"
	}
	for _, rel := range rels {
		want := "llama-" + rel.TagName + "-bin-" + llmLlamaAssetPattern() + ext
		for _, a := range rel.Assets {
			if a.Name == want {
				digest = strings.TrimPrefix(a.Digest, "sha256:")
				if len(digest) != 64 {
					digest = ""
				}
				return rel.TagName, a.BrowserDownloadURL, a.Name, digest, nil
			}
		}
	}
	return "", "", "", "", fmt.Errorf("no recent llama.cpp release has a %s asset", llmLlamaAssetPattern())
}

// llmExtractArchive unpacks a .tar.gz or .zip into dest, keeping
// every entry inside dest: absolute paths, ".." escapes and
// links pointing out are refused, whole archive and all.
func llmExtractArchive(archive, dest string) error {
	if strings.HasSuffix(archive, ".zip") {
		return llmExtractZip(archive, dest)
	}
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		target, err := llmSafeJoin(dest, hdr.Name)
		if err != nil {
			return err
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			mode := os.FileMode(hdr.Mode).Perm()
			if mode == 0 {
				mode = 0o644
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
			if err != nil {
				return err
			}
			_, err = io.Copy(out, tr)
			if cerr := out.Close(); err == nil {
				err = cerr
			}
			if err != nil {
				return err
			}
		case tar.TypeSymlink, tar.TypeLink:
			// llama.cpp ships versioned-library links; one that
			// stays inside dest is fine, one that leaves is not.
			linkTarget := hdr.Linkname
			if !filepath.IsAbs(linkTarget) {
				linkTarget = filepath.Join(filepath.Dir(target), linkTarget)
			}
			if _, err := llmSafeJoin(dest, mustRel(dest, linkTarget)); err != nil {
				return fmt.Errorf("link %s points outside the folder: %w", hdr.Name, err)
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			os.Remove(target)
			if hdr.Typeflag == tar.TypeSymlink {
				if err := os.Symlink(hdr.Linkname, target); err != nil && runtime.GOOS != "windows" {
					return err
				}
			} else if err := os.Link(linkTarget, target); err != nil {
				return err
			}
		default:
			// devices, fifos and the rest have no place here
			return fmt.Errorf("refusing archive entry %s of kind %d", hdr.Name, hdr.Typeflag)
		}
	}
}

func llmExtractZip(archive, dest string) error {
	r, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer r.Close()
	for _, entry := range r.File {
		target, err := llmSafeJoin(dest, entry.Name)
		if err != nil {
			return err
		}
		if entry.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if entry.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing link %s in zip archive", entry.Name)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		rc, err := entry.Open()
		if err != nil {
			return err
		}
		mode := entry.Mode().Perm()
		if mode == 0 {
			mode = 0o644
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
		if err == nil {
			_, err = io.Copy(out, rc)
			if cerr := out.Close(); err == nil {
				err = cerr
			}
		}
		rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// llmSafeJoin joins name under dest, refusing anything that
// lands outside it.
func llmSafeJoin(dest, name string) (string, error) {
	if filepath.IsAbs(name) || strings.HasPrefix(name, "/") {
		return "", fmt.Errorf("refusing absolute path %q in archive", name)
	}
	clean := filepath.Clean(filepath.FromSlash(name))
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("refusing path %q outside the destination folder", name)
	}
	target := filepath.Join(dest, clean)
	rel, err := filepath.Rel(dest, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("refusing path %q outside the destination folder", name)
	}
	return target, nil
}

func mustRel(base, target string) string {
	rel, err := filepath.Rel(base, target)
	if err != nil {
		return ".."
	}
	return rel
}

// --- the running server ----------------------------------------

// llmLocalServer is one llama-server process Accolade started.
// The shared one below is the app's; the UI drives it, and
// quitting should Stop it (integration point: the exit path).
type llmLocalServer struct {
	mu      sync.Mutex
	cmd     *exec.Cmd
	model   llmLocalModel
	baseURL string
	done    chan struct{} // closed when the process exits
	output  *llmCappedBuffer
}

var llmLocalShared = &llmLocalServer{}

// llmCappedBuffer keeps a server's last words for error messages.
type llmCappedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *llmCappedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf.Write(p)
	if b.buf.Len() > 8192 {
		b.buf.Next(b.buf.Len() - 8192)
	}
	return len(p), nil
}

func (b *llmCappedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return strings.TrimSpace(b.buf.String())
}

// llmFreePort is a free localhost port. It is free when picked;
// the server binds it a moment later, so Start retries once if
// the process dies at once (someone took the port in between).
func llmFreePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// Status is whether the server runs, which model, and its
// OpenAI-compatible base address.
func (s *llmLocalServer) Status() (running bool, modelID, baseURL string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cmd == nil {
		return false, "", ""
	}
	return true, s.model.ID, s.baseURL
}

// BaseURL is the running server's address, "" when not running.
func (s *llmLocalServer) BaseURL() string {
	_, _, base := s.Status()
	return base
}

// Start runs binary serving model m on a free localhost port and
// waits until it answers /health (or /v1/models). A server
// already running this model is left as it is; another model
// replaces it. On failure nothing is left running, and the
// error carries the server's last output.
func (s *llmLocalServer) Start(ctx context.Context, binary string, m llmLocalModel) error {
	if running, id, _ := s.Status(); running && id == m.ID {
		return nil
	}
	s.Stop()
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		lastErr = s.startOnce(ctx, binary, m)
		if lastErr == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	return lastErr
}

func (s *llmLocalServer) startOnce(ctx context.Context, binary string, m llmLocalModel) error {
	port, err := llmFreePort()
	if err != nil {
		return err
	}
	out := &llmCappedBuffer{}
	cmd := llmLocalCommand(binary,
		"-m", llmLocalModelPath(m),
		"--host", "127.0.0.1",
		"--port", strconv.Itoa(port),
		"-c", "4096",
		"--alias", m.ID)
	cmd.Stdout = out
	cmd.Stderr = out
	// the server's shared libraries sit beside it in the release
	if dir := filepath.Dir(binary); dir != "." && dir != "" {
		env := cmd.Env
		if env == nil {
			env = os.Environ()
		}
		for _, key := range []string{"LD_LIBRARY_PATH", "DYLD_LIBRARY_PATH"} {
			v := dir
			if old := os.Getenv(key); old != "" {
				v = dir + string(os.PathListSeparator) + old
			}
			env = append(env, key+"="+v)
		}
		cmd.Env = env
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("starting %s: %w", binary, err)
	}
	done := make(chan struct{})
	var waitErr error
	go func() { waitErr = cmd.Wait(); close(done) }()
	base := fmt.Sprintf("http://127.0.0.1:%d/v1", port)
	deadline := time.Now().Add(llmLocalHealthTimeout)
	for {
		select {
		case <-done:
			return fmt.Errorf("llama-server stopped before it was ready (%v): %s", waitErr, out.String())
		case <-ctx.Done():
			cmd.Process.Kill()
			llmWaitBounded(done)
			return ctx.Err()
		default:
		}
		if llmLocalHealthy(ctx, base) {
			s.mu.Lock()
			s.cmd, s.model, s.baseURL, s.done, s.output = cmd, m, base, done, out
			s.mu.Unlock()
			// a later crash clears the status instead of leaving
			// a dead server "running" (Stop reads done too, so
			// the watcher only clears its own generation)
			go func() {
				<-done
				s.mu.Lock()
				if s.cmd == cmd {
					s.cmd, s.baseURL, s.model, s.done, s.output = nil, "", llmLocalModel{}, nil, nil
				}
				s.mu.Unlock()
			}()
			return nil
		}
		if time.Now().After(deadline) {
			cmd.Process.Kill()
			llmWaitBounded(done)
			return fmt.Errorf("llama-server did not answer within %s: %s", llmLocalHealthTimeout, out.String())
		}
		select {
		case <-ctx.Done():
			cmd.Process.Kill()
			llmWaitBounded(done)
			return ctx.Err()
		case <-time.After(llmLocalHealthPoll):
		}
	}
}

// llmLocalHealthy asks the server whether it is ready: /health
// (llama.cpp's own, 200 when the model is loaded), falling back
// to /v1/models.
func llmLocalHealthy(ctx context.Context, base string) bool {
	for _, path := range []string{"/health", "/v1/models"} {
		url := strings.TrimSuffix(base, "/v1") + path
		if path == "/v1/models" {
			url = base + "/models"
		}
		reqCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, url, nil)
		if err != nil {
			cancel()
			continue
		}
		resp, err := llmLocalHTTPClient.Do(req)
		cancel()
		if err != nil {
			continue
		}
		io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			return true
		}
	}
	return false
}

// Stop kills the server, if one runs. Safe to call twice.
func (s *llmLocalServer) Stop() {
	s.mu.Lock()
	cmd, done := s.cmd, s.done
	s.cmd, s.baseURL, s.model, s.done, s.output = nil, "", llmLocalModel{}, nil, nil
	s.mu.Unlock()
	if cmd == nil || cmd.Process == nil {
		return
	}
	cmd.Process.Kill()
	llmWaitBounded(done)
}

// llmWaitBounded waits for a killed server to be reaped, but not
// forever: a child process holding the server's stdout open must
// not lock Stop (or a cancelled start) up.
func llmWaitBounded(done chan struct{}) {
	if done == nil {
		return
	}
	select {
	case <-done:
	case <-time.After(llmLocalStopWait):
	}
}

// llmLocalUseInSettings writes the running local server into the
// settings as the chosen provider, turned on. Only the UI's
// explicit Use action calls this.
func llmLocalUseInSettings(m llmLocalModel) error {
	base := llmLocalShared.BaseURL()
	if base == "" {
		return errors.New("the local server is not running")
	}
	s := GetSettings()
	s.SetBoolean(llmEnabledPref, true)
	s.SetString(llmProviderPref, llmLocalProvider)
	s.SetString(llmBaseURLPref, base)
	s.SetString(llmModelPref, m.ID)
	if m.Capability != "" {
		s.SetString(llmCapabilityPref, llmCapabilityStore(llmLocalProvider, m.ID, m.Capability))
	}
	return s.Save()
}
