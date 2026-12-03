// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sync"

	"fyne.io/fyne/v2"
)

type Settings struct {
	mu    sync.RWMutex
	data  map[string]interface{}
	dirty bool
}

func NewSettings() *Settings {
	s := &Settings{
		data:  make(map[string]interface{}),
		dirty: false,
	}

	s.loadDefaults()
	s.load()

	return s
}

func (s *Settings) loadDefaults() {
	defaults := map[string]interface{}{
		// Theme settings
		"theme":         "system",
		"theme-variant": "system", // light or dark: the system's, or one (themes.go)

		// the interface's language: "" for the system's (i18n.go)
		uiLanguagePref: "",

		// Editor settings
		"font-family":       "monospace",
		"font-size":         12,
		"auto-indent":       true,
		"show-line-numbers": false,

		// Writer or Production (role.go): what the window shows
		rolePref: defaultRole,
		// Flexible or Rigid (versions_style.go): how versions and revisions work
		revisionStylePref: defaultStyle,

		// Window settings
		"toolbar-visible":   true,
		"look":              defaultLook, // "ribbon" or "menus" (ribbon.go)
		"statusbar-visible": true,
		tipsPref:            true, // the status bar's tips (tips.go)

		// Editor behavior
		"auto-save":          true,
		"auto-save-interval": 30, // seconds

		// Export settings
		"export-format":          "PDF",
		"script-format":          "default", // a Lexington preset (script_format.go)
		"script-language":        "en",      // of new scripts: their scene headings (language.go)
		"export-directory":       "",
		citeLibraryPref:          "", // a Markdown document's library when it names none (citations.go)
		"include-title-page":     true,
		"export-colors":          false,  // headings in their notes' colors
		"export-color-style":     "line", // and how (export_dialog.go's colorStyles)
		"export-color-block":     false,  // a marker, background or text color over the whole block
		"export-color-tint":      false,  // a line's block tinted
		"export-color-patterns":  false,  // a line's bar patterned, for color blindness
		"export-pagination":      "",     // page breaks: Lexington's (export_pagination.go)
		"page-size":              "",     // the script format's (Page Setup: pagesetup.go)
		"export-template":        "",     // FDX's and LaTeX's: Lexington's
		"export-revised-only":    false,  // PDF: the revised pages only
		"markdown-page-size":     "",     // a Markdown document's paper: A4 in Word, ODT and PDF, the printer's when printed
		"markdown-title-page":    false,
		"markdown-preview-pages": false, // the Live Preview shows the PDF's pages (md_pdf.go)

		"your-name":           "", // what others sharing a script see (changes.go); "" the login's
		"auto-close-brackets": true,
		"editor-keys":         "standard", // or vim, helix (vim.go)

		// Fountain-specific settings
		"fountain-scene-numbers": false,
		// a locked script's new scenes: 10A after 10, or A11 before 11
		// (production.go, lex.NumberStyle)
		"scene-number-style": "10A",
		// revision marks (revisions.go): the current revision's ("last")
		// or every issue's in its colour ("all"); a changed page's header
		// ({set}, {date}) and the date's layout (Go's)
		"revision-marks":  "last",
		"revision-header": "{set} Revision – {date}",
		"revision-date":   "02/01/06",
		// the export's revisions (PDF, FDX): the marks, the pages on
		// their set's paper
		"export-revisions":    true,
		"export-page-colours": false,
		// the scenes' (CONTINUED) and CONTINUED: in the PDF (lockedpages.go;
		// a page lock keeps its own)
		"export-continueds":        false,
		"export-storyboard-frames": false,
		// the page's header and footer for a script without its own,
		// Highland's way ({{HEADER: …}}: pagesetup.go); "" none
		"page-header": "",
		"page-footer": "",
		// the report Production > Reports… shows first (reports.go)
		"report-kind": "scenes",

		// suggestions from the source while writing (suggest.go)
		"suggest-from-source": true,
	}

	for key, value := range defaults {
		s.data[key] = value
	}
}

// retiredSettings are settings that went: taken out of a settings file
// that has them.
var retiredSettings = []string{
	"next-passage-inserts", // Next Source Passage started a scene (before Adapt…, 2026-11-22)
}

func (s *Settings) load() {
	configFile := filepath.Join(getConfigDir(), "settings.json")

	file, err := os.Open(configFile)
	if err != nil {
		// Settings file doesn't exist, use defaults
		log.Printf("Settings file not found, using defaults: %v", err)
		return
	}
	defer file.Close()

	var loadedData map[string]interface{}
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&loadedData); err != nil {
		log.Printf("Error decoding settings: %v", err)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Merge loaded data with defaults
	for key, value := range loadedData {
		s.data[key] = value
	}
	// gone settings: Next Source Passage only moves now, Adapt… writes
	// (adapt_dialog.go)
	for _, key := range retiredSettings {
		if _, ok := s.data[key]; ok {
			delete(s.data, key)
			s.dirty = true
		}
	}
	// a user from before the role: as their settings show (role.go)
	if _, ok := loadedData[rolePref]; !ok {
		s.data[rolePref] = migratedRole(loadedData, readSmall)
		s.dirty = true
	}
	// a user from before the styles: as their role says, once (versions_style.go)
	if _, ok := loadedData[revisionStylePref]; !ok {
		role, _ := s.data[rolePref].(string)
		s.data[revisionStylePref] = migratedStyle(role)
		s.dirty = true
	}

	log.Println("Settings loaded successfully")
}

func (s *Settings) save() error {
	if !s.dirty {
		return nil
	}

	configFile := filepath.Join(getConfigDir(), "settings.json")

	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(configFile), 0755); err != nil {
		return err
	}

	s.mu.RLock()
	data := make(map[string]interface{})
	for k, v := range s.data {
		data[k] = v
	}
	s.mu.RUnlock()

	// written whole or not at all: a crash halfway would leave broken
	// JSON, and every setting would be back to its default
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFileAtomic(configFile, append(b, '\n')); err != nil {
		return err
	}

	s.dirty = false
	log.Println("Settings saved successfully")
	return nil
}

func (s *Settings) Save() error {
	return s.save()
}

// get is a setting's value as it is kept (nil if none).
func (s *Settings) get(key string) any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data[key]
}

// String settings
// set sets key to v, whatever its kind (Preferences' changed fields).
func (s *Settings) set(key string, v any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = v
	s.dirty = true
}

func (s *Settings) GetString(key string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if value, exists := s.data[key]; exists {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return ""
}

func (s *Settings) SetString(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = value
	s.dirty = true
}

// Boolean settings
func (s *Settings) GetBoolean(key string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if value, exists := s.data[key]; exists {
		if b, ok := value.(bool); ok {
			return b
		}
	}
	return false
}

func (s *Settings) SetBoolean(key string, value bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = value
	s.dirty = true
}

// Integer settings
func (s *Settings) GetInt(key string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if value, exists := s.data[key]; exists {
		// Handle both int and float64 (JSON unmarshaling)
		switch v := value.(type) {
		case int:
			return v
		case float64:
			return int(v)
		}
	}
	return 0
}

func (s *Settings) SetInt(key string, value int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = value
	s.dirty = true
}

// Float settings
func (s *Settings) GetFloat(key string) float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if value, exists := s.data[key]; exists {
		if f, ok := value.(float64); ok {
			return f
		}
		if i, ok := value.(int); ok {
			return float64(i)
		}
	}
	return 0.0
}

func (s *Settings) SetFloat(key string, value float64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = value
	s.dirty = true
}

// String slice settings
func (s *Settings) GetStringSlice(key string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if value, exists := s.data[key]; exists {
		if slice, ok := value.([]interface{}); ok {
			result := make([]string, len(slice))
			for i, v := range slice {
				if str, ok := v.(string); ok {
					result[i] = str
				}
			}
			return result
		}
		if slice, ok := value.([]string); ok {
			return slice
		}
	}
	return []string{}
}

func (s *Settings) SetStringSlice(key string, value []string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = value
	s.dirty = true
}

// Recent files management
func (s *Settings) AddRecentFile(filePath string) {
	recentFiles := s.GetStringSlice("recent-files")
	maxRecent := s.GetInt("max-recent-files")

	// Remove if already exists
	for i, file := range recentFiles {
		if file == filePath {
			recentFiles = append(recentFiles[:i], recentFiles[i+1:]...)
			break
		}
	}

	// Add to beginning
	recentFiles = append([]string{filePath}, recentFiles...)

	// Limit to max items
	if len(recentFiles) > maxRecent {
		recentFiles = recentFiles[:maxRecent]
	}

	s.SetStringSlice("recent-files", recentFiles)
}

func (s *Settings) GetRecentFiles() []string {
	files := s.GetStringSlice("recent-files")

	// Filter out files that no longer exist
	validFiles := make([]string, 0, len(files))
	for _, file := range files {
		if _, err := os.Stat(file); err == nil {
			validFiles = append(validFiles, file)
		}
	}

	// Update the list if it changed
	if len(validFiles) != len(files) {
		s.SetStringSlice("recent-files", validFiles)
	}

	return validFiles
}

func (s *Settings) ClearRecentFiles() {
	s.SetStringSlice("recent-files", []string{})
}

// Window state management
func (s *Settings) SaveWindowState(size fyne.Size, position fyne.Position, maximized bool) {
	s.SetInt("window-width", int(size.Width))
	s.SetInt("window-height", int(size.Height))
	s.SetBoolean("window-maximized", maximized)
}

func (s *Settings) GetWindowState() (fyne.Size, fyne.Position, bool) {
	width := s.GetInt("window-width")
	height := s.GetInt("window-height")
	maximized := s.GetBoolean("window-maximized")

	if width <= 0 {
		width = 1000
	}
	if height <= 0 {
		height = 600
	}

	size := fyne.NewSize(float32(width), float32(height))
	position := fyne.NewPos(0, 0) // Let the OS decide

	return size, position, maximized
}

// Reset settings to defaults
func (s *Settings) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data = make(map[string]interface{})
	s.loadDefaults()
	s.dirty = true
}

func (s *Settings) ResetKey(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Create a temporary settings object to get the default value
	temp := &Settings{data: make(map[string]interface{})}
	temp.loadDefaults()

	if defaultValue, exists := temp.data[key]; exists {
		s.data[key] = defaultValue
		s.dirty = true
	}
}

// Check if key exists
func (s *Settings) HasKey(key string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	_, exists := s.data[key]
	return exists
}

// Get all keys
func (s *Settings) GetKeys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	keys := make([]string, 0, len(s.data))
	for key := range s.data {
		keys = append(keys, key)
	}
	return keys
}

// Export settings to file
func (s *Settings) ExportToFile(filePath string) error {
	s.mu.RLock()
	data := make(map[string]interface{})
	for k, v := range s.data {
		data[k] = v
	}
	s.mu.RUnlock()

	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

// Import settings from file
func (s *Settings) ImportFromFile(filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	var importedData map[string]interface{}
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&importedData); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for key, value := range importedData {
		s.data[key] = value
	}
	s.dirty = true

	return nil
}

// Auto-save periodically (call this in a goroutine)
func (s *Settings) AutoSave() {
	if s.dirty {
		if err := s.save(); err != nil {
			log.Printf("Error auto-saving settings: %v", err)
		}
	}
}

// Helper function to ensure config directory exists
func ensureConfigDir() error {
	configDir := getConfigDir()
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return err
	}
	if copied, err := copyLegacySettings(configDir, legacyConfigDir()); err != nil {
		log.Printf("Could not copy settings from %s: %v", legacyConfigDir(), err)
	} else if copied {
		log.Printf("Copied settings from %s", legacyConfigDir())
	}
	return nil
}

// copyLegacySettings copies settings.json from the old directory to dir
// if dir has none yet (on macOS and Windows the settings moved out of
// ~/.config). The old file is left alone.
func copyLegacySettings(dir, legacy string) (bool, error) {
	if filepath.Clean(dir) == filepath.Clean(legacy) {
		return false, nil
	}
	target := filepath.Join(dir, "settings.json")
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		return false, err
	}
	data, err := os.ReadFile(filepath.Join(legacy, "settings.json"))
	if os.IsNotExist(err) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	return true, os.WriteFile(target, data, 0600)
}

// Helper function to get config file path
func getConfigFilePath() string {
	return filepath.Join(getConfigDir(), "settings.json")
}

// Global settings instance
var globalSettings *Settings
var settingsOnce sync.Once

func GetSettings() *Settings {
	settingsOnce.Do(func() {
		if err := ensureConfigDir(); err != nil {
			log.Printf("Warning: Could not create config directory: %v", err)
		}
		globalSettings = NewSettings()
	})
	return globalSettings
}

// Save settings on application exit
func SaveSettingsOnExit() {
	if globalSettings != nil {
		if err := globalSettings.Save(); err != nil {
			log.Printf("Error saving settings on exit: %v", err)
		}
	}
}
