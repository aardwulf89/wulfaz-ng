package audio

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
)

// toneWav builds a 100ms 440Hz 16-bit stereo 44100Hz WAV.
func toneWav() []byte {
	const rate = 44100
	n := rate / 10
	var data bytes.Buffer
	for i := 0; i < n; i++ {
		s := int16(math.Sin(2*math.Pi*440*float64(i)/rate) * 16000)
		_ = binary.Write(&data, binary.LittleEndian, s)
		_ = binary.Write(&data, binary.LittleEndian, s)
	}
	var b bytes.Buffer
	b.WriteString("RIFF")
	_ = binary.Write(&b, binary.LittleEndian, uint32(36+data.Len()))
	b.WriteString("WAVEfmt ")
	_ = binary.Write(&b, binary.LittleEndian, uint32(16))
	_ = binary.Write(&b, binary.LittleEndian, uint16(1))
	_ = binary.Write(&b, binary.LittleEndian, uint16(2))
	_ = binary.Write(&b, binary.LittleEndian, uint32(rate))
	_ = binary.Write(&b, binary.LittleEndian, uint32(rate*4))
	_ = binary.Write(&b, binary.LittleEndian, uint16(4))
	_ = binary.Write(&b, binary.LittleEndian, uint16(16))
	b.WriteString("data")
	_ = binary.Write(&b, binary.LittleEndian, uint32(data.Len()))
	b.Write(data.Bytes())
	return b.Bytes()
}

func TestDecodePCM_EmptyIsSilent(t *testing.T) {
	pcm, err := decodePCM(nil, ".wav")
	if pcm != nil || err != nil {
		t.Fatalf("got %v, %v; want nil, nil", pcm, err)
	}
}

func TestDecodePCM_WavTone(t *testing.T) {
	pcm, err := decodePCM(toneWav(), ".wav")
	if err != nil {
		t.Fatal(err)
	}
	if len(pcm) == 0 {
		t.Fatal("empty pcm")
	}
}

func TestDecodePCM_UnknownExt(t *testing.T) {
	if _, err := decodePCM([]byte{1, 2, 3}, ".flac"); err == nil {
		t.Fatal("expected error")
	}
}

func TestEmbeddedImpact_Decodes(t *testing.T) {
	pcm, err := decodePCM(impactSound, impactExt)
	if err != nil {
		t.Fatalf("embedded impact sound: %v", err)
	}
	if len(pcm) == 0 {
		t.Fatal("embedded impact sound decoded to no PCM")
	}
}

func TestImpactPlay_NilSafe(t *testing.T) {
	(*Impact)(nil).Play()
	(&Impact{}).Play()
}
