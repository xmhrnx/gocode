package chat

import "fmt"

// appendReasoningSegments adds reasoning as one row per segment, while
// it streams and after: the text stays where it was drawn, and only the
// growing segment is laid out again.
func appendReasoningSegments(items []item, base item, text string) []item {
	for n, segment := range reasoningSegments(text, streamSegmentSize) {
		it := base
		it.kind, it.text, it.group, it.segment = itemReasoning, segment, base.key, n
		it.key = fmt.Sprintf("%sr%d", base.key, n)
		it.version = len(segment) * 2
		if n == 0 && base.draft {
			it.version++ // the header says "Thinking…" until the reply is done
		}
		items = append(items, it)
	}
	return items
}

// appendStreamSegments adds a streaming reply as one row per segment. A
// segment's version is its length, so only the growing one is redrawn.
func appendStreamSegments(items []item, base item, text string) []item {
	for n, segment := range streamSegments(text, streamSegmentSize) {
		it := base
		it.kind, it.text, it.version = itemText, segment, len(segment)
		it.key = fmt.Sprintf("%ss%d", base.key, n)
		items = append(items, it)
	}
	return items
}
