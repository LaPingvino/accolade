// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !(js && wasm)

package main

import "runtime"

// llmLocalSupported: a desktop build can download and run a
// local model on Linux, macOS and Windows. Plan 9 and the rest
// get the graceful message instead (llm_local_ui.go); a
// llama-server the writer installed there is still reachable
// through the llama.cpp provider preset.
var llmLocalSupported = runtime.GOOS == "linux" || runtime.GOOS == "darwin" || runtime.GOOS == "windows"
