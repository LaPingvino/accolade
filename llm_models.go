// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Which local model fits this writer, on this machine, for this
// document — and keeping the list itself current (Joop,
// 2026-12-30: don't stick only to Qwen, gpt-oss is great and
// Gemma nice; automate the online lookup and the picks, sorted
// by best fit including the document's language, multilingual
// models first where they help).
//
// The curated catalogue (llm_local.go) is the offline floor: it
// works with no network and its licences are checked by hand.
// The lookup asks Hugging Face, metadata only, for GGUF models
// from a short list of trusted organisations, keeps only ones
// whose licence is stated and acceptable, one file, a size a
// writer's machine might hold, and caches the result for a week
// beside the models. Nothing is downloaded by looking: a model
// still downloads only on the writer's press, with its licence
// and size said first. A failed or stale lookup changes nothing
// — the curated list stands.
//
// Ranking is one score with its reasons kept, so the card can
// say why: strength (parameters), fit to this machine's memory
// (using it well, leaving room for the writing), the document's
// language among the model's strongest, a permissive licence
// over restrictive terms, already downloaded over a download,
// and a small count against a huge download. A model that
// cannot fit the memory is not recommended, however strong.

// llmRankedModel is a model with its fit score and the reasons.
type llmRankedModel struct {
	Model   llmLocalModel
	Score   float64
	Reasons []string
}

// llmLicenceScore counts a licence: permissive open licences
// first, restrictive terms against, unknown or non-commercial
// heavily against (the lookup does not offer those at all; the
// curated list holds none).
func llmLicenceScore(licence string) float64 {
	l := strings.ToLower(licence)
	switch {
	case strings.Contains(l, "apache"), strings.Contains(l, "mit"), strings.Contains(l, "bsd"):
		return 4
	case strings.Contains(l, "gemma"), strings.Contains(l, "llama"), strings.Contains(l, "community"):
		return -6 // terms, not an open licence
	case l == "":
		return -12
	default:
		return -10
	}
}

// llmScoreModel scores m for a machine with ramGB of memory
// (0 unknown: a modest machine is assumed, so the pick stays
// safe) and a document in docLang ("" automatic), installed
// saying the file is already here. Pure: the tests pin the
// picks it makes.
func llmScoreModel(m llmLocalModel, ramGB float64, docLang string, installed bool) llmRankedModel {
	r := llmRankedModel{Model: m}
	// strength: parameters, diminishing — 20B is not forty 0.5Bs
	params := m.ParamsB
	if params <= 0 {
		params = float64(m.DownloadBytes) / 6e8 // a Q4 file's rough count
	}
	r.Score += 18 * math.Log2(params+1)
	// memory fit: using a good share of the machine, leaving
	// room for the writing and the system; over the machine,
	// or nearly all of it, is not a recommendation
	ram := ramGB
	if ram <= 0 {
		ram = 4
	}
	ratio := m.RAMNeededGB / ram
	switch {
	case ratio > 1:
		r.Score -= 30 + 80*(ratio-1)
	case ratio > 0.65:
		r.Score -= 45*(ratio-0.3) + 90*(ratio-0.65)
	default:
		r.Score -= 45 * math.Abs(ratio-0.3)
		if ramGB > 0 && ratio >= 0.15 {
			r.Reasons = append(r.Reasons, T("fits this machine's memory with room to write"))
		}
	}
	// the document's language among its strongest; breadth
	// counts a little even then, for the next document
	lang := strings.ToLower(strings.Split(docLang, "-")[0])
	if lang != "" && slices.Contains(m.Languages, lang) {
		r.Score += 14
		r.Reasons = append(r.Reasons, T("strong in your document's language (%s)", lang))
	} else if lang != "" && len(m.Languages) >= 20 {
		r.Score += 4
		r.Reasons = append(r.Reasons, T("broadly multilingual"))
	}
	r.Score += min(float64(len(m.Languages)), 30) / 10
	if s := llmLicenceScore(m.Licence); s > 0 {
		r.Score += s
		r.Reasons = append(r.Reasons, T("permissive licence (%s)", m.Licence))
	} else {
		r.Score += s
	}
	if installed {
		r.Score += 6
		r.Reasons = append(r.Reasons, T("already downloaded"))
	}
	r.Score -= min(float64(m.DownloadBytes)/1e9, 12) * 0.3 // a huge download counts a little against
	if m.Capability == "" {
		r.Score -= 4 // unprobed: the viability check runs when it is first used
	}
	return r
}

// llmRankModels sorts models best fit first for this machine
// and document; ties by name, so the order is stable.
func llmRankModels(models []llmLocalModel, ramGB float64, docLang string) []llmRankedModel {
	return llmRankModelsInstalled(models, ramGB, docLang, llmLocalInstalled)
}

// llmRankModelsInstalled is llmRankModels with what counts as
// already downloaded given (nil: nothing is, as the pure
// suggestion for a machine size wants).
func llmRankModelsInstalled(models []llmLocalModel, ramGB float64, docLang string, installed func(llmLocalModel) bool) []llmRankedModel {
	out := make([]llmRankedModel, len(models))
	for i, m := range models {
		out[i] = llmScoreModel(m, ramGB, docLang, installed != nil && installed(m))
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Model.Name < out[j].Model.Name
	})
	return out
}

// llmRankedLocalModels is every model Accolade can offer —
// curated, enriched and extended by the cached lookup — ranked
// for this machine and the document's language.
func llmRankedLocalModels(docLang string) []llmRankedModel {
	return llmRankModels(llmAllLocalModels(), llmLocalSystemRAMGB(), docLang)
}

// The online lookup: trusted organisations only, GGUF, a stated
// acceptable licence, one file of a preferred quantisation, a
// size a writer's machine might hold. Anything else Hugging
// Face lists — licence traps, projector and draft files, split
// shards of enormous models — is not offered.
var llmLookupAuthors = []string{"Qwen", "google", "ggml-org", "HuggingFaceTB", "mistralai", "microsoft"}

var llmLookupLicences = map[string]string{
	"apache-2.0": "Apache-2.0",
	"mit":        "MIT",
	"gemma":      "Gemma Terms of Use",
}

const (
	llmLookupMaxBytes  = 20 << 30 // a download a writer might choose
	llmLookupMaxParams = 34.0
	llmLookupTTL       = 7 * 24 * time.Hour
)

// llmLookupCache is the lookup's cache file.
type llmLookupCache struct {
	At     time.Time
	Models []llmLocalModel
}

func llmLookupCachePath() string {
	return filepath.Join(llmLocalDir(), "model-lookup.json")
}

// llmLookupCached reads the cache, stale or not; ok is false
// without one.
func llmLookupCached() (llmLookupCache, bool) {
	b, err := os.ReadFile(llmLookupCachePath())
	if err != nil {
		return llmLookupCache{}, false
	}
	var c llmLookupCache
	if json.Unmarshal(b, &c) != nil {
		return llmLookupCache{}, false
	}
	return c, true
}

// llmLookupStale reports whether the cached lookup is old
// enough to refresh (or there is none).
func llmLookupStale() bool {
	c, ok := llmLookupCached()
	return !ok || time.Since(c.At) > llmLookupTTL
}

var llmAllModelsCache struct {
	sync.Mutex
	models []llmLocalModel
}

// llmResetModelCache forgets the merged list (a lookup landed,
// or a test moved the config folder).
func llmResetModelCache() {
	llmAllModelsCache.Lock()
	llmAllModelsCache.models = nil
	llmAllModelsCache.Unlock()
}

// llmAllLocalModels is the curated catalogue enriched by the
// cached lookup (fresh sizes and download counts for the same
// repo and file) plus the models the lookup found that the
// catalogue does not hold. Without a cache it is the catalogue
// as written: the offline floor.
func llmAllLocalModels() []llmLocalModel {
	llmAllModelsCache.Lock()
	defer llmAllModelsCache.Unlock()
	if llmAllModelsCache.models != nil {
		return llmAllModelsCache.models
	}
	out := append([]llmLocalModel{}, llmLocalModels...)
	if c, ok := llmLookupCached(); ok {
		byRepoFile := map[string]int{}
		for i, m := range out {
			byRepoFile[m.Repo+"/"+m.File] = i
		}
		for _, m := range c.Models {
			if i, seen := byRepoFile[m.Repo+"/"+m.File]; seen {
				if m.DownloadBytes > 0 {
					out[i].DownloadBytes = m.DownloadBytes
				}
				out[i].Downloads = m.Downloads
				continue
			}
			if _, seen := llmLocalModelByID(m.ID); seen {
				continue
			}
			out = append(out, m)
		}
	}
	llmAllModelsCache.models = out
	return out
}

// llmLocalModelByIDAll is llmLocalModelByID over every model
// offered, the lookup's included.
func llmLocalModelByIDAll(id string) (llmLocalModel, bool) {
	for _, m := range llmAllLocalModels() {
		if m.ID == id {
			return m, true
		}
	}
	return llmLocalModel{}, false
}

// hfModel is the slice of Hugging Face's model API the lookup
// reads.
type hfModel struct {
	ID        string          `json:"id"`
	Gated     json.RawMessage `json:"gated"` // false, or "manual"/"auto": a gated repo 401s on download
	Downloads int64           `json:"downloads"`
	Tags      []string        `json:"tags"` // the search listing carries the licence here, not in cardData
	CardData  struct {
		License  string          `json:"license"`
		Language json.RawMessage `json:"language"`
	} `json:"cardData"`
	Siblings []struct {
		Name string `json:"rfilename"`
		Size int64  `json:"size"`
	} `json:"siblings"`
}

var llmParamsRe = regexp.MustCompile(`(?i)(?:^|[-_/])e?(\d+(?:\.\d+)?)b(?:[-_/]|$)`)

// llmModelFromHF turns one Hugging Face listing into an offered
// model, or reports why not by returning ok false: licence
// unstated or unacceptable, no single preferred-quantisation
// file of a holdable size, a projector/draft/embedding file,
// parameters unparseable or enormous.
// llmGatedHF is whether a listing is gated (anything but an
// explicit false): gated repos answer 401 to the download, so
// they are never offered — google's Gemma 3 GGUFs are gated,
// its Gemma 4 ones are not (checked live 2026-12-30).
func llmGatedHF(h hfModel) bool {
	g := strings.TrimSpace(string(h.Gated))
	return g != "" && g != "false" && g != "null"
}

func llmModelFromHF(h hfModel) (llmLocalModel, bool) {
	if llmGatedHF(h) {
		return llmLocalModel{}, false
	}
	licenceID := strings.ToLower(strings.TrimSpace(h.CardData.License))
	if licenceID == "" {
		for _, t := range h.Tags {
			if rest, found := strings.CutPrefix(t, "license:"); found {
				licenceID = strings.ToLower(rest)
			}
		}
	}
	licence, ok := llmLookupLicences[licenceID]
	if !ok {
		return llmLocalModel{}, false
	}
	name := h.ID[strings.LastIndex(h.ID, "/")+1:]
	lower := strings.ToLower(name)
	for _, bad := range []string{"embed", "rerank", "mmproj", "eagle", "dflash", "draft", "vision", "audio", "ocr", "coder"} {
		if strings.Contains(lower, bad) {
			return llmLocalModel{}, false
		}
	}
	pm := llmParamsRe.FindStringSubmatch(name)
	if pm == nil {
		return llmLocalModel{}, false
	}
	params, err := strconv.ParseFloat(pm[1], 64)
	if err != nil || params <= 0 || params > llmLookupMaxParams {
		return llmLocalModel{}, false
	}
	// one file, the preferred quantisation present
	var file string
	var size int64
	for _, want := range []string{"q4_k_m", "q4_0", "mxfp4", "q5_k_m", "q8_0"} {
		for _, s := range h.Siblings {
			lf := strings.ToLower(s.Name)
			if !strings.HasSuffix(lf, ".gguf") || strings.Contains(lf, "mmproj") ||
				strings.Contains(lf, "eagle") || strings.Contains(lf, "dflash") || strings.Contains(lf, "-of-") {
				continue
			}
			if strings.Contains(lf, want) && s.Size > 0 && s.Size <= llmLookupMaxBytes {
				file, size = s.Name, s.Size
				break
			}
		}
		if file != "" {
			break
		}
	}
	if file == "" {
		return llmLocalModel{}, false
	}
	m := llmLocalModel{
		ID:            llmModelSlug(name),
		Name:          strings.TrimSuffix(strings.TrimSuffix(name, "-GGUF"), "-gguf"),
		Params:        pm[1] + "B",
		ParamsB:       params,
		Repo:          h.ID,
		File:          file,
		DownloadBytes: size,
		RAMNeededGB:   float64(size)/1e9*1.35 + 0.7,
		Licence:       licence,
		Downloads:     h.Downloads,
		Online:        true,
		Blurb:         TL("Found by the online lookup; its licence and size are as Hugging Face lists them."),
	}
	if strings.Contains(lower, "instruct") || strings.Contains(lower, "-it") || strings.Contains(lower, "chat") {
		m.Capability = "instruct"
	}
	// languages the card states, when it states any (a string
	// or a list); the curated lists stay the richer source
	var langs []string
	if json.Unmarshal(h.CardData.Language, &langs) != nil {
		var one string
		if json.Unmarshal(h.CardData.Language, &one) == nil && one != "" {
			langs = []string{one}
		}
	}
	for _, l := range langs {
		m.Languages = append(m.Languages, strings.ToLower(strings.Split(l, "-")[0]))
	}
	return m, true
}

// llmModelSlug is a settings-safe id from a repo's name.
func llmModelSlug(name string) string {
	s := strings.ToLower(name)
	s = strings.TrimSuffix(strings.TrimSuffix(s, "-gguf"), "_gguf")
	var b strings.Builder
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteRune('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

// llmLookupModels asks Hugging Face for the trusted
// organisations' GGUF models and caches what may be offered.
// Metadata only: no model is downloaded. An error leaves the
// cache and the curated list as they were.
func llmLookupModels(ctx context.Context) (int, error) {
	var found []llmLocalModel
	seen := map[string]bool{}
	for _, author := range llmLookupAuthors {
		q := url.Values{
			"author":    {author},
			"filter":    {"gguf"},
			"sort":      {"downloads"},
			"direction": {"-1"},
			"limit":     {"40"},
			"full":      {"true"},
		}
		reqCtx, cancel := context.WithTimeout(ctx, llmLocalAPITimeout)
		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet,
			llmLocalHFAPIBase+"/api/models?"+q.Encode(), nil)
		if err != nil {
			cancel()
			return 0, err
		}
		resp, err := llmLocalHTTPClient.Do(req)
		if err != nil {
			cancel()
			return 0, fmt.Errorf("looking up models online: %w", err)
		}
		var listed []hfModel
		derr := json.NewDecoder(resp.Body).Decode(&listed)
		resp.Body.Close()
		cancel()
		if resp.StatusCode != http.StatusOK {
			return 0, fmt.Errorf("looking up models online: Hugging Face answered %s", resp.Status)
		}
		if derr != nil {
			return 0, fmt.Errorf("looking up models online: %w", derr)
		}
		// the search listing has neither file sizes nor (often)
		// the licence: candidates by name and file first, then
		// each one's own listing, bounded per organisation
		asked := 0
		for _, h := range listed {
			if asked >= 12 || !llmModelCandidate(h) {
				continue
			}
			asked++
			detail, err := llmHFModelDetail(ctx, h.ID)
			if err != nil {
				continue // one listing failing does not fail the lookup
			}
			if m, ok := llmModelFromHF(detail); ok && !seen[m.Repo+"/"+m.File] {
				seen[m.Repo+"/"+m.File] = true
				found = append(found, m)
			}
		}
	}
	cache := llmLookupCache{At: time.Now(), Models: found}
	b, err := json.Marshal(cache)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(llmLocalDir(), 0o755); err != nil {
		return 0, err
	}
	if err := writeFileAtomic(llmLookupCachePath(), b); err != nil {
		return 0, err
	}
	llmResetModelCache()
	return len(found), nil
}

// llmProbeLocalIfUnknown runs the viability probe for a model
// whose class the catalogue does not know (one the lookup
// found), once it is running and in the settings, and stores
// the class as the settings' own probe does. Best effort: a
// failed probe leaves it unprobed, treated as instruct.
func llmProbeLocalIfUnknown(ctx context.Context, m llmLocalModel) {
	if m.Capability != "" {
		return
	}
	cfg := llmConfigFrom(GetSettings())
	if cfg.Model != m.ID || !cfg.llmReady() {
		return
	}
	class, err := newLLMClient(cfg).probe(ctx)
	if err != nil || class == "" {
		return
	}
	s := GetSettings()
	s.SetString(llmCapabilityPref, llmCapabilityStore(cfg.Provider, cfg.Model, class))
	_ = s.Save()
}

// llmModelCandidate is the lookup's cheap prefilter on a search
// listing (no sizes there): a name whose parameters parse and
// are holdable, no projector/draft/embedding kind, and a single
// preferred-quantisation file among its siblings. The detail
// listing then decides, licence and size included.
func llmModelCandidate(h hfModel) bool {
	if llmGatedHF(h) {
		return false
	}
	name := h.ID[strings.LastIndex(h.ID, "/")+1:]
	lower := strings.ToLower(name)
	for _, bad := range []string{"embed", "rerank", "mmproj", "eagle", "dflash", "draft", "vision", "audio", "ocr", "coder", "-vl-", "vl-"} {
		if strings.Contains(lower, bad) {
			return false
		}
	}
	pm := llmParamsRe.FindStringSubmatch(name)
	if pm == nil {
		return false
	}
	if params, err := strconv.ParseFloat(pm[1], 64); err != nil || params <= 0 || params > llmLookupMaxParams {
		return false
	}
	for _, s := range h.Siblings {
		lf := strings.ToLower(s.Name)
		if !strings.HasSuffix(lf, ".gguf") || strings.Contains(lf, "mmproj") ||
			strings.Contains(lf, "eagle") || strings.Contains(lf, "dflash") || strings.Contains(lf, "-of-") {
			continue
		}
		for _, want := range []string{"q4_k_m", "q4_0", "mxfp4", "q5_k_m", "q8_0"} {
			if strings.Contains(lf, want) {
				return true
			}
		}
	}
	return false
}

// llmHFModelDetail is one model's own Hugging Face listing,
// with its files' sizes and its card's licence and languages.
func llmHFModelDetail(ctx context.Context, id string) (hfModel, error) {
	reqCtx, cancel := context.WithTimeout(ctx, llmLocalAPITimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet,
		llmLocalHFAPIBase+"/api/models/"+id+"?blobs=true", nil)
	if err != nil {
		return hfModel{}, err
	}
	resp, err := llmLocalHTTPClient.Do(req)
	if err != nil {
		return hfModel{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return hfModel{}, fmt.Errorf("Hugging Face answered %s for %s", resp.Status, id)
	}
	var h hfModel
	err = json.NewDecoder(resp.Body).Decode(&h)
	return h, err
}
