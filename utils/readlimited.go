package utils

import (
	"fmt"
	"io"
)

// MaxResponseBytes is enough for the small documents that other servers answer
// with: WebFinger, NodeInfo, IndieAuth and the like.
const MaxResponseBytes = 1 << 20 // 1 MiB

// ReadLimited reads all of r, and fails once it holds more than maxBytes. For
// the body of a response that is the size after decompression, which is what
// takes up memory.
func ReadLimited(r io.Reader, maxBytes int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("the response is larger than %d bytes", maxBytes)
	}
	return data, nil
}
