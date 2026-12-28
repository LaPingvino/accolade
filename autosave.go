// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"log"
	"os"
	"path/filepath"
	"time"
)

// Auto-save writes the open file a fixed delay after the first unsaved
// change. The delay is not pushed back by further typing, so during a
// long writing streak the file is still saved every interval.

const defaultAutoSaveInterval = 30 * time.Second

func (w *MainWindow) autoSaveInterval() time.Duration {
	if w.autoSaveDelay > 0 {
		return w.autoSaveDelay
	}
	if secs := w.settings.GetInt("auto-save-interval"); secs > 0 {
		return time.Duration(secs) * time.Second
	}
	return defaultAutoSaveInterval
}

// scheduleAutoSave arms the auto-save timer unless it is already pending.
func (w *MainWindow) scheduleAutoSave() {
	if w.currentFile == "" || !w.settings.GetBoolean("auto-save") || w.autoSaveTimer != nil {
		return
	}
	w.autoSaveTimer = w.after(w.autoSaveInterval(), w.autoSaveNow) // stopped with the window (background.go)
}

func (w *MainWindow) autoSaveNow() {
	w.autoSaveTimer = nil
	if !w.hasChanges && !w.unsavedDocs() || w.currentFile == "" || !w.settings.GetBoolean("auto-save") {
		return
	}
	if err := w.storeDocs(); err != nil { // the source in the main editor (document.go)
		w.setStatus(T("Auto-save failed: %s", err.Error()))
		return
	}
	if !w.hasChanges {
		w.setStatus(T("Auto-saved %s", time.Now().Format("15:04")))
		return
	}
	if err := w.saveToFile(w.currentFile); err != nil {
		log.Printf("Auto-save failed: %v", err)
		w.setStatus(T("Auto-save failed: %s", err.Error()))
		return
	}
	w.setStatus(T("Auto-saved %s", time.Now().Format("15:04")))
}

func (w *MainWindow) cancelAutoSave() {
	if w.autoSaveTimer != nil {
		w.autoSaveTimer.Stop()
		w.autoSaveTimer = nil
	}
}

// writeFileAtomic writes data to a temporary file next to path and renames
// it into place, so a crash mid-save never leaves a truncated screenplay.
func writeFileAtomic(path string, data []byte) error {
	// through a symlink: the file it points to, the link stays a link
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	mode := os.FileMode(0644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op once renamed

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), mode); err != nil {
		return err
	}
	return renameBeside(tmp.Name(), path)
}

// renameBeside renames a temporary file to the file it was made next to.
// Plan 9 only renames within a folder, and Go tells that by how the names
// are written: ./.film.tmp and film.fountain have to start the same.
func renameBeside(tmp, path string) error {
	return os.Rename(filepath.Clean(tmp), filepath.Clean(path))
}
