// (st)ructured (er)rors and (lo)gging
package sterlo

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"runtime"
	"strings"
)

/* source output setting */

type SourceOutput uint

const (
	SourceOutputNone            SourceOutput = 0
	SourceOutputWholeStack      SourceOutput = 1
	SourceOutputCallingFunction SourceOutput = 2
)

var (
	// by default no source output
	sterloSourceOutput SourceOutput = 0
	// by default only levels above info level will log source
	sterloSourceMinLevel = slog.LevelInfo + 1
)

func SetSourceOutput(value SourceOutput) {
	sterloSourceOutput = value
}

func SetSourceMinLevel(level slog.Level) {
	sterloSourceMinLevel = level
}

/* structured error interface */

type Error interface {
	Attributes() []any
	Error() string
	Source() slog.Attr
	Unwrap() error
}

/* internal structured error struct */

type intError struct {
	attributes  []any
	message     string
	sourceTrace []string
	wrapped     error
}

func (se *intError) Attributes() []any {
	return se.attributes
}

func (se *intError) Error() string {
	return se.message
}

func (se *intError) Source() slog.Attr {
	var attr slog.Attr

	if len(se.sourceTrace) == 0 {
		return slog.Group("") // best to represent empty attr as empty group
	}

	switch sterloSourceOutput {
	case SourceOutputNone:
		attr = slog.Group("") // best to represent empty attr as empty group
	case SourceOutputWholeStack:
		attr = slog.Any("source", se.sourceTrace)
	case SourceOutputCallingFunction:
		attr = slog.String("source", se.sourceTrace[0])
	}

	return attr
}

func (se *intError) Unwrap() error {
	return se.wrapped
}

/* Error constructors */

func NewError(message string, attributes ...slog.Attr) Error {
	var st []string
	if sterloSourceOutput != SourceOutputNone {
		st = getStacktrace()
	}

	return &intError{
		attributes:  packSlice(attributes),
		message:     message,
		sourceTrace: st,
		wrapped:     nil,
	}
}

func NewErrorWrap(err error, message string, attributes ...slog.Attr) Error {
	if err == nil {
		return NewError(message, attributes...)
	}

	wrAttr, src := unwrap(err)

	attr := packSlice(attributes)
	attr = append(attr, wrAttr...)

	wrMsg := err.Error()
	msg := message

	if wrMsg != "" {
		if msg != "" {
			msg += ": "
		}

		msg += wrMsg
	}

	if sterloSourceOutput != SourceOutputNone && len(src) == 0 {
		src = getStacktrace()
	}

	return &intError{
		attributes:  attr,
		message:     msg,
		sourceTrace: src,
		wrapped:     err,
	}
}

// when you want to wrap a sterlo error but not include its properties (message, attributes, stacktrace).
// i haven't used this often, but can be handy when you need the wrap chain for a specific error,
// so it can be unwrapped and checked later, for example io.EOF or some http error.
func NewErrorWrapSimple(err error, message string, attributes ...slog.Attr) Error {
	var st []string
	if sterloSourceOutput != SourceOutputNone {
		st = getStacktrace()
	}

	return &intError{
		attributes:  packSlice(attributes),
		message:     message,
		sourceTrace: st,
		wrapped:     err,
	}
}

/* structured error logging writer */

type intWriter struct {
	attributes []any
	level      slog.Level
}

// will write message p using slog with the level and
// attributes given to this writer upon construction
//
// always returns n = len(p) and err = nil
func (w *intWriter) Write(p []byte) (n int, err error) {
	msg := string(p)
	slog.Log(context.Background(), w.level, msg, w.attributes...)

	return len(msg), nil
}

func NewWriter(level slog.Level, attributes ...any) io.Writer {
	return &intWriter{
		attributes: attributes,
		level:      level,
	}
}

/* public log functions */

func Log(level slog.Level, err Error) {
	args := err.Attributes()
	if sterloSourceOutput != SourceOutputNone && sterloSourceMinLevel <= level {
		args = append(args, err.Source())
	}

	slog.Log(context.Background(), level, err.Error(), args...)
}

func LogContext(ctx context.Context, level slog.Level, err Error) {
	args := err.Attributes()
	if sterloSourceOutput != SourceOutputNone && sterloSourceMinLevel <= level {
		args = append(args, err.Source())
	}

	slog.Log(ctx, level, err.Error(), args...)
}

/* helper functions */

func getStacktrace() []string {
	pcs := make([]uintptr, 32)
	n := runtime.Callers(3, pcs)
	pcs = pcs[:n]
	frames := runtime.CallersFrames(pcs)
	trace := make([]string, 0, n)

	// Note: On the last iteration, frames.Next() returns false, with a valid
	// frame, but we ignore this frame. The last frame is a runtime frame which
	// adds noise, since it's only either runtime.main or runtime.goexit.
	// Additionally break upon seeing f.Function be under runtime (sometimes
	// runtime.goexit is the last frame and runtime.main the second last).
	for f, more := frames.Next(); more; f, more = frames.Next() {
		if strings.HasPrefix(f.Function, "runtime") {
			break
		}

		trace = append(trace, fmt.Sprintf("%s %s:%d", f.Function, filepath.Base(f.File), f.Line))
	}

	return trace
}

func packSlice[S ~[]E, E any](slice S) []any {
	packed := make([]any, len(slice))
	for i, v := range slice {
		packed[i] = v
	}

	return packed
}

func unwrap(err error) (attributes []any, sourceTrace []string) {
	for err != nil {
		// if err is our internal error type, get its values and break
		se, ok := err.(*intError) //nolint:errorlint
		if ok {
			attributes = append(attributes, se.attributes...)
			sourceTrace = se.sourceTrace

			err = nil // safe to end here, since serr's properties should include everything from its own wrapped errors
		} else {
			err = errors.Unwrap(err)
		}
	}

	return attributes, sourceTrace
}
