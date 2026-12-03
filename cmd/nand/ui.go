package main

import (
	"fmt"
	"io"

	"github.com/Gatumbac/nand"
)

const (
	ansiReset  = "\033[0m"
	ansiDim    = "\033[2m"
	ansiCyan   = "\033[36m"
	ansiYellow = "\033[33m"
	ansiRed    = "\033[31m"
	ansiBold   = "\033[1m"
)

type multiTracer struct {
	tracers []nand.Tracer
}

func newMultiTracer(tracers ...nand.Tracer) nand.Tracer {
	active := make([]nand.Tracer, 0, len(tracers))
	for _, t := range tracers {
		if t != nil {
			active = append(active, t)
		}
	}
	if len(active) == 0 {
		return nil
	}
	if len(active) == 1 {
		return active[0]
	}
	return &multiTracer{tracers: active}
}

func (m *multiTracer) WriteEvent(event nand.TraceEvent) error {
	var firstErr error
	for _, t := range m.tracers {
		if err := t.WriteEvent(event); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

type uiTracer struct {
	out io.Writer
}

func newUITracer(out io.Writer) *uiTracer {
	return &uiTracer{out: out}
}

func (u *uiTracer) WriteEvent(event nand.TraceEvent) error {
	switch event.Type {
	case "tool_call":
		return u.writeToolEvent(event)
	case "compaction":
		_, err := fmt.Fprintf(u.out, "  %s⟳ %s%s\n", ansiYellow, event.Detail, ansiReset)
		return err
	default:
		return nil
	}
}

func (u *uiTracer) writeToolEvent(event nand.TraceEvent) error {
	if event.Allowed != nil && !*event.Allowed {
		_, err := fmt.Fprintf(u.out, "  %s✗ %s (%s)%s\n", ansiRed, event.ToolName, event.Detail, ansiReset)
		return err
	}
	if event.Detail != "" {
		_, err := fmt.Fprintf(u.out, "  %s✗ %s (%dms): %s%s\n", ansiRed, event.ToolName, event.DurationMS, event.Detail, ansiReset)
		return err
	}
	suffix := ""
	if event.Truncated {
		suffix = fmt.Sprintf(" %s[truncated]%s", ansiYellow, ansiReset)
	}
	_, err := fmt.Fprintf(u.out, "  %s→ %s%s %s(%dms)%s%s\n",
		ansiCyan, event.ToolName, ansiReset,
		ansiDim, event.DurationMS, ansiReset,
		suffix,
	)
	return err
}
