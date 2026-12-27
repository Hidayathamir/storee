package logkit

import (
	"context"
	"encoding/json"

	"github.com/Hidayathamir/storee/pkg/caller"
	"github.com/sirupsen/logrus"
)

func LogMw(ctx context.Context, fields logrus.Fields, err error) {
	level, errMsg := GetLevelAndErrMsg(err)

	fileLine, funcName := caller.Info(caller.WithSkip(1))

	safe := logrus.Fields{}
	for _, key := range []string{"id", "user_id", "image_id", "count", "total", "limit", "offset"} {
		switch value := fields[key].(type) {
		case int, int32, int64, uint, uint32, uint64:
			safe[key] = value
		}
	}
	Logger.WithContext(ctx).WithFields(logrus.Fields{
		"fields": safe,
		"err":    errMsg,
		"source": fileLine,
	}).Log(level, funcName)
}

func GetLevelAndErrMsg(err error) (logrus.Level, string) {
	level := logrus.DebugLevel
	errMsg := ""
	if err != nil {
		level = logrus.ErrorLevel
		errMsg = "operation failed"
	}
	return level, errMsg
}

var limitChar = 10000

func LimitJSON(v any) any {
	jsonByte, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	jsonStr := string(jsonByte)
	if len(jsonStr) > limitChar {
		jsonStr = jsonStr[:limitChar] + "..."
		return jsonStr
	}
	return v
}
