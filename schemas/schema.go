package schemas

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"github.com/santhosh-tekuri/jsonschema/v5"
	"io"
)

//go:embed *.schema.json
var files embed.FS
var compiled = map[string]*jsonschema.Schema{}

func init() {
	for _, name := range []string{"config", "candidate"} {
		b, _ := Raw(name)
		c := jsonschema.NewCompiler()
		if err := c.AddResource(name+".json", bytes.NewReader(b)); err != nil {
			panic(err)
		}
		s, err := c.Compile(name + ".json")
		if err != nil {
			panic(err)
		}
		compiled[name] = s
	}
}
func Raw(name string) ([]byte, error) {
	if name != "config" && name != "candidate" {
		return nil, fmt.Errorf("unknown schema")
	}
	return files.ReadFile(name + ".schema.json")
}
func Validate(name string, data []byte) error {
	var v any
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	if err := d.Decode(&v); err != nil {
		return err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("expected exactly one JSON value")
	}
	s, ok := compiled[name]
	if !ok {
		return fmt.Errorf("unknown schema")
	}
	if err := s.Validate(v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}
