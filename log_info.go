package log

import "strings"

type LogInfo struct {
	Type    LogType
	Prefix  string
	Message string
}

// ToString returns the formatted log message,
// including the log type and prefix, when applicable.
func (lni *LogInfo) ToString() string {
	td := ""
	if lni.Type != App {
		td += string(lni.Type)
	}
	if lni.Prefix != "" {
		td += "[" + lni.Prefix + "]"
	}
	if td != "" {
		td += DelimMsgType
	}
	return td + lni.Message
}

// ToStringRaw returns the original message
// without the log type and prefix.
func (lni *LogInfo) ToStringRaw() string {
	return lni.Message
}

// ToLogInfo parses a log message to convert to log info
func ToLogInfo(msg string) LogInfo {
	raw := LogInfo{
		Type:    App,
		Message: msg,
	}

	lt := App
	prefix := ""
	rest := msg

	// Identify the log type.
	if len(rest) >= 3 {
		switch rest[:3] {
		case "INF":
			lt = Info
		case "WRN":
			lt = Warn
		case "ERR":
			lt = Error
		case "FTL":
			lt = Fatal
		case "SUC":
			lt = Success
		}

		if lt != App {
			rest = rest[3:]
		}
	}

	// Extract the optional prefix.
	if strings.HasPrefix(rest, "[") {
		pfx, tail, found := strings.Cut(rest[1:], "]")
		if !found {
			return raw
		}

		prefix = pfx
		rest = tail
	} else if lt == App {
		return raw
	}

	// Validate and remove the message delimiter.
	message, found := strings.CutPrefix(rest, DelimMsgType)
	if !found {
		return raw
	}

	return LogInfo{
		Type:    lt,
		Prefix:  prefix,
		Message: message,
	}
}
