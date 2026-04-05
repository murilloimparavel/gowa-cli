package whatsapp

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	maxVoiceSize    = 16 * 1024 * 1024 // 16MB
	waveformSamples = 64
)

// AudioInfo holds metadata about an audio file for voice note sending.
type AudioInfo struct {
	Data     []byte
	Mimetype string
	Duration uint32
	Waveform []byte
}

// PrepareVoiceNote reads and prepares an audio file for sending as a PTT voice note.
// Supports .ogg natively. Other formats (.mp3, .wav, .m4a) are converted via ffmpeg if available.
func PrepareVoiceNote(filePath string) (*AudioInfo, error) {
	info, err := os.Stat(filePath)
	if err != nil {
		return nil, fmt.Errorf("checking audio file: %w", err)
	}
	if info.Size() > maxVoiceSize {
		return nil, fmt.Errorf("audio file too large: %dMB (max %dMB)", info.Size()/(1024*1024), maxVoiceSize/(1024*1024))
	}

	ext := strings.ToLower(filepath.Ext(filePath))
	supportedExts := map[string]bool{".ogg": true, ".mp3": true, ".wav": true, ".m4a": true}
	if !supportedExts[ext] {
		return nil, fmt.Errorf("unsupported audio format: %s (supported: .ogg, .mp3, .wav, .m4a)", ext)
	}

	var data []byte
	mimetype := "audio/ogg; codecs=opus"

	if ext == ".ogg" {
		data, err = os.ReadFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("reading audio file: %w", err)
		}
	} else {
		// Convert to OGG/Opus via ffmpeg
		data, err = convertToOGG(filePath)
		if err != nil {
			return nil, fmt.Errorf("converting %s to ogg: %w", ext, err)
		}
	}

	duration := extractOGGDuration(data)
	waveform := generateWaveform(data)

	return &AudioInfo{
		Data:     data,
		Mimetype: mimetype,
		Duration: duration,
		Waveform: waveform,
	}, nil
}

// convertToOGG converts an audio file to OGG/Opus using ffmpeg.
func convertToOGG(inputPath string) ([]byte, error) {
	ffmpegPath, err := exec.LookPath("ffmpeg")
	if err != nil {
		return nil, fmt.Errorf("ffmpeg not found: install ffmpeg for non-ogg audio conversion")
	}

	var buf bytes.Buffer
	cmd := exec.Command(ffmpegPath, "-i", inputPath, "-c:a", "libopus", "-b:a", "64k", "-f", "ogg", "-")
	cmd.Stdout = &buf
	cmd.Stderr = nil // suppress ffmpeg logs

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ffmpeg conversion failed: %w", err)
	}

	if buf.Len() == 0 {
		return nil, fmt.Errorf("ffmpeg produced empty output")
	}

	return buf.Bytes(), nil
}

// extractOGGDuration parses OGG page headers to extract duration in seconds.
// Reads the granule position from the last OGG page.
func extractOGGDuration(data []byte) uint32 {
	if len(data) < 27 {
		return 0
	}

	// OGG pages start with "OggS"
	var lastGranule uint64
	sampleRate := uint64(48000) // Opus default

	for i := 0; i < len(data)-27; {
		if !bytes.Equal(data[i:i+4], []byte("OggS")) {
			i++
			continue
		}

		// Granule position is at offset 6 (8 bytes, little-endian)
		if i+14 <= len(data) {
			granule := binary.LittleEndian.Uint64(data[i+6 : i+14])
			if granule != 0xFFFFFFFFFFFFFFFF {
				lastGranule = granule
			}
		}

		// Number of segments at offset 26
		if i+27 > len(data) {
			break
		}
		numSegments := int(data[i+26])
		if i+27+numSegments > len(data) {
			break
		}

		// Sum segment sizes to find total page size
		pageSize := 27 + numSegments
		for j := 0; j < numSegments; j++ {
			pageSize += int(data[i+27+j])
		}
		i += pageSize
	}

	if lastGranule == 0 || sampleRate == 0 {
		return 0
	}

	return uint32(lastGranule / sampleRate)
}

// generateWaveform creates a 64-byte waveform visualization from audio data.
// Each byte is an amplitude value 0-100.
func generateWaveform(data []byte) []byte {
	if len(data) == 0 {
		return make([]byte, waveformSamples)
	}

	waveform := make([]byte, waveformSamples)
	chunkSize := len(data) / waveformSamples
	if chunkSize == 0 {
		chunkSize = 1
	}

	var maxVal float64
	values := make([]float64, waveformSamples)

	for i := 0; i < waveformSamples; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if end > len(data) {
			end = len(data)
		}

		// Compute RMS-like amplitude from raw bytes
		var sum float64
		for j := start; j < end; j++ {
			// Center byte values around 0 and square them
			v := float64(data[j]) - 128
			sum += v * v
		}
		values[i] = math.Sqrt(sum / float64(end-start))
		if values[i] > maxVal {
			maxVal = values[i]
		}
	}

	// Normalize to 0-100
	if maxVal > 0 {
		for i := range values {
			waveform[i] = byte(values[i] / maxVal * 100)
		}
	}

	return waveform
}
