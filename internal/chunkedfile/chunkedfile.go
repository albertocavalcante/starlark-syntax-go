// Copyright 2017 The Bazel Authors. All rights reserved.
// Use of this source code is governed by the BSD-style
// license that can be found in the LICENSE file.

// Package chunkedfile provides utilities for testing that source code
// errors are reported in the appropriate places.
package chunkedfile

import (
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

// A Chunk is a portion of a source file with expected errors.
type Chunk struct {
	Source   string
	filename string
	report   Reporter
	wantErrs map[int]*regexp.Regexp
}

// Reporter is implemented by *testing.T.
type Reporter interface {
	Errorf(format string, args ...any)
}

// Read parses a file whose input chunks are separated by "---" lines
// and whose expected errors use `### "regular expression"` markers.
func Read(filename string, report Reporter) (chunks []Chunk) {
	data, err := os.ReadFile(filename)
	if err != nil {
		report.Errorf("%s", err)
		return nil
	}
	lineNumber := 1
	eol := "\n"
	if runtime.GOOS == "windows" {
		eol = "\r\n"
	}

	for _, text := range strings.Split(string(data), eol+"---"+eol) {
		source := strings.Repeat("\n", lineNumber-1) + text
		wantErrs := make(map[int]*regexp.Regexp)
		lines := strings.Split(text, "\n")
		for i := 0; i < len(lines); i, lineNumber = i+1, lineNumber+1 {
			_, after, ok := strings.Cut(lines[i], "###")
			if !ok {
				continue
			}
			rawPattern := strings.TrimSpace(after)
			pattern, err := strconv.Unquote(rawPattern)
			if err != nil {
				report.Errorf("\n%s:%d: not a quoted regexp: %s",
					filename, lineNumber, rawPattern)
				continue
			}
			rx, err := regexp.Compile(pattern)
			if err != nil {
				report.Errorf("\n%s:%d: %v", filename, lineNumber, err)
				continue
			}
			wantErrs[lineNumber] = rx
		}
		lineNumber++
		chunks = append(chunks, Chunk{
			Source:   source,
			filename: filename,
			report:   report,
			wantErrs: wantErrs,
		})
	}
	return chunks
}

// GotError reports an actual error at lineNumber.
func (chunk *Chunk) GotError(lineNumber int, message string) {
	if rx, ok := chunk.wantErrs[lineNumber]; ok {
		delete(chunk.wantErrs, lineNumber)
		if !rx.MatchString(message) {
			chunk.report.Errorf("\n%s:%d: error %q does not match pattern %q",
				chunk.filename, lineNumber, message, rx)
		}
		return
	}
	chunk.report.Errorf("\n%s:%d: unexpected error: %v",
		chunk.filename, lineNumber, message)
}

// Done reports expected errors that were not observed.
func (chunk *Chunk) Done() {
	for lineNumber, rx := range chunk.wantErrs {
		chunk.report.Errorf("\n%s:%d: expected error matching %q",
			chunk.filename, lineNumber, rx)
	}
}
