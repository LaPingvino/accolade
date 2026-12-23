// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"log"
	"os"
)

// The key log (ACCOLADE_DEBUG_KEYS): every key, character and shortcut as
// it reaches Accolade, to see where a shortcut is lost (Joop, on the
// kiosk: the chords did nothing, Alt's key tips worked). =1 logs to the
// standard error; any other value is a file to append to.
var keyLog = openKeyLog(os.Getenv("ACCOLADE_DEBUG_KEYS"))

func openKeyLog(to string) *log.Logger {
	switch to {
	case "", "0":
		return nil
	case "1":
		return log.New(os.Stderr, "keys: ", log.Ltime|log.Lmicroseconds)
	}
	f, err := os.OpenFile(to, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Printf("ACCOLADE_DEBUG_KEYS: %v", err)
		return log.New(os.Stderr, "keys: ", log.Ltime|log.Lmicroseconds)
	}
	return log.New(f, "keys: ", log.Ltime|log.Lmicroseconds)
}

// logKey writes a line to the key log, if it is on.
func logKey(format string, args ...any) {
	if keyLog != nil {
		keyLog.Printf(format, args...)
	}
}
