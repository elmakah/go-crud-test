//go:build integration
// +build integration

package tests

import (
	"testing"
)


func TestIntegrationPlaceholder(t *testing.T) {
	t.Skip("run with: go test -tags=integration ./tests (requires DB + setup)")
}

