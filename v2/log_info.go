package log

import "strings"

// LogType
type LogType string
type LogMedia int8
type FontFormat uint16

type LogInfo struct {
	Type    LogType
	Format  FontFormat
	Prefix  string
	Message string
	Media   LogMedia
}

// Formats
const (
	FormatNone      FontFormat = 0
	FormatBold      FontFormat = 1 << iota // 1  -> 0001
	FormatItalic                           // 2  -> 0010
	FormatUnderline                        // 4  -> 0100
)

// LogType constants
const (
	Info    LogType = "INF"
	Warn    LogType = "WRN"
	Error   LogType = "ERR"
	Fatal   LogType = "FTL"
	Success LogType = "SUC"
	App     LogType = ""
)

const (
	escStart string = "\033["
	escEnd   string = "m"
	rst      string = "0"
	fmtBold  string = "1"
	fmtItal  string = "3"
	fmtUndr  string = "4"
	errClr   string = "91"
	ftlClr   string = "31"
	infClr   string = "96"
	wrnClr   string = "33"
	sucClr   string = "32"
)

const (
	MediaConsole LogMedia = iota
	MediaWeb
)

// String returns the formatted log message.
func (lni LogInfo) String() string {
	var sb strings.Builder

	isConsole := lni.Media == MediaConsole
	color := ""

	switch lni.Type {
	case Error:
		color = errClr
	case Fatal:
		color = ftlClr
	case Warn:
		color = wrnClr
	case Info:
		color = infClr
	case Success:
		color = sucClr
	}

	// Log type.
	if lni.Type != App {
		if isConsole && color != "" {
			sb.WriteString(sgr(color))
		}

		sb.WriteString(string(lni.Type))

		if isConsole && color != "" {
			sb.WriteString(sgr(rst))
		}
	}

	// Optional prefix, regardless of log type.
	if lni.Prefix != "" {
		sb.WriteString("[")
		sb.WriteString(lni.Prefix)
		sb.WriteString("]")
	}

	// Message delimiter.
	if lni.Type != App || lni.Prefix != "" {
		sb.WriteString(": ")
	}

	// Font formatting.
	var codes []string

	if isConsole {
		if lni.Format.Has(FormatBold) {
			codes = append(codes, fmtBold)
		}
		if lni.Format.Has(FormatItalic) {
			codes = append(codes, fmtItal)
		}
		if lni.Format.Has(FormatUnderline) {
			codes = append(codes, fmtUndr)
		}

		if len(codes) > 0 {
			sb.WriteString(sgr(codes...))
		}
	}

	// Message.
	sb.WriteString(lni.Message)

	// Reset only when font formatting was applied.
	if len(codes) > 0 {
		sb.WriteString(sgr(rst))
	}

	return sb.String()
}

// StringRaw returns the messages without any prefix or formatting
func (lni LogInfo) StringRaw() string {
	return lni.Message
}

func (f FontFormat) Has(flag FontFormat) bool {
	return f&flag != 0
}

func sgr(codes ...string) string {
	if len(codes) == 0 {
		return escStart + escEnd // ESC[m
	}
	return escStart + strings.Join(codes, ";") + escEnd
}

func ToLogInfo(msg string, media LogMedia) LogInfo {
	raw := LogInfo{
		Type:    App,
		Media:   media,
		Message: msg,
	}

	li := raw
	rest := msg

	// Identify the log type, with or without ANSI colors.
	for _, entry := range []struct {
		typ LogType
		clr string
	}{
		{Info, infClr},
		{Warn, wrnClr},
		{Error, errClr},
		{Fatal, ftlClr},
		{Success, sucClr},
	} {
		header := string(entry.typ)

		if media == MediaConsole {
			styled := sgr(entry.clr) + header + sgr(rst)

			if tail, found := strings.CutPrefix(rest, styled); found {
				li.Type = entry.typ
				rest = tail
				break
			}
		}

		if tail, found := strings.CutPrefix(rest, header); found {
			li.Type = entry.typ
			rest = tail
			break
		}
	}

	// Extract the optional prefix.
	hasPrefix := strings.HasPrefix(rest, "[")

	if hasPrefix {
		pfx, tail, found := strings.Cut(rest[1:], "]")
		if !found {
			return raw
		}

		li.Prefix = pfx
		rest = tail
	}

	// Remove the message delimiter.
	if li.Type != App || hasPrefix {
		tail, found := strings.CutPrefix(rest, ": ")
		if !found {
			return raw
		}

		rest = tail
	}

	// Extract ANSI font formatting.
	if media == MediaConsole &&
		strings.HasPrefix(rest, escStart) &&
		strings.HasSuffix(rest, sgr(rst)) {

		codes, body, found := strings.Cut(
			rest[len(escStart):], escEnd,
		)

		if found {
			format := FormatNone
			valid := true

			for _, code := range strings.Split(codes, ";") {
				switch code {
				case fmtBold:
					format |= FormatBold
				case fmtItal:
					format |= FormatItalic
				case fmtUndr:
					format |= FormatUnderline
				default:
					valid = false
				}
			}

			if valid {
				if message, found := strings.CutSuffix(
					body, sgr(rst),
				); found {
					li.Format = format
					rest = message
				}
			}
		}
	}

	li.Message = rest

	return li
}
