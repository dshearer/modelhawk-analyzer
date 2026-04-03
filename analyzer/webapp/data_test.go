package webapp

import (
	"bytes"
	"database/sql"
	"io"
	"log"
	"testing"
	"time"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/types"
	"github.com/dylan/modelhawk-analyzer/analyzer/models"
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

func (s *dataTestSuite) TestGetFullConversation_ReturnsLatestChain() {
	ctx := s.T().Context()
	h := NewDataHandler(s.DB, log.New(io.Discard, "", 0))
	now := time.Now().UTC().Truncate(time.Microsecond)

	rootHash := bytes.Repeat([]byte{0x11}, 32)
	midHash := bytes.Repeat([]byte{0x22}, 32)
	leafHash := bytes.Repeat([]byte{0x33}, 32)
	sideHash := bytes.Repeat([]byte{0x44}, 32)

	root := &models.Message{
		Sha256:  rootHash,
		App:     "webapp-test",
		SentAt:  now,
		Content: types.JSON([]byte(`{"role":"user","content":"root"}`)),
	}
	s.Require().NoError(root.Insert(ctx, s.DB, boil.Infer()))

	mid := &models.Message{
		Sha256:       midHash,
		App:          "webapp-test",
		SentAt:       now.Add(1 * time.Second),
		Content:      types.JSON([]byte(`{"role":"assistant","content":"mid"}`)),
		ParentSha256: null.BytesFrom(rootHash),
	}
	s.Require().NoError(mid.Insert(ctx, s.DB, boil.Infer()))

	leaf := &models.Message{
		Sha256:       leafHash,
		App:          "webapp-test",
		SentAt:       now.Add(2 * time.Second),
		Content:      types.JSON([]byte(`{"role":"user","content":"leaf"}`)),
		ParentSha256: null.BytesFrom(midHash),
	}
	s.Require().NoError(leaf.Insert(ctx, s.DB, boil.Infer()))

	// This message shares a parent with leaf but is not on the latest chain.
	side := &models.Message{
		Sha256:       sideHash,
		App:          "webapp-test",
		SentAt:       now.Add(3 * time.Second),
		Content:      types.JSON([]byte(`{"role":"assistant","content":"side"}`)),
		ParentSha256: null.BytesFrom(midHash),
	}
	s.Require().NoError(side.Insert(ctx, s.DB, boil.Infer()))

	conv := &models.Conversation{
		App:                 "webapp-test",
		LatestMessageSha256: leafHash,
	}
	s.Require().NoError(conv.Insert(ctx, s.DB, boil.Infer()))

	fetchedConv, messages, err := h.getFullConversation(ctx, conv.ID)
	s.Require().NoError(err)
	s.Require().NotNil(fetchedConv)
	s.Equal(conv.ID, fetchedConv.ID)

	returned := map[string]bool{}
	for _, m := range messages {
		returned[string(m.Sha256)] = true
	}
	s.Len(messages, 3, "expected only latest chain messages")
	s.True(returned[string(rootHash)], "expected root message in chain")
	s.True(returned[string(midHash)], "expected middle message in chain")
	s.True(returned[string(leafHash)], "expected latest message in chain")
	s.False(returned[string(sideHash)], "did not expect sibling branch message")
}

func (s *dataTestSuite) TestGetFullConversation_NotFound() {
	h := NewDataHandler(s.DB, log.New(io.Discard, "", 0))

	conv, messages, err := h.getFullConversation(s.T().Context(), 999999)
	s.Require().Error(err)
	s.ErrorIs(err, sql.ErrNoRows)
	s.Nil(conv)
	s.Nil(messages)
}
