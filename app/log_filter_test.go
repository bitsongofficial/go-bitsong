package app

import (
	"bytes"
	"testing"

	"cosmossdk.io/log"
	"github.com/stretchr/testify/require"
)

func TestWarnFilterLogger(t *testing.T) {
	var buf bytes.Buffer
	logger := NewWarnFilterLogger(log.NewLogger(&buf, log.ColorOption(false)), wasmTxContractsMissingMsg)
	moduleLogger := logger.With("module", "x/wasm")

	moduleLogger.Warn(wasmTxContractsMissingMsg)
	logger.Warn(wasmTxContractsMissingMsg)
	require.Empty(t, buf.String())

	moduleLogger.Warn("other warning")
	moduleLogger.Info(wasmTxContractsMissingMsg)
	require.Contains(t, buf.String(), "other warning")
	require.Contains(t, buf.String(), "INF "+wasmTxContractsMissingMsg)
}
