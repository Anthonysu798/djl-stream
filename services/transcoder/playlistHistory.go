package transcoder

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	tagSequence              = "#EXT-X-MEDIA-SEQUENCE:"
	tagDiscontinuitySequence = "#EXT-X-DISCONTINUITY-SEQUENCE:"
	tagTargetDuration        = "#EXT-X-TARGETDURATION:"
	tagDiscontinuity         = "#EXT-X-DISCONTINUITY"
)

// segmentTags are the playlist tags that belong to the segment after them.
var segmentTags = []string{"#EXTINF:", "#EXT-X-PROGRAM-DATE-TIME:", "#EXT-X-BYTERANGE:"}

// playlist is a variant playlist split into its segments.
type playlist struct {
	// header holds the lines before the first segment, without the three
	// numbers below.
	header                []string
	sequence              int
	discontinuitySequence int
	targetDuration        int
	segments              []playlistSegment
}

type playlistSegment struct {
	// lines are the tags and the address of the segment, without a
	// discontinuity tag.
	lines []string
	// discontinuity tells whether this segment starts a new timeline.
	discontinuity bool
}

func parsePlaylist(content string) playlist {
	var p playlist
	var segment playlistSegment

	for line := range strings.Lines(content) {
		line = strings.TrimSpace(line)
		switch {
		case line == "":
		case line == tagDiscontinuity:
			segment.discontinuity = true
		case strings.HasPrefix(line, tagSequence):
			p.sequence = playlistNumber(line)
		case strings.HasPrefix(line, tagDiscontinuitySequence):
			p.discontinuitySequence = playlistNumber(line)
		case strings.HasPrefix(line, tagTargetDuration):
			p.targetDuration = playlistNumber(line)
		case !strings.HasPrefix(line, "#"):
			segment.lines = append(segment.lines, line)
			p.segments = append(p.segments, segment)
			segment = playlistSegment{}
		case len(segment.lines) > 0 || isSegmentTag(line):
			segment.lines = append(segment.lines, line)
		default:
			p.header = append(p.header, line)
		}
	}
	return p
}

func playlistNumber(line string) int {
	_, value, _ := strings.Cut(line, ":")
	number, _ := strconv.Atoi(value)
	return number
}

func isSegmentTag(line string) bool {
	for _, tag := range segmentTags {
		if strings.HasPrefix(line, tag) {
			return true
		}
	}
	return false
}

func (p playlist) String() string {
	var b strings.Builder
	for _, line := range p.header {
		fmt.Fprintln(&b, line)
	}
	fmt.Fprintf(&b, "%s%d\n", tagTargetDuration, p.targetDuration)
	fmt.Fprintf(&b, "%s%d\n", tagSequence, p.sequence)
	fmt.Fprintf(&b, "%s%d\n", tagDiscontinuitySequence, p.discontinuitySequence)
	for _, segment := range p.segments {
		if segment.discontinuity {
			fmt.Fprintln(&b, tagDiscontinuity)
		}
		for _, line := range segment.lines {
			fmt.Fprintln(&b, line)
		}
	}
	return b.String()
}

// continueWith returns the playlist that players see when next, written by a
// new transcoder that counts from zero, carries this one on.
//
// Players only accept an update whose numbers go on from what they had. The
// last segments of the earlier transcoder stay in the list for as long as there
// is room for them, up to size segments.
func (p playlist) continueWith(next playlist, size int) playlist {
	result := next
	result.targetDuration = max(p.targetDuration, next.targetDuration)
	result.segments = nil

	// A list that no longer starts with the first segment of the new
	// transcoder is full, so there is no room for older ones.
	started := next.sequence > 0
	keep := 0
	if !started {
		keep = min(max(size-len(next.segments), 0), len(p.segments))
	}
	dropped := p.segments[:len(p.segments)-keep]
	kept := p.segments[len(p.segments)-keep:]

	result.sequence = p.sequence + len(dropped) + next.sequence
	result.discontinuitySequence = p.discontinuitySequence + next.discontinuitySequence
	for _, segment := range dropped {
		if segment.discontinuity {
			result.discontinuitySequence++
		}
	}

	result.segments = append(result.segments, kept...)
	result.segments = append(result.segments, next.segments...)
	if started {
		// The change to the new transcoder has left the list.
		result.discontinuitySequence++
	} else if len(next.segments) > 0 {
		result.segments[keep].discontinuity = true
	}
	return result
}
