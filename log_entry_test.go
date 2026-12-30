// Copyright (c) Open Wander contributors.
// SPDX-License-Identifier: MPL-2.0

package plugin

import (
	"os/exec"
	"strings"
	"testing"

	hclog "github.com/hashicorp/go-hclog"
)

func TestParseJSON_ReservedKeys(t *testing.T) {
	valid := `{"@message":"hi","@level":"info","@timestamp":"2023-05-09T19:36:37.000000Z","k":1}`
	entry, err := parseJSON([]byte(valid))
	if err != nil {
		t.Fatal(err)
	}
	if entry.Message != "hi" || entry.Level != "info" || entry.Timestamp.IsZero() || len(entry.KVPairs) != 1 {
		t.Fatalf("unexpected entry: %+v", entry)
	}

	for _, key := range []string{"@message", "@level", "@timestamp"} {
		for _, value := range []string{`1`, `null`, `true`, `{}`, `[]`} {
			line := `{"` + key + `":` + value + `}`
			if _, err := parseJSON([]byte(line)); err == nil {
				t.Errorf("%s: expected an error", line)
			}
		}
	}
}

func TestClient_logStderr_NotALogEntry(t *testing.T) {
	var out strings.Builder
	c := &Client{
		config: &ClientConfig{Stderr: &strings.Builder{}, Cmd: exec.Command("bad-plugin")},
		logger: hclog.New(&hclog.LoggerOptions{Output: &out, Level: hclog.Trace}),
	}
	c.clientWaitGroup.Add(1)
	c.stderrWaitGroup.Add(1)
	c.logStderr(strings.NewReader("{\"@message\":1}\nafter\n"))

	for _, want := range []string{`{"@message":1}`, "after"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("%q is missing from the log: %s", want, out.String())
		}
	}
}
