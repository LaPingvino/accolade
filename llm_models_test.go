// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The ranking: memory fit first (a model that cannot fit is not
// recommended however strong), then strength, the document's
// language, licence, and already-downloaded.
func TestLLMRanking(t *testing.T) {
	byID := func(id string) llmLocalModel {
		m, ok := llmLocalModelByID(id)
		if !ok {
			t.Fatalf("no %s", id)
		}
		return m
	}
	// a powerful machine, Esperanto document: Gemma 4 12B,
	// listed for Esperanto, Apache-2.0, fits with room to
	// write — ahead of gpt-oss, stronger but a 12 GB download
	// wanting over half the machine
	ranked := llmRankModelsInstalled(llmLocalModels, 32, "eo", nil)
	if ranked[0].Model.ID != "gemma-4-12b-it" {
		t.Errorf("32 GB eo top = %s, want gemma-4-12b-it (%v)", ranked[0].Model.ID, ranked[0].Reasons)
	}
	if !strings.Contains(strings.Join(ranked[0].Reasons, ";"), "eo") {
		t.Errorf("reasons do not name the language: %v", ranked[0].Reasons)
	}
	// a language only Gemma lists (Swahili) at 16 GB: gpt-oss
	// cannot fit and Gemma 12B is the language pick over Qwen
	ranked = llmRankModelsInstalled(llmLocalModels, 16, "sw", nil)
	if ranked[0].Model.ID != "gemma-4-12b-it" {
		t.Errorf("16 GB sw top = %s, want gemma-4-12b-it", ranked[0].Model.ID)
	}
	// licence: like strength and language, permissive wins
	permissive := byID("gemma-4-e4b-it")
	terms := permissive
	terms.Licence = "Gemma Terms of Use"
	if llmScoreModel(permissive, 16, "en", false).Score <= llmScoreModel(terms, 16, "en", false).Score {
		t.Error("permissive licence should outrank Gemma Terms at like size")
	}
	// already downloaded counts
	plain := llmScoreModel(byID("qwen2.5-1.5b-instruct"), 8, "", false)
	here := llmScoreModel(byID("qwen2.5-1.5b-instruct"), 8, "", true)
	if here.Score <= plain.Score {
		t.Error("installed should outscore not installed")
	}
	// a model over the machine's memory is never the pick
	for _, ram := range []float64{2, 4, 8, 16} {
		top := llmRankModelsInstalled(llmLocalModels, ram, "", nil)[0].Model
		if top.RAMNeededGB > ram {
			t.Errorf("%.0f GB machine recommended %s needing %.1f GB", ram, top.ID, top.RAMNeededGB)
		}
	}
}

// The lookup's filter: stated acceptable licence, one preferred
// file, holdable size and parameters; the traps are refused.
func TestLLMModelFromHF(t *testing.T) {
	mk := func(id, licence, file string, size int64) hfModel {
		var h hfModel
		h.ID, h.CardData.License = id, licence
		h.Siblings = append(h.Siblings, struct {
			Name string `json:"rfilename"`
			Size int64  `json:"size"`
		}{file, size})
		return h
	}
	if m, ok := llmModelFromHF(mk("Qwen/Qwen3-8B-GGUF", "apache-2.0", "Qwen3-8B-Q4_K_M.gguf", 5_000_000_000)); !ok ||
		m.ID != "qwen3-8b" || m.Licence != "Apache-2.0" || m.ParamsB != 8 {
		t.Errorf("qwen3-8b: %+v ok=%v", m, ok)
	}
	for _, h := range []hfModel{
		mk("Qwen/Qwen2.5-3B-Instruct-GGUF", "qwen-research", "qwen2.5-3b-instruct-q4_k_m.gguf", 2_000_000_000), // non-commercial
		mk("ggml-org/Some-9B-GGUF", "", "Some-9B-Q4_K_M.gguf", 5_000_000_000),                                  // licence unstated
		mk("google/gemma-3-27b-it-qat-q4_0-gguf", "gemma", "gemma-3-27b-it-q4_0.gguf", 17_000_000_000),         // holdable? 17GB<20, params 27: allowed below
		mk("Qwen/Qwen3-Embedding-4B-GGUF", "apache-2.0", "Qwen3-Embedding-4B-Q4_K_M.gguf", 2_500_000_000),      // embedding
		mk("ggml-org/gpt-oss-120b-GGUF", "apache-2.0", "gpt-oss-120b-MXFP4.gguf", 63_000_000_000),              // enormous
		mk("Qwen/Qwen3-4B-GGUF", "apache-2.0", "Qwen3-4B-Q4_K_M-00001-of-00002.gguf", 2_000_000_000),           // a shard alone
	} {
		if m, ok := llmModelFromHF(h); ok && !strings.Contains(h.ID, "27b") {
			t.Errorf("%s offered as %+v, should be refused", h.ID, m)
		}
	}
	if m, ok := llmModelFromHF(mk("google/gemma-3-27b-it-qat-q4_0-gguf", "gemma", "gemma-3-27b-it-q4_0.gguf", 17_000_000_000)); !ok ||
		m.Licence != "Gemma Terms of Use" || m.Capability != "instruct" {
		t.Errorf("gemma 27b: %+v ok=%v", m, ok)
	}
	// gated repos 401 on download: refused in both filters,
	// however good the licence (google's Gemma 3 GGUFs, live)
	gated := mk("google/gemma-3-4b-it-qat-q4_0-gguf", "gemma", "gemma-3-4b-it-q4_0.gguf", 3_155_051_328)
	gated.Gated = json.RawMessage(`"manual"`)
	if _, ok := llmModelFromHF(gated); ok {
		t.Error("gated model offered")
	}
	if llmModelCandidate(gated) {
		t.Error("gated model a candidate")
	}
	ungated := mk("google/gemma-4-E2B-it-qat-q4_0-gguf", "apache-2.0", "gemma-4-E2B_q4_0-it.gguf", 3_349_516_256)
	ungated.Gated = json.RawMessage(`false`)
	if m, ok := llmModelFromHF(ungated); !ok || m.ParamsB != 2 {
		t.Errorf("gemma-4 E2B: %+v ok=%v, want params 2", m, ok)
	}
	if !llmModelCandidate(ungated) {
		t.Error("gemma-4 E2B not a candidate")
	}
	// a dflash draft file is not the model
	dflash := mk("ggml-org/Some-4B-GGUF", "apache-2.0", "dflash-Some-4B-Q4_K_M.gguf", 500_000_000)
	if _, ok := llmModelFromHF(dflash); ok {
		t.Error("dflash draft offered")
	}
	if llmModelCandidate(mk("ggml-org/dflash-Some-4B-GGUF", "apache-2.0", "Some-4B-Q4_K_M.gguf", 2_000_000_000)) {
		t.Error("dflash repo a candidate")
	}
}

// The lookup against a local Hugging Face stand-in: what it
// caches, the merge with the curated list, and the offline
// floor when there is no cache.
func TestLLMLookupAndMerge(t *testing.T) {
	dir := llmLocalTestDir(t)
	llmResetModelCache()
	t.Cleanup(llmResetModelCache)
	if got := llmAllLocalModels(); len(got) != len(llmLocalModels) {
		t.Fatalf("without a cache %d models, want the curated %d", len(got), len(llmLocalModels))
	}
	if !llmLookupStale() {
		t.Error("no cache should read stale")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if id, found := strings.CutPrefix(r.URL.Path, "/api/models/"); found && id != "" {
			// one model's detail listing, with sizes
			var h hfModel
			h.ID = id
			h.CardData.License = "apache-2.0"
			if strings.Contains(id, "8B") {
				h.Downloads = 12345
				h.CardData.Language = json.RawMessage(`["en","eo"]`)
				h.Siblings = append(h.Siblings, struct {
					Name string `json:"rfilename"`
					Size int64  `json:"size"`
				}{"Qwen3-8B-Q4_K_M.gguf", 5_027_000_000})
			} else {
				h.Downloads = 999
				h.Siblings = append(h.Siblings, struct {
					Name string `json:"rfilename"`
					Size int64  `json:"size"`
				}{"Qwen3-4B-Q4_K_M.gguf", 2_497_280_256})
			}
			json.NewEncoder(w).Encode(h)
			return
		}
		author := r.URL.Query().Get("author")
		var out []hfModel
		if author == "Qwen" {
			var h hfModel
			h.ID, h.Downloads, h.CardData.License = "Qwen/Qwen3-8B-GGUF", 12345, "apache-2.0"
			h.CardData.Language = json.RawMessage(`["en","eo"]`)
			h.Siblings = append(h.Siblings, struct {
				Name string `json:"rfilename"`
				Size int64  `json:"size"`
			}{"Qwen3-8B-Q4_K_M.gguf", 5_027_000_000})
			out = append(out, h)
			// a curated model, fresher size and downloads
			var c hfModel
			c.ID, c.Downloads, c.CardData.License = "Qwen/Qwen3-4B-GGUF", 999, "apache-2.0"
			c.Siblings = append(c.Siblings, struct {
				Name string `json:"rfilename"`
				Size int64  `json:"size"`
			}{"Qwen3-4B-Q4_K_M.gguf", 2_497_280_256})
			out = append(out, c)
		}
		json.NewEncoder(w).Encode(out)
	}))
	t.Cleanup(srv.Close)
	old := llmLocalHFAPIBase
	llmLocalHFAPIBase = srv.URL
	t.Cleanup(func() { llmLocalHFAPIBase = old })

	n, err := llmLookupModels(context.Background())
	if err != nil || n != 2 {
		t.Fatalf("lookup n=%d err=%v", n, err)
	}
	if llmLookupStale() {
		t.Error("a fresh cache should not read stale")
	}
	if _, err := os.Stat(filepath.Join(dir, "llm", "model-lookup.json")); err != nil {
		t.Errorf("cache file: %v", err)
	}
	all := llmAllLocalModels()
	if len(all) != len(llmLocalModels)+1 {
		t.Fatalf("merged %d models, want curated+1", len(all))
	}
	m, ok := llmLocalModelByIDAll("qwen3-8b")
	if !ok || !m.Online || len(m.Languages) != 2 {
		t.Errorf("lookup model: %+v ok=%v", m, ok)
	}
	if c, _ := llmLocalModelByIDAll("qwen3-4b"); c.Downloads != 999 || c.Online {
		t.Errorf("curated enriched: %+v", c)
	}
	// an old cache reads stale again
	cache, _ := llmLookupCached()
	cache.At = time.Now().Add(-llmLookupTTL - time.Hour)
	b, _ := json.Marshal(cache)
	os.WriteFile(llmLookupCachePath(), b, 0o644)
	if !llmLookupStale() {
		t.Error("an old cache should read stale")
	}
}

// A writing prompt in the document's language: wanted only
// with a ready instruct model and a language differing from
// the interface's; the answer cleaned to one line; the ghost
// shows the built-in line first and the model's replaces it.
func TestWritingPromptLocalised(t *testing.T) {
	ready := llmConfig{Enabled: true, Provider: "Ollama", BaseURL: "http://localhost:11434/v1", Model: "m"}
	if !llmPromptLocaliseWanted(ready, "eo") {
		t.Error("eo document, en interface, ready model: wanted")
	}
	for _, c := range []struct {
		cfg  llmConfig
		lang string
	}{
		{ready, "en"}, {ready, ""}, {llmConfig{Enabled: false}, "eo"},
		{llmConfig{Enabled: true, Provider: llmNoProvider}, "eo"},
	} {
		if llmPromptLocaliseWanted(c.cfg, c.lang) {
			t.Errorf("wanted for %+v %q, should not be", c.cfg, c.lang)
		}
	}
	base := ready
	base.Capability = "base"
	if llmPromptLocaliseWanted(base, "eo") {
		t.Error("a base model does not follow the instruction")
	}
	if got := llmCleanPromptLine("- \"Lumturisto trovas infanon.\"\nKlarigo.", "A keeper finds a child."); got != "Lumturisto trovas infanon." {
		t.Errorf("cleaned %q", got)
	}
	if got := llmCleanPromptLine("A keeper finds a child.", "A keeper finds a child."); got != "" {
		t.Errorf("unchanged answer kept: %q", got)
	}

	holdUI(t)
	g, e, fake := newGhost(t, "", llmConfig{Enabled: true, Ghost: "eager", Model: "m"})
	fake.reply = "Lumturisto, kiu ne parolis dek jarojn, trovas infanon, kiu konas ŝian nomon."
	g.docLangFn = func() string { return "eo" }
	// the model's answer is handed back through runFn: queue it
	// and run it here, on the test goroutine — running it inline
	// (f()) touches the editor off-goroutine and races waitFor
	queued := make(chan func(), 4)
	g.runFn = func(f func()) { queued <- f }
	g.changed()
	if e.Ghost == "" {
		t.Fatal("no built-in prompt ghost while the model is asked")
	}
	waitFor(t, "the localised prompt", func() bool {
		select {
		case f := <-queued:
			f()
		default:
		}
		return e.Ghost == fake.reply
	})
	if g.promptLine != fake.reply {
		t.Errorf("prompt line %q, want the model's", g.promptLine)
	}
	// Tab starts with the localised line
	if !g.accept() || !strings.Contains(e.Text(), fake.reply) {
		t.Errorf("Tab: text %q", e.Text())
	}
}
