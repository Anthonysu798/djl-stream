package rtmp

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"regexp"
	"strings"

	"github.com/nareix/joy5/format/flv/flvio"
	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/utils"
)

const unknownString = "Unknown"

// maxDescriptionLength is for the names of codecs and of the software.
const maxDescriptionLength = 60

var _getInboundDetailsFromMetadataRE = regexp.MustCompile(`\{(.*?)\}`)

func getInboundDetailsFromMetadata(metadata []interface{}) (models.RTMPStreamMetadata, error) {
	metadataComponentsString := fmt.Sprintf("%+v", metadata)
	if !strings.Contains(metadataComponentsString, "onMetaData") {
		return models.RTMPStreamMetadata{}, errors.New("not an onMetaData message")
	}

	submatchall := _getInboundDetailsFromMetadataRE.FindAllString(metadataComponentsString, 1)

	if len(submatchall) == 0 {
		return models.RTMPStreamMetadata{}, errors.New("unable to parse inbound metadata")
	}

	metadataJSONString := submatchall[0]
	var details models.RTMPStreamMetadata
	err := json.Unmarshal([]byte(metadataJSONString), &details)
	return details, err
}

func getAudioCodec(codec interface{}) string {
	if codec == nil {
		return "No audio"
	}

	codecID, ok := codec.(float64)
	if !ok {
		return codecName(codec)
	}

	switch codecID {
	case flvio.SOUND_MP3:
		return "MP3"
	case flvio.SOUND_AAC:
		return "AAC"
	case flvio.SOUND_SPEEX:
		return "Speex"
	}

	return unknownString
}

func getVideoCodec(codec interface{}) string {
	if codec == nil {
		return unknownString
	}

	codecID, ok := codec.(float64)
	if !ok {
		return codecName(codec)
	}

	switch codecID {
	case flvio.VIDEO_H264:
		return "H.264"
	case flvio.VIDEO_H265:
		return "H.265"
	}

	return unknownString
}

// codecName returns the name that software gives a codec. It can send anything
// there.
func codecName(codec any) string {
	name, ok := codec.(string)
	if !ok || name == "" {
		return unknownString
	}
	return shortened(name)
}

// shortened keeps what software says about itself to a sensible length.
func shortened(text string) string {
	return utils.MakeSafeStringOfLength(text, maxDescriptionLength)
}

// networkOf returns what stands for the address of a connection in a limit. It
// is the /48 for IPv6, which one customer can have all of.
func networkOf(conn net.Conn) string {
	host := hostOf(conn)
	address, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	address = address.Unmap().WithZone("")
	if address.Is4() {
		return address.String()
	}
	return netip.PrefixFrom(address, 48).Masked().String()
}

// streamPath is what the path of every stream begins with. The stream key
// follows.
const streamPath = "/live/"

// streamKeyOf returns the stream key in a path, or nothing.
func streamKeyOf(path string) string {
	streamKey, _ := strings.CutPrefix(path, streamPath)
	if streamKey == path {
		return ""
	}
	return streamKey
}

func secretMatch(configStreamKey string, path string) bool {
	if !strings.HasPrefix(path, streamPath) {
		log.Debug("RTMP path does not start with " + streamPath)
		return false
	}

	streamingKey := path[len(streamPath):]

	matches := subtle.ConstantTimeCompare([]byte(streamingKey), []byte(configStreamKey)) == 1
	return matches
}
