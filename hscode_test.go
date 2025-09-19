package hscode_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/thetechpanda/hscode"
	"github.com/thetechpanda/hscode/codes"
	"github.com/thetechpanda/hscode/names"
)

func TestHSCodes(t *testing.T) {
	must := require.New(t)

	code := hscode.HSCode("060314")
	must.True(code.Canonical())
	must.True(code.Valid())

	roots := hscode.HSCodesRoots()
	must.Len(roots, 96)

	leafs := hscode.HSCodesLeafs()
	must.Len(leafs, 1228)

	all := hscode.HSCodes()
	must.Len(all, 5612)

	found := hscode.FindOr("game")
	must.Len(found, 5)

	found = hscode.FindOr("video", "camera")
	must.Len(found, 24)

	foundAll := hscode.FindAnd("game", "video")
	must.Len(foundAll, 1)

	foundAll = hscode.FindAnd("camera", "video")
	must.Len(foundAll, 3)

	hier := hscode.Hierarchical()
	must.Len(hier, 96)
	for root, leafs := range hier {
		must.Len(leafs, root.Definition().Count)
		for leaf, codes := range leafs {
			must.Len(codes, leaf.Definition().Count)
		}
	}

	must.Equal(hscode.HSCode("010231").Definition(), codes.HS010231.Definition())

	must.Equal(hscode.HSCode("950440").Definition(), names.GamesPlayingCards.Definition())
}
