// Copyright (c) 2026 John Dewey

// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to
// deal in the Software without restriction, including without limitation the
// rights to use, copy, modify, merge, publish, distribute, sublicense, and/or
// sell copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:

// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.

// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING
// FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER
// DEALINGS IN THE SOFTWARE.

package main

import (
	"bytes"
	"os"
	"testing"

	"github.com/stretchr/testify/suite"
)

type MainTestSuite struct {
	suite.Suite
}

func (s *MainTestSuite) TestMain() {
	tests := []struct {
		name     string
		setup    func()
		wantCode int
		wantOut  string
	}{
		{
			name:  "when the repository has no known list, it has no known break",
			setup: func() {},
		},
		{
			name: "when the known list does not match the tree, it exits 1",
			setup: func() {
				s.Require().NoError(os.WriteFile(knownFile, []byte("message p_test.go 1\n"), 0o600))
			},
			wantCode: 1,
			wantOut:  "p_test.go has no custom message, and .testshape-known.txt holds 1: remove its line",
		},
		{
			name:     "when the known list cannot be read, it exits 1",
			setup:    func() { s.Require().NoError(os.Mkdir(knownFile, 0o700)) },
			wantCode: 1,
			wantOut:  "testshape: read .testshape-known.txt",
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			s.T().Chdir(s.T().TempDir())
			tc.setup()
			got := -1
			var buf bytes.Buffer
			oldExit, oldOut := exit, out
			exit = func(code int) { got = code }
			out = &buf
			s.T().Cleanup(func() { exit, out = oldExit, oldOut })

			main()

			s.Equal(tc.wantCode, got)
			s.Contains(buf.String(), tc.wantOut)
		})
	}
}

func TestMainTestSuite(
	t *testing.T,
) {
	suite.Run(t, new(MainTestSuite))
}
