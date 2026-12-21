// Copyright (c) 2026 Olbutov Aleksandr
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package test

import (
	"os"
	"slices"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestMRGate(t *testing.T) {
	data, err := os.ReadFile("../.github/workflows/mr-gate.yml")
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		On struct {
			PullRequest struct {
				Branches []string
			} `yaml:"pull_request"`
		}
		Jobs map[string]struct {
			AllowFailure bool `yaml:"continue-on-error"`
			Steps        []struct {
				AllowFailure bool `yaml:"continue-on-error"`
			}
		}
	}
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	for _, branch := range []string{"master", "develop"} {
		if !slices.Contains(workflow.On.PullRequest.Branches, branch) {
			t.Errorf("missing pull request target %q", branch)
		}
	}
	for _, name := range []string{"analysis", "linting-and-spec", "api-diff", "build-and-test"} {
		job := workflow.Jobs[name]
		if len(job.Steps) == 0 || job.AllowFailure {
			t.Errorf("missing or optional gate %q", name)
		}
		for i, step := range job.Steps {
			if step.AllowFailure {
				t.Errorf("%s step %d allows failure", name, i+1)
			}
		}
	}
}
