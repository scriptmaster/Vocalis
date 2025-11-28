package tts

import (
	"bytes"
	"encoding/binary"
	"math"
)

func encodeFloat32ToWAV(samples []float32, sampleRate int) []byte {
	pcm := make([]int16, len(samples))
	for i, s := range samples {
		if s > 1.0 {
			s = 1.0
		} else if s < -1.0 {
			s = -1.0
		}
		pcm[i] = int16(s * math.MaxInt16)
	}
	return encodePCM16ToWAV(pcm, sampleRate)
}

func encodePCM16ToWAV(samples []int16, sampleRate int) []byte {
	var (
		buf        = &bytes.Buffer{}
		numChan    = uint16(1)
		bitsPer    = uint16(16)
		blockAlign = numChan * (bitsPer / 8)
		byteRate   = uint32(sampleRate) * uint32(blockAlign)
	)

	buf.WriteString("RIFF")
	_ = binary.Write(buf, binary.LittleEndian, uint32(0))
	buf.WriteString("WAVE")

	buf.WriteString("fmt ")
	_ = binary.Write(buf, binary.LittleEndian, uint32(16))
	_ = binary.Write(buf, binary.LittleEndian, uint16(1)) // PCM
	_ = binary.Write(buf, binary.LittleEndian, numChan)
	_ = binary.Write(buf, binary.LittleEndian, uint32(sampleRate))
	_ = binary.Write(buf, binary.LittleEndian, byteRate)
	_ = binary.Write(buf, binary.LittleEndian, blockAlign)
	_ = binary.Write(buf, binary.LittleEndian, bitsPer)

	buf.WriteString("data")
	dataSizePos := buf.Len()
	_ = binary.Write(buf, binary.LittleEndian, uint32(0))

	for _, sample := range samples {
		_ = binary.Write(buf, binary.LittleEndian, sample)
	}

	raw := buf.Bytes()
	dataSize := uint32(len(samples) * int(blockAlign))
	binary.LittleEndian.PutUint32(raw[dataSizePos:], dataSize)

	chunkSize := uint32(4 + (8 + 16) + (8 + dataSize))
	binary.LittleEndian.PutUint32(raw[4:], chunkSize)

	return raw
}


