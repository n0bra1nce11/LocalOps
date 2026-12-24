package services

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"regexp"
)

type ServiceLogs struct {
	Scope     string `json:"scope"`
	Name      string `json:"name"`
	Text      string `json:"text"`
	Truncated bool   `json:"truncated"`
}

type JournalReader struct {
	Run func(context.Context, []string) (string, bool, error)
}

var journalServiceName = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.@:-]{0,127}\.service$`)

func ValidJournalTarget(scope, name string) bool {
	return (scope == "user" || scope == "system") && journalServiceName.MatchString(name)
}

func NewJournalReader() JournalReader { return JournalReader{Run: runJournal} }

func (r JournalReader) Read(ctx context.Context, scope, name string) (ServiceLogs, error) {
	if !ValidJournalTarget(scope, name) || r.Run == nil {
		return ServiceLogs{}, errors.New("invalid journal target")
	}
	args := []string{"--no-pager", "--quiet", "--output=short-iso", "--lines=200"}
	if scope == "user" {
		args = append(args, "--user")
	}
	args = append(args, "--unit="+name)
	text, truncated, err := r.Run(ctx, args)
	if err != nil {
		return ServiceLogs{}, err
	}
	const maxText = 64 << 10
	if len(text) > maxText {
		text = text[:maxText]
		truncated = true
	}
	return ServiceLogs{Scope: scope, Name: name, Text: text, Truncated: truncated}, nil
}

type cappedWriter struct {
	data      []byte
	truncated bool
}

func (w *cappedWriter) Write(p []byte) (int, error) {
	const maxText = 64 << 10
	remaining := maxText - len(w.data)
	if len(p) > remaining {
		w.data = append(w.data, p[:remaining]...)
		w.truncated = true
		return remaining, io.ErrShortWrite
	}
	w.data = append(w.data, p...)
	return len(p), nil
}

func runJournal(ctx context.Context, args []string) (string, bool, error) {
	cmd := exec.CommandContext(ctx, "/usr/bin/journalctl", args...)
	writer := &cappedWriter{}
	cmd.Stdout = writer
	cmd.Stderr = io.Discard
	err := cmd.Run()
	if ctx.Err() != nil {
		return "", false, ctx.Err()
	}
	if err != nil && !writer.truncated {
		return "", false, err
	}
	return string(writer.data), writer.truncated, nil
}
