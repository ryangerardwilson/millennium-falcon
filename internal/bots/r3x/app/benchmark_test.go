package app

import (
	"testing"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/r3x/library"
)

type discardWatchers struct{}

func (discardWatchers) Publish([]byte) {}
func (discardWatchers) Watching() bool { return true }

// BenchmarkServedPublish measures per-frame marshaling and watcher publish
// overhead against the declared 20 FPS (<= 50 ms/frame) budget (PF-1, PF-6).
func BenchmarkServedPublish(b *testing.B) {
	m := model{
		playlists: []library.Playlist{{Name: "synth"}},
		tracks: []library.Track{
			{Name: "01.mp3", Path: "/music/synth/01.mp3"},
		},
	}
	s := served{model: m, out: discardWatchers{}}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.out.Publish(s.model.frameLine())
	}
}
