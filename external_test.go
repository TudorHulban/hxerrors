package goerrors_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	goerrors "github.com/tudorhulban/go-errors"
)

func TestError(t *testing.T) {
	require.Error(t,
		goerrors.ErrUnknownValue,
	)
}
