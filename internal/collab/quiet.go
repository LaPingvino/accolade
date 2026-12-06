// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

//go:build !js

package collab

import (
	"io"

	"github.com/pion/logging"
	"github.com/pion/webrtc/v4"
)

// Quiet makes the WebRTC connections log nowhere: in a terminal
// (accolade --tui) their lines, written to stderr, would be drawn over
// the screen. Call it before Join.
func Quiet() {
	f := logging.NewDefaultLoggerFactory()
	f.Writer = io.Discard
	se := webrtc.SettingEngine{LoggerFactory: f}
	newPeerConnection = webrtc.NewAPI(webrtc.WithSettingEngine(se)).NewPeerConnection
}
