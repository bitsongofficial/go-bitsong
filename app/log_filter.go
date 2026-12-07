package app

import "cosmossdk.io/log"

const wasmTxContractsMissingMsg = "cannot get tx contracts from context"

type warnFilterLogger struct {
	log.Logger
	dropped string
}

// NewWarnFilterLogger returns a logger that drops warnings whose message equals dropped.
func NewWarnFilterLogger(logger log.Logger, dropped string) log.Logger {
	return warnFilterLogger{Logger: logger, dropped: dropped}
}

func (l warnFilterLogger) Warn(msg string, keyVals ...any) {
	if msg == l.dropped {
		return
	}
	l.Logger.Warn(msg, keyVals...)
}

func (l warnFilterLogger) With(keyVals ...any) log.Logger {
	return warnFilterLogger{Logger: l.Logger.With(keyVals...), dropped: l.dropped}
}
