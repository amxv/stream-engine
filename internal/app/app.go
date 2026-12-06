package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/amxv/stream-engine/internal/autoupdate"
	"github.com/amxv/stream-engine/internal/buildinfo"
	"github.com/amxv/stream-engine/internal/upgrade"
	"github.com/amxv/stream-engine/pkg/engine"
	"github.com/amxv/stream-engine/pkg/server"
	"github.com/amxv/stream-engine/schemas"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

var ErrInput = errors.New("invalid input")

func invalid(e error) error { return fmt.Errorf("%w: %v", ErrInput, e) }

const help = `stream-engine — deterministic stream ranking

Usage:
  stream-engine schema config|candidate
  stream-engine config validate|show [--effective] [--config FILE]
  stream-engine parse|rank|explain [--json] [--config FILE]
  stream-engine serve [--config FILE] [--listen 127.0.0.1:8787]
  stream-engine --version
  stream-engine upgrade [--check]
  stream-engine auto-update on|off|status

JSON commands accept stdin and emit stdout; exit 2 on invalid input.
The server reads STREAM_UPSTREAMS, STREAM_FEED_TOKEN, STREAM_API_TOKEN
and STREAM_CONFIG_JSON. Non-loopback serving requires private mode tokens.
`

func Run(args []string, stdout, stderr io.Writer) error {
	return RunWithInput(args, os.Stdin, stdout, stderr)
}
func RunWithInput(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		_, err := fmt.Fprint(stdout, help)
		return err
	}
	if args[0] == "--version" {
		_, err := fmt.Fprintln(stdout, "stream-engine", buildinfo.CurrentVersion())
		return err
	}
	if args[0] == "upgrade" {
		return upgrade.Run(args[1:], stdout)
	}
	if args[0] == "auto-update" {
		return autoupdate.Run(args[1:], stdout)
	}
	cmd := args[0]
	path := ""
	listen := "127.0.0.1:8787"
	pos := []string{}
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--help", "-h":
			_, err := fmt.Fprint(stdout, help)
			return err
		case "--json", "--effective":
		case "--config", "--listen":
			flag := args[i]
			i++
			if i >= len(args) {
				return invalid(fmt.Errorf("%s requires a value", flag))
			}
			if flag == "--config" {
				path = args[i]
			} else if cmd == "serve" {
				listen = args[i]
			} else {
				return invalid(fmt.Errorf("--listen only for serve"))
			}
		default:
			if strings.HasPrefix(args[i], "-") {
				return invalid(fmt.Errorf("unknown flag %s", args[i]))
			}
			pos = append(pos, args[i])
		}
	}
	write := func(v any) error { e := json.NewEncoder(stdout); e.SetIndent("", "  "); return e.Encode(v) }
	if cmd == "schema" {
		if len(pos) != 1 {
			return invalid(fmt.Errorf("schema config|candidate"))
		}
		b, e := schemas.Raw(pos[0])
		if e != nil {
			return invalid(e)
		}
		_, e = stdout.Write(b)
		return e
	}
	c := engine.Defaults()
	if path != "" {
		b, e := os.ReadFile(path)
		if e != nil {
			return invalid(e)
		}
		c, e = engine.ParseConfig(b)
		if e != nil {
			return invalid(e)
		}
	}
	if cmd == "config" && len(pos) == 1 {
		switch pos[0] {
		case "validate":
			return write(map[string]any{"valid": true, "config": c})
		case "show":
			return write(c)
		}
	}
	if cmd == "serve" && len(pos) == 0 {
		host, _, err := net.SplitHostPort(listen)
		if err != nil {
			return invalid(err)
		}
		local := host == "localhost" || net.ParseIP(host) != nil && net.ParseIP(host).IsLoopback()
		h, err := server.FromEnv(!local)
		if err != nil {
			return invalid(err)
		}
		if path != "" {
			h.Config = c
		}
		fmt.Fprintln(stderr, "Stream Engine listening on", listen)
		return (&http.Server{Addr: listen, Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 30 * time.Second}).ListenAndServe()
	}
	if len(pos) != 0 || (cmd != "parse" && cmd != "rank" && cmd != "explain") {
		return invalid(fmt.Errorf("unknown command; see --help"))
	}
	b, err := io.ReadAll(io.LimitReader(stdin, 2_000_001))
	if err != nil {
		return err
	}
	if len(b) > 2_000_000 {
		return invalid(fmt.Errorf("input too large"))
	}
	if cmd == "parse" {
		v, e := engine.ParseCandidate(b)
		if e != nil {
			return invalid(e)
		}
		return write(engine.Normalize(v))
	}
	cs, err := engine.ParseCandidates(b)
	if err != nil {
		return invalid(err)
	}
	r := engine.Rank(cs, c)
	if cmd == "explain" {
		return write(engine.Explain(r))
	}
	return write(engine.WithStreams(r))
}
