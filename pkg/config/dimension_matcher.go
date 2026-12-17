// Copyright The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
package config

import (
	"strings"
	"unicode/utf8"

	"github.com/grafana/regexp"

	"github.com/prometheus-community/yet-another-cloudwatch-exporter/pkg/model"
)

// maxMatcherCaptures is the largest number of named groups a pattern can have
// and still be compiled into a dimensionMatcher.
const maxMatcherCaptures = 8

type nodeKind uint8

const (
	nodeLiteral nodeKind = iota
	// nodeRun is a greedy run of characters out of a set, written as [^x]+, [^x]*, .+ or .*
	nodeRun
	nodeCaptureStart
	nodeCaptureEnd
	nodeStartAnchor
	nodeEndAnchor
)

type matcherNode struct {
	kind    nodeKind
	literal string
	// excluded holds the ASCII characters a nodeRun refuses to consume.
	// A "." run excludes only '\n', just like the regexp package does.
	excluded [128]bool
	// minLen is 1 for a "+" run and 0 for a "*" run.
	minLen int
	// capture is the capture group index of a nodeCaptureStart or nodeCaptureEnd.
	capture int
}

// dimensionMatcher is a compiled form of the small regexp dialect used by
// ServiceConfig.DimensionRegexps. It produces the same result as
// regexp.FindStringSubmatch for the patterns it accepts, but skips the general
// purpose regexp machinery: it only visits an ARN when the pattern's literals
// show up in it, and scans with plain loops.
//
// The dialect it accepts is: literal characters, "^" and "$" at the edges,
// named groups, and greedy runs written as [^x]+, [^x]*, .+ or .*. Anything
// else is rejected by compileDimensionMatcher so that the caller keeps using
// the regexp.
//
// A dimensionMatcher is immutable and safe for concurrent use.
type dimensionMatcher struct {
	nodes         []matcherNode
	captures      int
	anchoredStart bool
	// required lists every literal of the pattern, in order. An ARN that doesn't
	// contain them in this order can't match, which rejects most candidates
	// with a few strings.Index calls.
	required []string
	// startLiteral is the literal a match has to begin with, when there is one.
	startLiteral string
	// leadingRun is the first node that consumes input when it is a run, or -1.
	leadingRun int
	// fallback is the original regexp, used for inputs the matcher doesn't handle.
	fallback *regexp.Regexp
}

var _ model.DimensionMatcher = (*dimensionMatcher)(nil)

// newDimensionMatcher returns a matcher for re. When the pattern uses syntax
// outside what dimensionMatcher supports, it returns re itself.
func newDimensionMatcher(re *regexp.Regexp) model.DimensionMatcher {
	if m := compileDimensionMatcher(re); m != nil {
		return m
	}
	return re
}

// compileDimensionMatcher returns nil when re can't be expressed as a dimensionMatcher.
func compileDimensionMatcher(re *regexp.Regexp) *dimensionMatcher {
	src := re.String()
	m := &dimensionMatcher{fallback: re, leadingRun: -1}

	if strings.HasPrefix(src, "^") {
		m.anchoredStart = true
		m.nodes = append(m.nodes, matcherNode{kind: nodeStartAnchor})
		src = src[1:]
	}

	inGroup := false
	for len(src) > 0 {
		switch {
		case strings.HasPrefix(src, "(?P<"):
			if inGroup || m.captures >= maxMatcherCaptures {
				return nil
			}
			end := strings.IndexByte(src, '>')
			if end < 0 {
				return nil
			}
			inGroup = true
			m.captures++
			m.nodes = append(m.nodes, matcherNode{kind: nodeCaptureStart, capture: m.captures})
			src = src[end+1:]
		case src[0] == ')':
			if !inGroup {
				return nil
			}
			inGroup = false
			m.nodes = append(m.nodes, matcherNode{kind: nodeCaptureEnd, capture: m.captures})
			src = src[1:]
		case src == "$":
			if inGroup {
				return nil
			}
			m.nodes = append(m.nodes, matcherNode{kind: nodeEndAnchor})
			src = ""
		case strings.HasPrefix(src, "[^"):
			end := strings.IndexByte(src, ']')
			if end < 0 || len(src) < end+2 || (src[end+1] != '+' && src[end+1] != '*') {
				return nil
			}
			node := matcherNode{kind: nodeRun}
			for _, c := range []byte(src[2:end]) {
				// '-' would form a range such as [^a-z], which is not supported.
				if c >= utf8.RuneSelf || c == '-' || isPatternMeta(c) {
					return nil
				}
				node.excluded[c] = true
			}
			if src[end+1] == '+' {
				node.minLen = 1
			}
			m.nodes = append(m.nodes, node)
			src = src[end+2:]
		case strings.HasPrefix(src, ".+") || strings.HasPrefix(src, ".*"):
			node := matcherNode{kind: nodeRun}
			node.excluded['\n'] = true
			if src[1] == '+' {
				node.minLen = 1
			}
			m.nodes = append(m.nodes, node)
			src = src[2:]
		default:
			c := src[0]
			if c >= utf8.RuneSelf || isPatternMeta(c) {
				return nil
			}
			last := len(m.nodes) - 1
			if last >= 0 && m.nodes[last].kind == nodeLiteral {
				m.nodes[last].literal += string(c)
			} else {
				m.nodes = append(m.nodes, matcherNode{kind: nodeLiteral, literal: string(c)})
			}
			src = src[1:]
		}
	}
	if inGroup || m.captures == 0 {
		return nil
	}

	for _, n := range m.nodes {
		if n.kind == nodeLiteral {
			m.required = append(m.required, n.literal)
		}
	}
	for i, n := range m.nodes {
		if n.kind == nodeCaptureStart || n.kind == nodeStartAnchor {
			continue
		}
		switch n.kind {
		case nodeLiteral:
			m.startLiteral = n.literal
		case nodeRun:
			m.leadingRun = i
		case nodeCaptureStart, nodeCaptureEnd, nodeStartAnchor, nodeEndAnchor:
		}
		break
	}

	return m
}

// isPatternMeta reports whether c has a special meaning in a regexp.
func isPatternMeta(c byte) bool {
	return strings.IndexByte(`\.+*?()|[]{}^$`, c) >= 0
}

// FindStringSubmatch has the same contract as regexp.Regexp.FindStringSubmatch:
// it returns the whole match followed by one entry per named group, or nil.
func (m *dimensionMatcher) FindStringSubmatch(s string) []string {
	// Positions are tracked in bytes, which is only equivalent to the regexp's
	// rune based view for valid UTF-8.
	if !utf8.ValidString(s) {
		return m.fallback.FindStringSubmatch(s)
	}

	// Cheap rejection: every literal has to be present, in order.
	from, first := 0, 0
	for n, lit := range m.required {
		i := strings.Index(s[from:], lit)
		if i < 0 {
			return nil
		}
		if n == 0 {
			first = i
		}
		from += i + len(lit)
	}

	st := matchState{
		m:      m,
		s:      s,
		budget: 32 * (len(s) + len(m.nodes)),
	}

	switch {
	case m.anchoredStart:
		st.try(0)
	case m.startLiteral != "":
		// the first required literal is the start literal, and its first
		// occurrence is already known
		for pos := first; !st.matched; {
			i := strings.Index(s[pos:], m.startLiteral)
			if i < 0 {
				break
			}
			if st.try(pos + i) {
				break
			}
			if st.exhausted {
				break
			}
			pos += i + 1
		}
	default:
		for pos := 0; pos <= len(s) && !st.matched && !st.exhausted; pos++ {
			if pos < len(s) && !utf8.RuneStart(s[pos]) {
				continue
			}
			if st.try(pos) {
				break
			}
			// Starting anywhere else inside the run that opens the pattern can only
			// reach ends the attempt above has already tried, so skip past it.
			if m.leadingRun >= 0 {
				pos = runLimit(&m.nodes[m.leadingRun], s, pos)
			}
		}
	}

	if st.exhausted {
		return m.fallback.FindStringSubmatch(s)
	}
	if !st.matched {
		return nil
	}

	out := make([]string, m.captures+1)
	out[0] = s[st.start:st.end]
	for i := 1; i <= m.captures; i++ {
		out[i] = s[st.caps[2*i]:st.caps[2*i+1]]
	}
	return out
}

// matchState carries the mutable parts of one FindStringSubmatch call.
type matchState struct {
	m *dimensionMatcher
	s string
	// caps holds start and end offsets of each group, group 0 unused.
	caps       [2 * (maxMatcherCaptures + 1)]int
	start, end int
	matched    bool
	// budget bounds the work done, so that backtracking can't go quadratic
	// or worse on odd inputs. When it runs out, the regexp takes over.
	budget    int
	exhausted bool
}

func (st *matchState) try(start int) bool {
	st.start = start
	if st.step(0, start) {
		st.matched = true
		return true
	}
	return false
}

// step matches nodes[idx:] at pos, trying longer runs first like a greedy regexp.
func (st *matchState) step(idx, pos int) bool {
	for {
		if st.budget--; st.budget < 0 {
			st.exhausted = true
			return false
		}
		if idx == len(st.m.nodes) {
			st.end = pos
			return true
		}
		n := &st.m.nodes[idx]
		switch n.kind {
		case nodeStartAnchor:
			if pos != 0 {
				return false
			}
		case nodeEndAnchor:
			if pos != len(st.s) {
				return false
			}
		case nodeCaptureStart:
			st.caps[2*n.capture] = pos
		case nodeCaptureEnd:
			st.caps[2*n.capture+1] = pos
		case nodeLiteral:
			if !strings.HasPrefix(st.s[pos:], n.literal) {
				return false
			}
			pos += len(n.literal)
		case nodeRun:
			limit := runLimit(n, st.s, pos)
			if limit-pos < n.minLen {
				return false
			}
			next := idx + 1
			for end := limit; end >= pos+n.minLen; end-- {
				if end < len(st.s) && !utf8.RuneStart(st.s[end]) {
					continue
				}
				if !st.canFollow(next, end) {
					continue
				}
				if st.step(next, end) {
					return true
				}
				if st.exhausted {
					return false
				}
			}
			return false
		}
		idx++
	}
}

// canFollow is a quick check on whether the node at idx, skipping capture
// markers, has any chance to match at pos. It prunes the backtracking loop of runs.
func (st *matchState) canFollow(idx, pos int) bool {
	for ; idx < len(st.m.nodes); idx++ {
		n := &st.m.nodes[idx]
		switch n.kind {
		case nodeCaptureStart, nodeCaptureEnd:
			continue
		case nodeLiteral:
			return strings.HasPrefix(st.s[pos:], n.literal)
		case nodeEndAnchor:
			return pos == len(st.s)
		case nodeRun, nodeStartAnchor:
			return true
		}
	}
	return true
}

// runLimit returns the end of the longest run of n's characters starting at pos.
func runLimit(n *matcherNode, s string, pos int) int {
	for pos < len(s) {
		c := s[pos]
		if c < utf8.RuneSelf && n.excluded[c] {
			break
		}
		pos++
	}
	return pos
}
