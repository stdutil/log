package log

import (
	"testing"
)

func TestAddAppMsg(t *testing.T) {
	// Add without prefix
	l := Log{}
	l.AddAppMsg("ERR: This is an error message!")

	// Add with prefix
	l.Prefix = "MESSAGE"
	l.AddAppMsg("ERR: This is an error message that has prefix!")
	t.Logf("HasError: %t, Message: %s", l.HasErrors(), l.ToString())
}

func TestParseMsg(t *testing.T) {
	var li LogInfo

	li = ToLogInfo("ERR: This is a message with a log type")
	t.Logf("Type: %s, Prefix: %s, Message: %s\n", li.Type, li.Prefix, li.Message)

	li = ToLogInfo("ERR[PREFIX]: This is a message with a log type and a prefix")
	t.Logf("Type: %s, Prefix: %s, Message: %s\n", li.Type, li.Prefix, li.Message)

	li = ToLogInfo("[PREFIX]: This is a message with no log type but has a prefix")
	t.Logf("Type: %s, Prefix: %s, Message: %s\n", li.Type, li.Prefix, li.Message)

	li = ToLogInfo("WRN: 系統日誌 This is a message with a log type along with a UTF8 character")
	t.Logf("Type: %s, Prefix: %s, Message: %s\n", li.Type, li.Prefix, li.Message)

	li = ToLogInfo("WRN[記錄]: 系統日誌 This is a message with a log type and a prefix")
	t.Logf("Type: %s, Prefix: %s, Message: %s\n", li.Type, li.Prefix, li.Message)

	li = ToLogInfo("[記錄]: 系統日誌 This is a message with no log type but has a prefix")
	t.Logf("Type: %s, Prefix: %s, Message: %s\n", li.Type, li.Prefix, li.Message)

	li = ToLogInfo(`WRN[🇵🇭]: 系統日誌 This is a message with a log type and a prefix`)
	t.Logf("Type: %s, Prefix: %s, Message: %s\n", li.Type, li.Prefix, li.Message)
}
