package webapp

import (
	"testing"

	"github.com/dylan/modelhawk-analyzer/analyzer/testutils"
	"github.com/stretchr/testify/suite"
)

type dataTestSuite struct {
	testutils.DBSuite
}

func TestDataHandler(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping database-backed test in short mode")
	}
	suite.Run(t, new(dataTestSuite))
}
