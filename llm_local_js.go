// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build js && wasm

package main

// llmLocalSupported: the web version cannot download or run a
// model — a browser tab has no processes to start. The dialog
// says so and points at a local server (Ollama, llama.cpp) on
// the writer's machine through the provider presets instead.
const llmLocalSupported = false
