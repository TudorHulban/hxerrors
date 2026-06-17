package hxerrors_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	goerrors "github.com/tudorhulban/hxerrors"
)

func TestError(t *testing.T) {
	require.Error(t,
		goerrors.ErrUnknownValue,
	)
}
