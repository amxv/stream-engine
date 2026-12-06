package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"--version"}, {"schema", "config"}, {"config", "show", "--effective"}} {
		var out bytes.Buffer
		if e := RunWithInput(args, strings.NewReader(""), &out, &out); e != nil || out.Len() == 0 {
			t.Fatal(args, e)
		}
	}
	var out bytes.Buffer
	e := RunWithInput([]string{"explain"}, strings.NewReader(`[{"id":"a","filename":"Example.2024.2160p.IMAX","availability":"ready"}]`), &out, &out)
	var v map[string]any
	if e != nil || json.Unmarshal(out.Bytes(), &v) != nil || v["selectedId"] != "a" {
		t.Fatal(e, out.String())
	}
	for _, args := range [][]string{{"rank"}, {"nonsense"}, {"parse", "--bad"}} {
		if e := RunWithInput(args, strings.NewReader("{}"), &out, &out); !errors.Is(e, ErrInput) {
			t.Fatal(args, e)
		}
	}
}
