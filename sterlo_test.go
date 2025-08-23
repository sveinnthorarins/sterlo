package sterlo

import (
	"bytes"
	"fmt"
	"log/slog"
	"os"
	"testing"
)

var (
	buffer bytes.Buffer
)

func TestMain(m *testing.M) {
	slog.SetDefault(slog.New(slog.NewTextHandler(&buffer, &slog.HandlerOptions{
		AddSource: false,
		Level:     slog.LevelInfo,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			// remove the automatic time attribute so we can more easily verify log lines
			if a.Key == "time" {
				return slog.Group("")
			}
			return a
		},
	})))

	os.Exit(m.Run())
}

func TestNewError(t *testing.T) {
	se := NewError("new1", slog.Int("num", 1))

	ie, ok := se.(*intError)
	if !ok {
		t.Fatal("returned error is not a sterlo intError")
	}

	if ie.message != "new1" || se.Error() != "new1" {
		t.Fatal("returned error has incorrect message")
	}

	if len(ie.attributes) != 1 || len(se.Attributes()) != 1 {
		t.Fatal("returned error has incorrect attribute count")
	}
}

func TestNewErrorWrap(t *testing.T) {
	se := NewError("new1", slog.Int("1", 1))
	se2 := NewErrorWrap(se, "new2", slog.Int("2", 2))

	ie, ok := se2.(*intError)
	if !ok {
		t.Fatal("returned error is not a sterlo intError")
	}

	if ie.message != "new2: new1" || se2.Error() != "new2: new1" {
		t.Fatal("returned error has incorrect message")
	}

	if len(ie.attributes) != 2 || len(se2.Attributes()) != 2 {
		t.Fatal("returned error has incorrect attribute count")
	}
}

func TestNewErrorWrapSimple(t *testing.T) {
	se := NewError("new1", slog.Int("1", 1))
	se2 := NewErrorWrapSimple(se, "new2", slog.Int("2", 2))

	ie, ok := se2.(*intError)
	if !ok {
		t.Fatal("returned error is not a sterlo intError")
	}

	if ie.message != "new2" || se2.Error() != "new2" {
		t.Fatal("returned error has incorrect message")
	}

	if len(ie.attributes) != 1 || len(se2.Attributes()) != 1 {
		t.Fatal("returned error has incorrect attribute count")
	}
}

func TestLog(t *testing.T) {
	se := NewError("new1", slog.Int("1", 1))
	se2 := NewErrorWrap(se, "new2", slog.Int("2", 2))
	se3 := NewErrorWrapSimple(se2, "new3", slog.Int("3", 3))

	Log(slog.LevelInfo, se2)
	logstring := buffer.String()
	buffer.Reset()

	if logstring != "level=INFO msg=\"new2: new1\" 2=2 1=1\n" {
		t.Fatal("logged data of se2 is not as expected")
	}

	Log(slog.LevelError, se3)
	logstring = buffer.String()
	buffer.Reset()

	if logstring != "level=ERROR msg=new3 3=3\n" {
		t.Fatal("logged data of se3 is not as expected")
	}

	Log(slog.LevelWarn, fmt.Errorf("normal: %w", se3))
	logstring = buffer.String()
	buffer.Reset()

	if logstring != "level=WARN msg=\"normal: new3\" 3=3\n" {
		t.Fatal("logged data of se3 is not as expected")
	}
}
