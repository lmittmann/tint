package tint_test

import (
	"bytes"
	"errors"
	"log/slog"
	"testing"

	"github.com/lmittmann/tint"
)

type failingTextMarshaler struct{}

func (failingTextMarshaler) MarshalText() ([]byte, error) {
	return []byte("partial"), errors.New("marshal failed")
}

func TestTextMarshalerError(t *testing.T) {
	replace := drop(slog.TimeKey, slog.LevelKey, slog.MessageKey)
	for _, tt := range []struct {
		name string
		log  func(*slog.Logger)
	}{
		{"record", func(l *slog.Logger) {
			l.Info("", "bad", failingTextMarshaler{}, "next", "ok")
		}},
		{"with", func(l *slog.Logger) {
			l.With("bad", failingTextMarshaler{}).Info("", "next", "ok")
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var got, want bytes.Buffer
			tt.log(slog.New(slog.NewTextHandler(&want, &slog.HandlerOptions{ReplaceAttr: replace})))
			tt.log(slog.New(tint.NewTextHandler(&got, &tint.Options{NoColor: true, ReplaceAttr: replace})))
			if got.String() != want.String() {
				t.Errorf("got %q; want %q", got.String(), want.String())
			}
		})
	}
}
