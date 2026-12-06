// Package audio plays the combat impact sound.
package audio

import (
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"log"

	ebaudio "github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

const (
	impactExt = ".wav"
	// SampleRate is the audio context sample rate.
	SampleRate = 44100
	// ImpactVolume is the playback volume of the impact sound.
	ImpactVolume = 0.5
)

// impactSound is Shapeforms "PUNCH_DESIGNED_LIGHT_78" (Sonniss GDC 2020 Game Audio Bundle).
//
//go:embed sounds/impact.wav
var impactSound []byte

// Impact plays the impact sound. A nil Impact, or one without PCM, is silent.
type Impact struct {
	ctx *ebaudio.Context
	pcm []byte
}

// decodePCM decodes data of the given file extension to 16-bit stereo PCM at SampleRate.
// Empty data yields nil, nil.
func decodePCM(data []byte, ext string) ([]byte, error) {
	if len(data) == 0 {
		return nil, nil
	}
	switch ext {
	case ".wav":
		s, err := wav.DecodeWithSampleRate(SampleRate, bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		return io.ReadAll(s)
	default:
		return nil, fmt.Errorf("audio: unsupported extension %q", ext)
	}
}

// NewImpact decodes the embedded sound. The audio context is created only
// when there is PCM to play, and at most once per process.
func NewImpact() *Impact {
	pcm, err := decodePCM(impactSound, impactExt)
	if err != nil {
		log.Printf("impact sound disabled: %v", err)
		return &Impact{}
	}
	if len(pcm) == 0 {
		return &Impact{}
	}
	return &Impact{ctx: ebaudio.NewContext(SampleRate), pcm: pcm}
}

// Play plays the impact sound once.
func (i *Impact) Play() {
	if i == nil || i.ctx == nil || len(i.pcm) == 0 {
		return
	}
	p := i.ctx.NewPlayerFromBytes(i.pcm)
	p.SetVolume(ImpactVolume)
	p.Play()
}
