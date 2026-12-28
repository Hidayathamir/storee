package logkit

import (
	"context"
	"encoding/json"

	"github.com/Hidayathamir/storee/pkg/caller"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logrushook"
	"github.com/sirupsen/logrus"
)

func LogMw(ctx context.Context, fields logrus.Fields, err error) {
	level, errMsg := GetLevelAndErrMsg(err)

	fileLine, funcName := caller.Info(caller.WithSkip(1))

	Logger.WithContext(ctx).WithFields(logrus.Fields{
		"fields": logrushook.SafeFields(fields),
		"err":    errMsg,
		"source": fileLine,
	}).Log(level, funcName)
}

func GetLevelAndErrMsg(err error) (logrus.Level, errkit.SafeText) {
	level := logrus.DebugLevel
	errMsg := errkit.SafeText("")
	if err != nil {
		level = logrus.ErrorLevel
		errMsg = errkit.Describe(err)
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
